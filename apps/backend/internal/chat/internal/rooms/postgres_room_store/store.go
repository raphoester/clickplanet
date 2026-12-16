package postgres_room_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ messages.Writers = (*Store)(nil)

func (s *Store) Open(ctx context.Context, room messages.Room, kind rooms.Kind) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO rooms (room, kind, closed) VALUES ($1, $2, false) ON CONFLICT (room) DO NOTHING
	`, string(room), string(kind)); err != nil {
		return fmt.Errorf("failed to open room %s: %w", room, err)
	}
	return nil
}

func (s *Store) Close(ctx context.Context, room messages.Room, kind rooms.Kind) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO rooms (room, kind, closed, closed_at) VALUES ($1, $2, true, now())
		ON CONFLICT (room) DO UPDATE SET closed = true, closed_at = coalesce(rooms.closed_at, now())
	`, string(room), string(kind)); err != nil {
		return fmt.Errorf("failed to close room %s: %w", room, err)
	}
	return nil
}

// Held locks an existing row only: Keep checks again that its change is newer, since a missing row locks nothing.
func (s *Store) Held(ctx context.Context, room messages.Room, account messages.AccountID) (rooms.Writer, error) {
	var writer rooms.Writer
	var version int64
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT version, writes, final FROM room_writers WHERE room = $1 AND account_id = $2 FOR UPDATE
	`, string(room), uuid.UUID(account)).Scan(&version, &writer.Writes, &writer.Final)
	if errors.Is(err, sql.ErrNoRows) {
		return rooms.Writer{}, nil
	}
	if err != nil {
		return rooms.Writer{}, fmt.Errorf("failed to read whether %s writes in %s: %w", account, room, err)
	}
	writer.Version = uint64(version) //nolint:gosec // a clash's version, never negative.
	return writer, nil
}

func (s *Store) Keep(ctx context.Context, room messages.Room, account messages.AccountID, writer rooms.Writer) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO room_writers (room, account_id, version, writes, final) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (room, account_id) DO UPDATE SET
			version = greatest(EXCLUDED.version, room_writers.version), writes = EXCLUDED.writes, final = EXCLUDED.final
		WHERE NOT room_writers.final AND (EXCLUDED.final OR EXCLUDED.version > room_writers.version)
	`, string(room), uuid.UUID(account), int64(writer.Version), writer.Writes, writer.Final); err != nil { //nolint:gosec // a clash's version.
		return fmt.Errorf("failed to keep whether %s writes in %s: %w", account, room, err)
	}
	return nil
}

func (s *Store) Writer(ctx context.Context, room messages.Room, account messages.AccountID) (messages.Writer, error) {
	var writer messages.Writer
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT coalesce(room_writers.writes, false), rooms.closed
		FROM rooms LEFT JOIN room_writers ON room_writers.room = rooms.room AND room_writers.account_id = $2
		WHERE rooms.room = $1
	`, string(room), uuid.UUID(account)).Scan(&writer.Writes, &writer.Closed)
	if errors.Is(err, sql.ErrNoRows) {
		return messages.Writer{}, nil
	}
	if err != nil {
		return messages.Writer{}, fmt.Errorf("failed to read whether %s writes in %s: %w", account, room, err)
	}
	return writer, nil
}

func (s *Store) ForgetWriter(ctx context.Context, account messages.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		DELETE FROM room_writers WHERE account_id = $1
	`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget %s in the rooms: %w", account, err)
	}
	return nil
}

func (s *Store) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := s.db.On(ctx).ExecContext(ctx, `
		WITH old AS (SELECT room FROM rooms WHERE closed_at < $1),
		writers AS (DELETE FROM room_writers WHERE room IN (SELECT room FROM old))
		DELETE FROM rooms WHERE room IN (SELECT room FROM old)
	`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete the rooms closed before %s: %w", cutoff, err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to count the rooms deleted: %w", err)
	}
	return deleted, nil
}
