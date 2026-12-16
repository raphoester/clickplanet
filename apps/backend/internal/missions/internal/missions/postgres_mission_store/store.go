package postgres_mission_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ missions.Store = (*Store)(nil)

const slateLock = 0x6d697373

func (s *Store) Slate(ctx context.Context, account missions.AccountID, since time.Time) (missions.Slate, error) {
	return slateOf(ctx, s.db.On(ctx), account, since)
}

func slateOf(ctx context.Context, db cppg.Querier, account missions.AccountID, since time.Time) (missions.Slate, error) {
	var snapshot missions.SlateSnapshot

	if err := db.QueryRowContext(ctx, `
		SELECT coalesce(max(number), 0) FROM drawn_missions WHERE account_id = $1
	`, uuid.UUID(account)).Scan(&snapshot.Last); err != nil {
		return missions.Slate{}, fmt.Errorf("failed to read the account's last mission: %w", err)
	}

	counted, err := countedOf(ctx, db, account)
	if err != nil {
		return missions.Slate{}, err
	}
	snapshot.Counted = counted

	rows, err := db.QueryContext(ctx, `
		SELECT mission_id, number, kind::text, payload, drawn_at, progress, done_at, paid
		FROM drawn_missions WHERE account_id = $1 AND drawn_at >= $2 ORDER BY number
	`, uuid.UUID(account), since)
	if err != nil {
		return missions.Slate{}, fmt.Errorf("failed to read the account's missions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			record   missionRecord
			drawn    missions.DrawnSnapshot
			progress int64
			doneAt   sql.NullTime
		)
		if err := rows.Scan(&record.ID, &drawn.Number, &record.Kind, &record.Payload, &drawn.DrawnAt, &progress, &doneAt,
			&drawn.Paid); err != nil {
			return missions.Slate{}, fmt.Errorf("failed to read a mission: %w", err)
		}
		if drawn.Mission, err = record.snapshot(); err != nil {
			return missions.Slate{}, fmt.Errorf("failed to read a mission: %w", err)
		}
		drawn.DrawnAt = drawn.DrawnAt.UTC()
		drawn.Progress = uint32(progress) //nolint:gosec // CHECK (progress >= 0), and a goal fits in uint32.
		drawn.DoneAt = timeOf(doneAt)
		snapshot.Missions = append(snapshot.Missions, drawn)
	}
	if err := rows.Err(); err != nil {
		return missions.Slate{}, fmt.Errorf("failed to read the account's missions: %w", err)
	}
	if drawn := snapshot.Missions; len(drawn) > 0 {
		snapshot.Last = max(snapshot.Last, drawn[len(drawn)-1].Number)
	}
	return missions.SlateOf(snapshot) //nolint:wrapcheck // the domain named it.
}

func countedOf(ctx context.Context, db cppg.Querier, account missions.AccountID) (missions.Counted, error) {
	var (
		takes, bombs, shields, fortifies, takesIndex int64
		boxes, answers                               sql.NullTime
	)
	err := db.QueryRowContext(ctx, `
		SELECT `+countedColumns+` FROM mission_marks WHERE account_id = $1
	`, uuid.UUID(account)).Scan(&takes, &bombs, &shields, &fortifies, &boxes, &answers, &takesIndex)
	if errors.Is(err, sql.ErrNoRows) {
		return missions.Counted{}, nil
	}
	if err != nil {
		return missions.Counted{}, fmt.Errorf("failed to read the account's last facts: %w", err)
	}
	return missions.Counted{
		TakesBelow:     missions.LedgerMark{Position: uint64(takes), Index: uint32(takesIndex)}, //nolint:gosec // CHECK (>= 0).
		BombsBelow:     uint64(bombs),                                                           //nolint:gosec // as above.
		ShieldsBelow:   uint64(shields),                                                         //nolint:gosec // as above.
		FortifiesBelow: uint64(fortifies),                                                       //nolint:gosec // as above.
		BoxesUntil:     timeOf(boxes),
		AnswersUntil:   timeOf(answers),
	}, nil
}

func (s *Store) Keep(ctx context.Context, account missions.AccountID, drawn missions.DrawnSnapshot) error {
	record, err := recordOf(drawn.Mission)
	if err != nil {
		return fmt.Errorf("failed to keep a mission: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO drawn_missions (mission_id, account_id, number, kind, payload, drawn_at, progress, done_at, paid)
		VALUES ($1, $2, $3, $4::mission_kind, $5::jsonb, $6, $7, $8, $9)
		ON CONFLICT DO NOTHING
	`, record.ID, uuid.UUID(account), drawn.Number, record.Kind, []byte(record.Payload), drawn.DrawnAt.UTC(),
		int64(drawn.Progress), nullableTime(drawn.DoneAt), drawn.Paid); err != nil {
		return fmt.Errorf("failed to keep a mission: %w", err)
	}
	return nil
}

func (s *Store) ChangeSlate(
	ctx context.Context, account missions.AccountID, since time.Time, change func(missions.Slate) missions.Slate,
) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, slateLock, account.String()); err != nil {
			return fmt.Errorf("failed to lock the account's missions: %w", err)
		}

		current, err := slateOf(ctx, tx, account, since)
		if err != nil {
			return err
		}
		before, after := current.Snapshot(), change(current).Snapshot()

		if counted := after.Counted; counted != before.Counted {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO mission_marks (account_id, `+countedColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				ON CONFLICT (account_id) DO UPDATE SET
					counted_takes_below = excluded.counted_takes_below,
					counted_bombs_below = excluded.counted_bombs_below,
					counted_shields_below = excluded.counted_shields_below,
					counted_fortifies_below = excluded.counted_fortifies_below,
					counted_boxes_until = excluded.counted_boxes_until,
					counted_answers_until = excluded.counted_answers_until,
					counted_takes_below_index = excluded.counted_takes_below_index
			`, uuid.UUID(account),
				int64(counted.TakesBelow.Position), int64(counted.BombsBelow), //nolint:gosec // ledger positions fit in int64.
				int64(counted.ShieldsBelow), int64(counted.FortifiesBelow), //nolint:gosec // as above.
				nullableTime(counted.BoxesUntil), nullableTime(counted.AnswersUntil), int64(counted.TakesBelow.Index)); err != nil {
				return fmt.Errorf("failed to keep the account's last facts: %w", err)
			}
		}

		kept := make(map[int]missions.DrawnSnapshot, len(before.Missions))
		for _, each := range before.Missions {
			kept[each.Number] = each
		}
		for _, each := range after.Missions {
			was := kept[each.Number]
			if was.Progress == each.Progress && was.DoneAt.Equal(each.DoneAt) && was.Paid == each.Paid {
				continue
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE drawn_missions SET progress = $3, done_at = $4, paid = $5 WHERE account_id = $1 AND number = $2
			`, uuid.UUID(account), each.Number, int64(each.Progress), nullableTime(each.DoneAt), each.Paid); err != nil {
				return fmt.Errorf("failed to keep mission %s: %w", each.Mission.ID, err)
			}
		}
		return nil
	})
}

func (s *Store) PaidInAll(ctx context.Context, account missions.AccountID) (uint64, error) {
	var paid int64
	if err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT count(*) FROM drawn_missions WHERE account_id = $1 AND paid
	`, uuid.UUID(account)).Scan(&paid); err != nil {
		return 0, fmt.Errorf("failed to count the account's payments: %w", err)
	}
	return uint64(paid), nil //nolint:gosec // a count is never negative.
}

func (s *Store) DoneBy(ctx context.Context, account missions.AccountID) (missions.Done, error) {
	done, err := doneBy(ctx, s.db.On(ctx), []missions.AccountID{account})
	if err != nil {
		return missions.Done{}, err
	}
	return done[account], nil
}

func (s *Store) DoneAfter(ctx context.Context, after missions.AccountID, limit int) ([]missions.AccountDone, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT DISTINCT account_id FROM drawn_missions
		WHERE account_id > $1 AND done_at IS NOT NULL
		ORDER BY account_id LIMIT $2
	`, uuid.UUID(after), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read a page of the accounts with a mission done: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var accounts []missions.AccountID
	for rows.Next() {
		var account uuid.UUID
		if err := rows.Scan(&account); err != nil {
			return nil, fmt.Errorf("failed to read an account with a mission done: %w", err)
		}
		accounts = append(accounts, missions.AccountID(account))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read a page of the accounts with a mission done: %w", err)
	}

	done, err := doneBy(ctx, s.db.On(ctx), accounts)
	if err != nil {
		return nil, err
	}
	page := make([]missions.AccountDone, 0, len(accounts))
	for _, account := range accounts {
		page = append(page, missions.AccountDone{Account: account, Done: done[account]})
	}
	return page, nil
}

// Each account's missions done, by kind, with their goals summed, as totals_query reads them.
const doneByKind = `
	SELECT account_id, kind::text, count(*), sum((payload->>'goal')::bigint)
	FROM drawn_missions
	WHERE account_id = ANY($1::uuid[]) AND done_at IS NOT NULL
	GROUP BY account_id, kind`

func doneBy(ctx context.Context, db cppg.Querier, accounts []missions.AccountID) (map[missions.AccountID]missions.Done, error) {
	done := make(map[missions.AccountID]missions.Done, len(accounts))
	if len(accounts) == 0 {
		return done, nil
	}
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.String())
		done[account] = missions.NothingDone()
	}

	rows, err := db.QueryContext(ctx, doneByKind, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("failed to count the accounts' missions done: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			account      uuid.UUID
			name         string
			count, goals int64
		)
		if err := rows.Scan(&account, &name, &count, &goals); err != nil {
			return nil, fmt.Errorf("failed to count an account's missions done: %w", err)
		}
		kind, ok := kindOfRecord[name]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownKind, name)
		}
		totals := done[missions.AccountID(account)]
		totals.InAll += uint64(count)                                                      //nolint:gosec // a count is never negative.
		totals.ByKind[kind] = missions.KindDone{Done: uint64(count), Goals: uint64(goals)} //nolint:gosec // as above, and goals are never negative.
		done[missions.AccountID(account)] = totals
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to count the accounts' missions done: %w", err)
	}
	return done, nil
}

const countedColumns = `counted_takes_below, counted_bombs_below, counted_shields_below, counted_fortifies_below,
	counted_boxes_until, counted_answers_until, counted_takes_below_index`

func timeOf(at sql.NullTime) time.Time {
	if !at.Valid {
		return time.Time{}
	}
	return at.Time.UTC()
}

func nullableTime(at time.Time) sql.NullTime {
	return sql.NullTime{Time: at.UTC(), Valid: !at.IsZero()}
}

func (s *Store) DeleteAccount(ctx context.Context, account missions.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM mission_marks WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's last facts: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM drawn_missions WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's missions: %w", err)
	}
	return nil
}
