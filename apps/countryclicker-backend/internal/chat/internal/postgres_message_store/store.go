package postgres_message_store

import (
	"context"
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

func (s Store) Report(ctx context.Context, report message.Report) error {
	var kept bool
	err := s.db.On(ctx).QueryRowContext(ctx, `
		WITH kept AS (SELECT id FROM messages WHERE id = $1),
		     reported AS (
		         INSERT INTO reports (message, reporter, reported_at)
		         SELECT id, $2, $3 FROM kept
		         ON CONFLICT (message, reporter) DO NOTHING)
		SELECT EXISTS (SELECT 1 FROM kept)`,
		uuid.UUID(report.Message), uuid.UUID(report.Reporter), report.At,
	).Scan(&kept)
	if err != nil {
		return fmt.Errorf("failed to keep the report of %s: %w", report.Message, err)
	}
	if !kept {
		return fmt.Errorf("%w: %s", message.ErrNotKept, report.Message)
	}
	return nil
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
