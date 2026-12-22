package takes_by_country

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// Twice the longest the bus tries a fact: a take told this much before the account's newest is counted already, or lost.
const window = 48 * time.Hour

const accountLock = 0x74616b65

func NewPostgresProjection(db cppg.Conn) *PostgresProjection {
	return &PostgresProjection{db: db}
}

type PostgresProjection struct {
	db cppg.Conn
}

func (p *PostgresProjection) Count(ctx context.Context, account accounts.AccountID, takes []Take) error {
	return p.locked(ctx, account, func(tx cppg.Querier) error {
		bound, err := boundOf(ctx, tx, account)
		if err != nil {
			return err
		}

		positions := make([]int64, 0, len(takes))
		indexes := make([]int64, 0, len(takes))
		times := make([]time.Time, 0, len(takes))
		told := make(map[[2]int64]Take, len(takes))
		cutoff := bound.newest.Time.Add(-window)
		for _, take := range takes {
			if bound.filled && take.Position < bound.ledgerBelow || bound.newest.Valid && take.At.Before(cutoff) {
				continue
			}
			part := [2]int64{int64(take.Position), int64(take.FirstIndex)} //nolint:gosec // a ledger position fits a bigint.
			told[part] = take
			positions, indexes, times = append(positions, part[0]), append(indexes, part[1]), append(times, take.At)
		}
		if len(positions) == 0 {
			return nil
		}

		rows, err := tx.QueryContext(ctx, `
			INSERT INTO takes_by_country_takes (account_id, position, first_index, taken_at)
			SELECT $1::uuid, * FROM unnest($2::bigint[], $3::bigint[], $4::timestamptz[])
			ON CONFLICT DO NOTHING
			RETURNING position, first_index
		`, uuid.UUID(account), pq.Array(positions), pq.Array(indexes), pq.Array(times))
		if err != nil {
			return fmt.Errorf("failed to keep the takes counted: %w", err)
		}
		fresh, err := partsOf(rows)
		if err != nil {
			return err
		}
		if len(fresh) == 0 {
			return nil
		}

		added := counts{}
		lowest, latest := told[fresh[0]].Position, bound.newest.Time
		for _, part := range fresh {
			take := told[part]
			added.add(take.Takes, 1)
			lowest = min(lowest, take.Position)
			if take.At.After(latest) {
				latest = take.At
			}
		}
		if err := addCounts(ctx, tx, account, added); err != nil {
			return err
		}
		// In-order batches cannot move the first position. Avoid rewriting the same row on every batch.
		if !bound.heard || lowest < bound.heardFrom {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO takes_by_country_bounds (account_id, heard_from) VALUES ($1, $2)
				ON CONFLICT (account_id) DO UPDATE SET heard_from = LEAST(takes_by_country_bounds.heard_from, EXCLUDED.heard_from)
			`, uuid.UUID(account), int64(lowest)); err != nil { //nolint:gosec // as above.
				return fmt.Errorf("failed to keep the first take heard: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM takes_by_country_takes WHERE account_id = $1 AND taken_at < $2
		`, uuid.UUID(account), latest.Add(-window)); err != nil {
			return fmt.Errorf("failed to drop the takes past the window: %w", err)
		}
		return nil
	})
}

func (p *PostgresProjection) TakeOff(ctx context.Context, account accounts.AccountID, forgotten []Forgotten) error {
	return p.locked(ctx, account, func(tx cppg.Querier) error {
		taken, err := takenOff(ctx, tx, account, forgotten)
		if err != nil {
			return err
		}
		return addCounts(ctx, tx, account, taken)
	})
}

func (p *PostgresProjection) Fill(ctx context.Context, account accounts.AccountID, below Position, read LedgerTakes) error {
	return p.locked(ctx, account, func(tx cppg.Querier) error {
		bound, err := boundOf(ctx, tx, account)
		if err != nil {
			return err
		}
		switch {
		case bound.filled:
			return nil
		case bound.heard && bound.heardFrom < below:
			return ErrHeardBelow
		}

		filled, err := takenOff(ctx, tx, account, read.Forgotten)
		if err != nil {
			return err
		}
		for _, takes := range read.Takes {
			filled.add(takes, 1)
		}
		if err := addCounts(ctx, tx, account, filled); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO takes_by_country_bounds (account_id, ledger_below) VALUES ($1, $2)
			ON CONFLICT (account_id) DO UPDATE SET ledger_below = EXCLUDED.ledger_below
		`, uuid.UUID(account), int64(below)); err != nil { //nolint:gosec // as above.
			return fmt.Errorf("failed to keep the ledger's bound: %w", err)
		}
		return nil
	})
}

func (p *PostgresProjection) UnfilledBounds(ctx context.Context, asked []accounts.AccountID) (map[accounts.AccountID]Bound, error) {
	ids := make([]string, len(asked))
	for i, account := range asked {
		ids[i] = account.String()
	}
	rows, err := p.db.On(ctx).QueryContext(ctx, `
		SELECT asked.id, bounds.heard_from
		FROM unnest($1::uuid[]) AS asked(id)
		LEFT JOIN takes_by_country_bounds AS bounds ON bounds.account_id = asked.id
		WHERE bounds.ledger_below IS NULL
	`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("failed to read the accounts' bounds: %w", err)
	}
	defer func() { _ = rows.Close() }()

	unfilled := map[accounts.AccountID]Bound{}
	for rows.Next() {
		var (
			account uuid.UUID
			heard   sql.NullInt64
		)
		if err := rows.Scan(&account, &heard); err != nil {
			return nil, fmt.Errorf("failed to read an account's bound: %w", err)
		}
		unfilled[accounts.AccountID(account)] = Bound{Before: Position(heard.Int64), End: !heard.Valid} //nolint:gosec // CHECK (heard_from >= 0).
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the accounts' bounds: %w", err)
	}
	return unfilled, nil
}

func (p *PostgresProjection) Forget(ctx context.Context, account accounts.AccountID) error {
	return p.locked(ctx, account, func(tx cppg.Querier) error {
		for _, table := range []string{"takes_by_country", "takes_by_country_bounds", "takes_by_country_takes", "takes_by_country_forgotten"} {
			if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE account_id = $1`, uuid.UUID(account)); err != nil {
				return fmt.Errorf("failed to forget the account's %s: %w", table, err)
			}
		}
		return nil
	})
}

func (p *PostgresProjection) locked(ctx context.Context, account accounts.AccountID, do func(tx cppg.Querier) error) error {
	return p.db.InTx(ctx, func(ctx context.Context) error {
		tx := p.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, accountLock, account.String()); err != nil {
			return fmt.Errorf("failed to lock the account's takes by country: %w", err)
		}
		return do(tx)
	})
}

type bound struct {
	newest      sql.NullTime
	filled      bool
	ledgerBelow Position
	heard       bool
	heardFrom   Position
}

func boundOf(ctx context.Context, tx cppg.Querier, account accounts.AccountID) (bound, error) {
	var below, heard sql.NullInt64
	var newest sql.NullTime
	// The aggregate returns one row even before the first take or backfill.
	err := tx.QueryRowContext(ctx, `
		SELECT newest, ledger_below, heard_from
		FROM (SELECT max(taken_at) AS newest FROM takes_by_country_takes WHERE account_id = $1) AS recent
		LEFT JOIN takes_by_country_bounds ON account_id = $1
	`, uuid.UUID(account)).Scan(&newest, &below, &heard)
	if err != nil {
		return bound{}, fmt.Errorf("failed to read the account's bound: %w", err)
	}
	return bound{
		newest: newest,
		filled: below.Valid, ledgerBelow: Position(below.Int64), //nolint:gosec // CHECK (ledger_below >= 0).
		heard: heard.Valid, heardFrom: Position(heard.Int64), //nolint:gosec // CHECK (heard_from >= 0).
	}, nil
}

func takenOff(ctx context.Context, tx cppg.Querier, account accounts.AccountID, forgotten []Forgotten) (counts, error) {
	taken := counts{}
	if len(forgotten) == 0 {
		return taken, nil
	}
	told := map[int64]Takes{}
	positions := make([]int64, 0, len(forgotten))
	for _, event := range forgotten {
		position := int64(event.Position) //nolint:gosec // a ledger position fits a bigint.
		told[position] = event.Takes
		positions = append(positions, position)
	}

	rows, err := tx.QueryContext(ctx, `
		INSERT INTO takes_by_country_forgotten (account_id, position) SELECT $1::uuid, * FROM unnest($2::bigint[])
		ON CONFLICT DO NOTHING
		RETURNING position
	`, uuid.UUID(account), pq.Array(positions))
	if err != nil {
		return nil, fmt.Errorf("failed to keep the events taken off: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var position int64
		if err := rows.Scan(&position); err != nil {
			return nil, fmt.Errorf("failed to read an event taken off: %w", err)
		}
		taken.add(told[position], -1)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to keep the events taken off: %w", err)
	}
	return taken, nil
}

func partsOf(rows *sql.Rows) ([][2]int64, error) {
	defer func() { _ = rows.Close() }()

	var parts [][2]int64
	for rows.Next() {
		var part [2]int64
		if err := rows.Scan(&part[0], &part[1]); err != nil {
			return nil, fmt.Errorf("failed to read a take counted: %w", err)
		}
		parts = append(parts, part)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to keep the takes counted: %w", err)
	}
	return parts, nil
}

func addCounts(ctx context.Context, tx cppg.Querier, account accounts.AccountID, added counts) error {
	countries := make([]string, 0, len(added))
	taken, against := make([]int64, 0, len(added)), make([]int64, 0, len(added))
	for country, tiles := range added {
		countries, taken, against = append(countries, string(country)), append(taken, tiles.taken), append(against, tiles.against)
	}
	if len(countries) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO takes_by_country (account_id, country, taken_for, taken_against)
		SELECT $1::uuid, * FROM unnest($2::text[], $3::bigint[], $4::bigint[])
		ON CONFLICT (account_id, country) DO UPDATE SET
			taken_for = takes_by_country.taken_for + EXCLUDED.taken_for,
			taken_against = takes_by_country.taken_against + EXCLUDED.taken_against
	`, uuid.UUID(account), pq.Array(countries), pq.Array(taken), pq.Array(against)); err != nil {
		return fmt.Errorf("failed to add to the account's takes by country: %w", err)
	}
	return nil
}
