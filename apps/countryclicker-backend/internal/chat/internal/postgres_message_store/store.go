package postgres_message_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
)

type Store struct {
	db cppg.Conn
}

var _ message.Store = Store{}

func New(db cppg.Conn) Store {
	return Store{db: db}
}

func (s Store) Append(ctx context.Context, record message.Record) error {
	m := record.Message
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO messages (id, room, guest, name, text, ip, user_agent, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		uuid.UUID(m.ID), uuid.UUID(m.Room), uuid.UUID(m.Sender), m.Name, m.Text, record.IP, record.UserAgent, m.SentAt,
	); err != nil {
		return fmt.Errorf("failed to keep the message %s: %w", m.ID, err)
	}
	return nil
}

func (s Store) History(ctx context.Context, room message.Room, since time.Time, limit int) ([]message.Snapshot, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT id, guest, name, text, sent_at FROM messages
		WHERE room = $1 AND sent_at >= $2
		  AND NOT EXISTS (SELECT 1 FROM removals WHERE removals.message = messages.id)
		ORDER BY sent_at DESC, seq DESC
		LIMIT $3`,
		uuid.UUID(room), since, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to read the room %s's messages: %w", room, err)
	}
	defer func() { _ = rows.Close() }()
	var history []message.Snapshot
	for rows.Next() {
		var (
			id, guest uuid.UUID
			m         = message.Snapshot{Room: room}
		)
		if err := rows.Scan(&id, &guest, &m.Name, &m.Text, &m.SentAt); err != nil {
			return nil, fmt.Errorf("failed to read a message of the room %s: %w", room, err)
		}
		m.ID, m.Sender = message.ID(id), message.Guest(guest)
		history = append(history, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the room %s's messages: %w", room, err)
	}
	slices.Reverse(history)
	return history, nil
}

func (s Store) Report(ctx context.Context, report message.Report) (message.Reported, error) {
	var (
		room, sender uuid.UUID
		first        bool
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		WITH kept AS (SELECT id, room, guest FROM messages WHERE id = $1),
		     reported AS (
		         INSERT INTO reports (message, reporter, reported_at)
		         SELECT id, $2, $3 FROM kept
		         ON CONFLICT (message, reporter) DO NOTHING
		         RETURNING 1)
		SELECT kept.room, kept.guest, EXISTS (SELECT 1 FROM reported) FROM kept`,
		uuid.UUID(report.Message), uuid.UUID(report.Reporter), report.At,
	).Scan(&room, &sender, &first)
	if errors.Is(err, sql.ErrNoRows) {
		return message.Reported{}, fmt.Errorf("%w: %s", message.ErrNotKept, report.Message)
	}
	if err != nil {
		return message.Reported{}, fmt.Errorf("failed to keep the report of %s: %w", report.Message, err)
	}
	return message.Reported{Room: message.Room(room), Sender: message.Guest(sender), First: first}, nil
}

func (s Store) RemovalsAfter(ctx context.Context, seq int64) ([]message.Removal, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT removals.seq, messages.id, messages.room FROM removals
		JOIN messages ON messages.id = removals.message
		WHERE removals.seq > $1
		ORDER BY removals.seq`,
		seq,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to read the removals after %d: %w", seq, err)
	}
	defer func() { _ = rows.Close() }()
	var removed []message.Removal
	for rows.Next() {
		var (
			id, room uuid.UUID
			removal  message.Removal
		)
		if err := rows.Scan(&removal.Seq, &id, &room); err != nil {
			return nil, fmt.Errorf("failed to read a removal after %d: %w", seq, err)
		}
		removal.Message, removal.Room = message.ID(id), message.Room(room)
		removed = append(removed, removal)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the removals after %d: %w", seq, err)
	}
	return removed, nil
}

func (s Store) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM messages WHERE sent_at < $1`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete the messages before %s: %w", cutoff, err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to count the messages deleted: %w", err)
	}
	return deleted, nil
}
