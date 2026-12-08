package postgres_guest_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guest"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
)

type Store struct {
	db cppg.Conn
}

var _ guest.Store = Store{}

func New(db cppg.Conn) Store {
	return Store{db: db}
}

func (s Store) Save(ctx context.Context, g guest.Guest, token guest.Token) error {
	if _, err := s.db.On(ctx).ExecContext(ctx,
		`INSERT INTO guests (id, token_hash, name, created_at) VALUES ($1, $2, $3, $4)`,
		uuid.UUID(g.ID), token.Hash(), string(g.Name), g.CreatedAt,
	); err != nil {
		return fmt.Errorf("failed to save guest %s: %w", g.ID, err)
	}
	return nil
}

func (s Store) ByToken(ctx context.Context, token guest.Token) (guest.Guest, error) {
	var (
		id   uuid.UUID
		name string
		g    guest.Guest
	)
	err := s.db.On(ctx).QueryRowContext(ctx,
		`SELECT id, name, created_at FROM guests WHERE token_hash = $1`, token.Hash(),
	).Scan(&id, &name, &g.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return guest.Guest{}, guest.ErrUnknown
	}
	if err != nil {
		return guest.Guest{}, fmt.Errorf("failed to read a guest by its token: %w", err)
	}
	g.ID, g.Name = guest.ID(id), guest.Name(name)
	return g, nil
}

func (s Store) Rename(ctx context.Context, id guest.ID, name guest.Name) error {
	result, err := s.db.On(ctx).ExecContext(ctx, `UPDATE guests SET name = $2 WHERE id = $1`, uuid.UUID(id), string(name))
	if err != nil {
		return fmt.Errorf("failed to rename guest %s: %w", id, err)
	}
	if renamed, err := result.RowsAffected(); err != nil || renamed == 0 {
		return fmt.Errorf("failed to rename guest %s: %w", id, guest.ErrUnknown)
	}
	return nil
}
