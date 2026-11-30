package postgres_front_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

const frontLock = 0x66726f6e

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ fronts.Store = (*Store)(nil)

func (s *Store) Fronts(ctx context.Context, asked []accounts.AccountID) ([]fronts.Front, error) {
	ids := make([]string, len(asked))
	for i, account := range asked {
		ids[i] = account.String()
	}
	kept := map[accounts.AccountID]*fronts.Snapshot{}
	if err := readHeaders(ctx, s.db.On(ctx), `WHERE account_id = ANY($1::uuid[])`, pq.Array(ids), kept); err != nil {
		return nil, err
	}
	if err := readTiles(ctx, s.db.On(ctx), `WHERE account_id = ANY($1::uuid[])`, pq.Array(ids), kept); err != nil {
		return nil, err
	}

	read := make([]fronts.Front, 0, len(asked))
	for _, account := range asked {
		snapshot, ok := kept[account]
		if !ok {
			read = append(read, fronts.NewFront(account))
			continue
		}
		read = append(read, snapshot.Restore())
	}
	return read, nil
}

func (s *Store) Record(ctx context.Context, account accounts.AccountID, change fronts.Change) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, frontLock, account.String()); err != nil {
			return fmt.Errorf("failed to lock the account's front: %w", err)
		}

		before, err := readFront(ctx, tx, account, change)
		if err != nil {
			return err
		}
		changed, err := change.Of(before.Restore())
		if err != nil {
			return err //nolint:wrapcheck // the rule's own sentence.
		}
		return write(ctx, tx, before, changed.TakeSnapshot())
	})
}

func (s *Store) Forget(ctx context.Context, account accounts.AccountID) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		for _, table := range []string{"fronts", "front_tiles", "front_takes", "front_forgotten"} {
			if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM `+table+` WHERE account_id = $1`, uuid.UUID(account)); err != nil {
				return fmt.Errorf("failed to forget the account's %s: %w", table, err)
			}
		}
		return nil
	})
}

func readFront(ctx context.Context, tx cppg.Querier, account accounts.AccountID, change fronts.Change) (fronts.Snapshot, error) {
	kept := map[accounts.AccountID]*fronts.Snapshot{}
	if err := readHeaders(ctx, tx, `WHERE account_id = $1`, uuid.UUID(account), kept); err != nil {
		return fronts.Snapshot{}, err
	}
	if err := readTiles(ctx, tx, `WHERE account_id = $1`, uuid.UUID(account), kept); err != nil {
		return fronts.Snapshot{}, err
	}
	front, ok := kept[account]
	if !ok {
		read := fronts.NewFront(account).TakeSnapshot()
		front = &read
	}

	positions, indexes := make([]int64, 0, len(change.Parts())), make([]int64, 0, len(change.Parts()))
	for _, part := range change.Parts() {
		positions, indexes = append(positions, int64(part.Position)), append(indexes, int64(part.Index)) //nolint:gosec // a ledger position fits a bigint.
	}
	if err := readCounted(ctx, tx, account, positions, indexes, front); err != nil {
		return fronts.Snapshot{}, err
	}

	events := make([]int64, 0, len(change.Positions()))
	for _, position := range change.Positions() {
		events = append(events, int64(position)) //nolint:gosec // as above.
	}
	if err := readForgotten(ctx, tx, account, events, front); err != nil {
		return fronts.Snapshot{}, err
	}
	return *front, nil
}

func readHeaders(ctx context.Context, db cppg.Querier, where string, arg any, kept map[accounts.AccountID]*fronts.Snapshot) error {
	rows, err := db.QueryContext(ctx, `SELECT account_id, ledger_below, heard_from, settled FROM fronts `+where, arg)
	if err != nil {
		return fmt.Errorf("failed to read the fronts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			account            uuid.UUID
			ledgerBelow, heard sql.NullInt64
			settled            sql.NullTime
		)
		if err := rows.Scan(&account, &ledgerBelow, &heard, &settled); err != nil {
			return fmt.Errorf("failed to read a front: %w", err)
		}
		snapshot := fronts.NewFront(accounts.AccountID(account)).TakeSnapshot()
		snapshot.Filled, snapshot.LedgerBelow = ledgerBelow.Valid, fronts.Position(ledgerBelow.Int64) //nolint:gosec // CHECK (ledger_below >= 0).
		snapshot.Heard, snapshot.HeardFrom = heard.Valid, fronts.Position(heard.Int64)                //nolint:gosec // CHECK (heard_from >= 0).
		if settled.Valid {
			snapshot.Settled = settled.Time.UTC()
		}
		kept[snapshot.Account] = &snapshot
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the fronts: %w", err)
	}
	return nil
}

func readTiles(ctx context.Context, db cppg.Querier, where string, arg any, kept map[accounts.AccountID]*fronts.Snapshot) error {
	rows, err := db.QueryContext(ctx, `SELECT account_id, country, taken_for, taken_against FROM front_tiles `+where, arg)
	if err != nil {
		return fmt.Errorf("failed to read the fronts' tiles: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			account uuid.UUID
			country string
			tiles   fronts.Tiles
		)
		if err := rows.Scan(&account, &country, &tiles.For, &tiles.Against); err != nil {
			return fmt.Errorf("failed to read a front's tiles: %w", err)
		}
		snapshot, ok := kept[accounts.AccountID(account)]
		if !ok {
			return fmt.Errorf("%w: tiles of %s with no front", errCorrupt, account)
		}
		snapshot.Tiles[fronts.Country(country)] = tiles
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the fronts' tiles: %w", err)
	}
	return nil
}

var errCorrupt = errors.New("a corrupt front")

func readCounted(
	ctx context.Context, tx cppg.Querier, account accounts.AccountID, positions, indexes []int64, front *fronts.Snapshot,
) error {
	if len(positions) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT position, first_index, taken_at FROM front_takes
		WHERE account_id = $1 AND (position, first_index) IN (SELECT * FROM unnest($2::bigint[], $3::bigint[]))
	`, uuid.UUID(account), pq.Array(positions), pq.Array(indexes))
	if err != nil {
		return fmt.Errorf("failed to read the takes the front counted: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			position, index int64
			at              time.Time
		)
		if err := rows.Scan(&position, &index, &at); err != nil {
			return fmt.Errorf("failed to read a take the front counted: %w", err)
		}
		front.Counted[fronts.Part{Position: fronts.Position(position), Index: uint32(index)}] = at.UTC() //nolint:gosec // CHECK (position >= 0), an index of a ledger event's takes.
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the takes the front counted: %w", err)
	}
	return nil
}

func readForgotten(ctx context.Context, tx cppg.Querier, account accounts.AccountID, positions []int64, front *fronts.Snapshot) error {
	if len(positions) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT position FROM front_forgotten WHERE account_id = $1 AND position = ANY($2::bigint[])
	`, uuid.UUID(account), pq.Array(positions))
	if err != nil {
		return fmt.Errorf("failed to read the events the front took off: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var position int64
		if err := rows.Scan(&position); err != nil {
			return fmt.Errorf("failed to read an event the front took off: %w", err)
		}
		front.Forgotten.Add(fronts.Position(position)) //nolint:gosec // CHECK (position >= 0).
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the events the front took off: %w", err)
	}
	return nil
}

func write(ctx context.Context, tx cppg.Querier, before, after fronts.Snapshot) error {
	account := uuid.UUID(after.Account)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fronts (account_id, ledger_below, heard_from, settled) VALUES ($1, $2, $3, $4)
		ON CONFLICT (account_id) DO UPDATE SET
			ledger_below = EXCLUDED.ledger_below, heard_from = EXCLUDED.heard_from, settled = EXCLUDED.settled
	`, account, nullablePosition(after.Filled, after.LedgerBelow), nullablePosition(after.Heard, after.HeardFrom),
		nullableTime(after.Settled)); err != nil {
		return fmt.Errorf("failed to write the front: %w", err)
	}

	var (
		countries         []string
		takenFor, against []int64
	)
	for country, tiles := range after.Tiles {
		if kept, ok := before.Tiles[country]; ok && kept == tiles {
			continue
		}
		countries, takenFor, against = append(countries, string(country)), append(takenFor, tiles.For), append(against, tiles.Against)
	}
	if len(countries) > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO front_tiles (account_id, country, taken_for, taken_against)
			SELECT $1::uuid, * FROM unnest($2::text[], $3::bigint[], $4::bigint[])
			ON CONFLICT (account_id, country) DO UPDATE SET
				taken_for = EXCLUDED.taken_for, taken_against = EXCLUDED.taken_against
		`, account, pq.Array(countries), pq.Array(takenFor), pq.Array(against)); err != nil {
			return fmt.Errorf("failed to write the front's tiles: %w", err)
		}
	}

	var (
		positions, indexes []int64
		times              []time.Time
	)
	for part, at := range after.Counted {
		if _, ok := before.Counted[part]; ok {
			continue
		}
		positions, indexes, times = append(positions, int64(part.Position)), append(indexes, int64(part.Index)), append(times, at) //nolint:gosec // a ledger position fits a bigint.
	}
	if len(positions) > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO front_takes (account_id, position, first_index, taken_at)
			SELECT $1::uuid, * FROM unnest($2::bigint[], $3::bigint[], $4::timestamptz[])
			ON CONFLICT DO NOTHING
		`, account, pq.Array(positions), pq.Array(indexes), pq.Array(times)); err != nil {
			return fmt.Errorf("failed to write the takes the front counted: %w", err)
		}
	}
	if after.Settled.After(before.Settled) {
		if _, err := tx.ExecContext(ctx, `DELETE FROM front_takes WHERE account_id = $1 AND taken_at < $2`, account, after.Settled); err != nil {
			return fmt.Errorf("failed to drop the takes before the settled time: %w", err)
		}
	}

	var forgotten []int64
	after.Forgotten.ForEach(func(position fronts.Position) {
		if !before.Forgotten.Contains(position) {
			forgotten = append(forgotten, int64(position)) //nolint:gosec // as above.
		}
	})
	if len(forgotten) > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO front_forgotten (account_id, position) SELECT $1::uuid, * FROM unnest($2::bigint[]) ON CONFLICT DO NOTHING
		`, account, pq.Array(forgotten)); err != nil {
			return fmt.Errorf("failed to write the events the front took off: %w", err)
		}
	}
	return nil
}

func nullablePosition(set bool, position fronts.Position) sql.NullInt64 {
	return sql.NullInt64{Int64: int64(position), Valid: set} //nolint:gosec // a ledger position fits a bigint.
}

func nullableTime(at time.Time) sql.NullTime {
	return sql.NullTime{Time: at, Valid: !at.IsZero()}
}
