package postgres_arena_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ arenas.Store = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) Find(ctx context.Context, id arenas.ID) (arenas.Arena, error) {
	arena := arenas.Arena{ID: id}
	var (
		endsAt, openedAt, finishedAt, closedAt sql.NullTime
		freezeMs                               sql.NullInt64
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT a.ends_at, a.opened_at, a.freeze_ms, f.finished_at, c.closed_at
		FROM (SELECT 1) AS one
		LEFT JOIN arenas a ON a.id = $1
		LEFT JOIN finished_arenas f ON f.id = $1
		LEFT JOIN closed_arenas c ON c.id = $1
	`, string(id)).Scan(&endsAt, &openedAt, &freezeMs, &finishedAt, &closedAt)
	if err != nil {
		return arenas.Arena{}, fmt.Errorf("failed to read arena %s: %w", id, err)
	}
	if openedAt.Valid {
		arena.Opened = true
		arena.Opening = arenas.Opening{
			ID: id, EndsAt: endsAt.Time.UTC(), OpenedAt: openedAt.Time.UTC(),
			Freeze: time.Duration(freezeMs.Int64) * time.Millisecond,
		}
	}
	arena.Finished, arena.Closed = finishedAt.Valid, closedAt.Valid
	return arena, nil
}

func (s *Store) Playing(ctx context.Context) (arenas.Arena, error) {
	var (
		id               string
		endsAt, openedAt time.Time
		freezeMs         int64
		finished         bool
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT id, ends_at, opened_at, freeze_ms, EXISTS (SELECT 1 FROM finished_arenas f WHERE f.id = a.id) FROM arenas a
		WHERE NOT EXISTS (SELECT 1 FROM closed_arenas c WHERE c.id = a.id)
		ORDER BY opened_at DESC
		LIMIT 1
	`).Scan(&id, &endsAt, &openedAt, &freezeMs, &finished)
	if errors.Is(err, sql.ErrNoRows) {
		return arenas.Arena{}, nil
	}
	if err != nil {
		return arenas.Arena{}, fmt.Errorf("failed to read the arena open: %w", err)
	}
	opening := arenas.Opening{
		ID: arenas.ID(id), EndsAt: endsAt.UTC(), OpenedAt: openedAt.UTC(), Freeze: time.Duration(freezeMs) * time.Millisecond,
	}
	return arenas.Arena{ID: opening.ID, Opening: opening, Opened: true, Finished: finished}, nil
}

func (s *Store) Stretches(ctx context.Context) ([]arenas.Stretch, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT a.id, a.opened_at, c.closed_at FROM arenas a
		LEFT JOIN closed_arenas c ON c.id = a.id
		ORDER BY a.opened_at, a.id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the arenas' stretches: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var stretches []arenas.Stretch
	for rows.Next() {
		var (
			id       string
			openedAt time.Time
			closedAt sql.NullTime
		)
		if err := rows.Scan(&id, &openedAt, &closedAt); err != nil {
			return nil, fmt.Errorf("failed to scan an arena's stretch: %w", err)
		}
		stretches = append(stretches, arenas.Stretch{
			ID: arenas.ID(id), OpenedAt: openedAt.UTC(), ClosedAt: closedAt.Time.UTC(), Closed: closedAt.Valid,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the arenas' stretches: %w", err)
	}
	return stretches, nil
}

func (s *Store) Open(ctx context.Context, opening arenas.Opening) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO arenas (id, ends_at, opened_at, freeze_ms) VALUES ($1, $2, $3, $4)`,
		string(opening.ID), opening.EndsAt, opening.OpenedAt, opening.Freeze.Milliseconds()); err != nil {
		return fmt.Errorf("failed to keep arena %s open: %w", opening.ID, err)
	}
	return nil
}

func (s *Store) Finish(ctx context.Context, finishing arenas.Finishing) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO finished_arenas (id, finished_at) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`,
		string(finishing.ID), finishing.FinishedAt); err != nil {
		return fmt.Errorf("failed to keep arena %s finished: %w", finishing.ID, err)
	}
	return nil
}

func (s *Store) MoveEnd(ctx context.Context, moving arenas.Moving) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `UPDATE arenas SET ends_at = $2 WHERE id = $1`,
		string(moving.ID), moving.EndsAt); err != nil {
		return fmt.Errorf("failed to move arena %s's end: %w", moving.ID, err)
	}
	return nil
}

func (s *Store) Close(ctx context.Context, closing arenas.Closing) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO closed_arenas (id, closed_at) VALUES ($1, $2)`,
		string(closing.ID), closing.ClosedAt); err != nil {
		return fmt.Errorf("failed to keep arena %s closed: %w", closing.ID, err)
	}
	return nil
}
