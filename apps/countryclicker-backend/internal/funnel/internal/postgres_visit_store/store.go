package postgres_visit_store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/visit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
)

type Store struct {
	db cppg.Conn
}

var _ visit.Store = Store{}

func New(db cppg.Conn) Store {
	return Store{db: db}
}

func (s Store) Arrive(ctx context.Context, a visit.Arrival) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO arrivals (guest, at, host, source, referrer, first)
		VALUES ($1, $2, $3, $4, $5, NOT EXISTS (SELECT 1 FROM arrivals WHERE guest = $1))`,
		a.Guest, a.At, a.Host, a.Source, a.Referrer,
	); err != nil {
		return fmt.Errorf("failed to keep an arrival: %w", err)
	}
	return nil
}

func (s Store) Beat(ctx context.Context, guest uuid.UUID, at time.Time) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO beats (guest, at) VALUES ($1, $2)`, guest, at); err != nil {
		return fmt.Errorf("failed to keep a beat: %w", err)
	}
	return nil
}

func (s Store) DeleteBeatsBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM beats WHERE at < $1`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete the beats before %s: %w", cutoff, err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to count the beats deleted: %w", err)
	}
	return deleted, nil
}

func (s Store) Reach(ctx context.Context, steps []visit.Reached) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the step's error names it.
		for _, step := range steps {
			if _, err := s.db.On(ctx).ExecContext(ctx, `
				INSERT INTO steps (guest, step, match_id, humans, at) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (guest, step, match_id) DO NOTHING`,
				step.Guest, string(step.Step), step.Match, step.Humans, step.At,
			); err != nil {
				return fmt.Errorf("failed to keep the step %s: %w", step.Step, err)
			}
		}
		return nil
	})
}

func (s Store) Play(ctx context.Context, played []visit.Played) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the match's error names it.
		for _, p := range played {
			if _, err := s.db.On(ctx).ExecContext(ctx, `
				INSERT INTO match_boards (match_id, board, at) VALUES ($1, $2, $3) ON CONFLICT (match_id) DO NOTHING`,
				p.Match, p.Board, p.At,
			); err != nil {
				return fmt.Errorf("failed to keep the board of match %s: %w", p.Match, err)
			}
		}
		return nil
	})
}
