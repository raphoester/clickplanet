package postgres_lock_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func New(db cppg.Conn) *Store { return &Store{db: db} }

type Store struct{ db cppg.Conn }

var _ locks.Store = (*Store)(nil)

func (s *Store) Lock(ctx context.Context, id locks.ID) (locks.Lock, bool, error) {
	kept, err := s.read(ctx, `WHERE id = $1`, uuid.UUID(id))
	if err != nil || len(kept) == 0 {
		return locks.Lock{}, false, err
	}
	return kept[0], true, nil
}

func (s *Store) Open(ctx context.Context) ([]locks.Lock, error) {
	return s.read(ctx, `WHERE freed_at IS NULL`)
}

func (s *Store) read(ctx context.Context, where string, args ...any) ([]locks.Lock, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT id, holder, locked_at, freed_at FROM tile_locks `+where+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to read tile locks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var kept []locks.Lock
	for rows.Next() {
		var (
			id       uuid.UUID
			holder   uuid.NullUUID
			lockedAt time.Time
			freedAt  sql.NullTime
		)
		if err := rows.Scan(&id, &holder, &lockedAt, &freedAt); err != nil {
			return nil, fmt.Errorf("failed to read a tile lock: %w", err)
		}
		snapshot := locks.Snapshot{ID: locks.ID(id), Holder: cpsession.NoAccount, LockedAt: lockedAt.UTC(), Freed: freedAt.Valid}
		if holder.Valid {
			snapshot.Holder = locks.AccountID(holder.UUID)
		}
		if freedAt.Valid {
			snapshot.FreedAt = freedAt.Time.UTC()
		}
		lock, err := snapshot.Restore()
		if err != nil {
			return nil, err //nolint:wrapcheck // the snapshot names it.
		}
		kept = append(kept, lock)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read tile locks: %w", err)
	}
	return kept, nil
}

func (s *Store) Save(ctx context.Context, kept ...locks.Lock) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		for _, lock := range kept {
			snapshot := lock.TakeSnapshot()
			holder := uuid.NullUUID{UUID: uuid.UUID(snapshot.Holder), Valid: snapshot.Holder != cpsession.NoAccount}
			freedAt := sql.NullTime{Time: snapshot.FreedAt.UTC(), Valid: snapshot.Freed}
			if _, err := s.db.On(ctx).ExecContext(ctx, `
				INSERT INTO tile_locks (id, holder, locked_at, freed_at) VALUES ($1, $2, $3, $4)
				ON CONFLICT (id) DO UPDATE SET freed_at = EXCLUDED.freed_at
			`, uuid.UUID(snapshot.ID), holder, snapshot.LockedAt.UTC(), freedAt); err != nil {
				return fmt.Errorf("failed to keep tile lock %s: %w", snapshot.ID, err)
			}
		}
		return nil
	})
}

func (s *Store) Transfer(ctx context.Context, id locks.TransferID) (locks.Transfer, bool, error) {
	snapshot := locks.TransferSnapshot{ID: id}
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT moved, transferred_at FROM tile_transfers WHERE id = $1`, uuid.UUID(id)).
		Scan(&snapshot.Moved, &snapshot.At)
	if errors.Is(err, sql.ErrNoRows) {
		return locks.Transfer{}, false, nil
	}
	if err != nil {
		return locks.Transfer{}, false, fmt.Errorf("failed to read transfer %s: %w", id, err)
	}
	snapshot.At = snapshot.At.UTC()
	transfer, err := snapshot.Restore()
	if err != nil {
		return locks.Transfer{}, false, err //nolint:wrapcheck // the snapshot names it.
	}
	return transfer, true, nil
}

func (s *Store) SaveTransfer(ctx context.Context, transfer locks.Transfer) error {
	snapshot := transfer.TakeSnapshot()
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO tile_transfers (id, moved, transferred_at) VALUES ($1, $2, $3)
	`, uuid.UUID(snapshot.ID), snapshot.Moved, snapshot.At.UTC()); err != nil {
		return fmt.Errorf("failed to keep transfer %s: %w", snapshot.ID, err)
	}
	return nil
}
