package postgres_sequence_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ sequences.Store = (*Store)(nil)

const columns = `sequence_id, account_id, scenario, started_at, entered_at, step, waits_from, ended_at, end_reason`

func (s *Store) Running(ctx context.Context) ([]sequences.Sequence, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx,
		`SELECT `+columns+` FROM sequences WHERE ended_at IS NULL ORDER BY sequence_id`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the sequences running: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var running []sequences.Sequence
	for rows.Next() {
		var (
			id, account uuid.UUID
			snapshot    sequences.Snapshot
			scenario    string
			endedAt     sql.NullTime
			reason      sql.NullString
		)
		if err := rows.Scan(&id, &account, &scenario, &snapshot.StartedAt, &snapshot.EnteredAt, &snapshot.Step,
			&snapshot.WaitsFrom, &endedAt, &reason); err != nil {
			return nil, fmt.Errorf("failed to read a sequence: %w", err)
		}
		snapshot.ID, snapshot.Account, snapshot.Scenario = sequences.SequenceID(id), sequences.AccountID(account),
			scenarios.Name(scenario)
		snapshot.StartedAt, snapshot.EnteredAt, snapshot.WaitsFrom = snapshot.StartedAt.UTC(),
			snapshot.EnteredAt.UTC(), snapshot.WaitsFrom.UTC()
		sequence, err := snapshot.Restore()
		if err != nil {
			return nil, fmt.Errorf("a sequence kept: %w", err)
		}
		running = append(running, sequence)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the sequences running: %w", err)
	}
	return running, nil
}

func (s *Store) LastEnded(ctx context.Context) (map[sequences.Entry]time.Time, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT account_id, scenario, max(ended_at) FROM sequences WHERE ended_at IS NOT NULL
		GROUP BY account_id, scenario`)
	if err != nil {
		return nil, fmt.Errorf("failed to read when each sequence last ended: %w", err)
	}
	defer func() { _ = rows.Close() }()
	last := map[sequences.Entry]time.Time{}
	for rows.Next() {
		var (
			account  uuid.UUID
			scenario string
			ended    time.Time
		)
		if err := rows.Scan(&account, &scenario, &ended); err != nil {
			return nil, fmt.Errorf("failed to read when a sequence last ended: %w", err)
		}
		last[sequences.Entry{Account: sequences.AccountID(account), Scenario: scenarios.Name(scenario)}] = ended.UTC()
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read when each sequence last ended: %w", err)
	}
	return last, nil
}

func (s *Store) Save(ctx context.Context, sequence sequences.Sequence) error {
	kept := sequence.TakeSnapshot()
	var endedAt sql.NullTime
	var reason sql.NullString
	if kept.Ended != "" {
		endedAt = sql.NullTime{Time: kept.EndedAt.UTC(), Valid: true}
		reason = sql.NullString{String: string(kept.Ended), Valid: true}
	}
	_, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO sequences (`+columns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (sequence_id) DO UPDATE SET
			step = EXCLUDED.step, waits_from = EXCLUDED.waits_from, ended_at = EXCLUDED.ended_at,
			end_reason = EXCLUDED.end_reason
	`, uuid.UUID(kept.ID), uuid.UUID(kept.Account), string(kept.Scenario), kept.StartedAt.UTC(), kept.EnteredAt.UTC(),
		kept.Step, kept.WaitsFrom.UTC(), endedAt, reason)
	var conflict *pq.Error
	if errors.As(err, &conflict) && conflict.Code == "23505" && conflict.Constraint == "sequences_running" {
		return fmt.Errorf("%w: %s in %s", sequences.ErrRunning, kept.Account, kept.Scenario)
	}
	if err != nil {
		return fmt.Errorf("failed to save the sequence: %w", err)
	}
	return nil
}

// Its mailings go with it.
func (s *Store) Forget(ctx context.Context, account sequences.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM sequences WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's sequences: %w", err)
	}
	return nil
}
