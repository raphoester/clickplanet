package last_seen

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresProjection(db cppg.Conn) *PostgresProjection {
	return &PostgresProjection{db: db}
}

type PostgresProjection struct {
	db cppg.Conn
}

func (p *PostgresProjection) Seen(ctx context.Context, account players.AccountID, at time.Time) error {
	if _, err := p.db.On(ctx).ExecContext(ctx, `
		INSERT INTO last_seen (account_id, seen_at) VALUES ($1, $2)
		ON CONFLICT (account_id) DO UPDATE SET seen_at = excluded.seen_at
		WHERE last_seen.seen_at < excluded.seen_at - interval '1 minute'
	`, uuid.UUID(account), at); err != nil {
		return fmt.Errorf("failed to keep when the account was seen: %w", err)
	}
	return nil
}

func (p *PostgresProjection) Left(ctx context.Context, account players.AccountID, at time.Time) error {
	if _, err := p.db.On(ctx).ExecContext(ctx, `
		UPDATE last_seen SET seen_at = $2 WHERE account_id = $1 AND seen_at < $2
	`, uuid.UUID(account), at); err != nil {
		return fmt.Errorf("failed to keep when the account left: %w", err)
	}
	return nil
}

func (p *PostgresProjection) Forget(ctx context.Context, account players.AccountID) error {
	if _, err := p.db.On(ctx).ExecContext(ctx, `DELETE FROM last_seen WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget when the account was seen: %w", err)
	}
	return nil
}
