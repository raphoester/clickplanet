package postgres_inbox

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

func New(db cppg.Conn) *Inbox {
	return &Inbox{db: db}
}

type Inbox struct {
	db cppg.Conn
}

var _ notices.Inbox = (*Inbox)(nil)

func (i *Inbox) Keep(ctx context.Context, id notices.EventID, at time.Time) (bool, error) {
	result, err := i.db.On(ctx).ExecContext(ctx,
		`INSERT INTO stripe_events (id, received_at) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`, id.String(), at.UTC())
	if err != nil {
		return false, fmt.Errorf("failed to keep the event %s: %w", id, err)
	}
	kept, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to count the event %s kept: %w", id, err)
	}
	return kept == 1, nil
}

// A terminal notice may arrive before the checkout is saved. Keep both of Stripe's references to match it later.
func (i *Inbox) KeepOutcome(ctx context.Context, notice notices.Notice) error {
	_, err := i.db.On(ctx).ExecContext(ctx, `
        INSERT INTO stripe_events (id, received_at, session_id, checkout_id, outcome)
        VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
		notice.Event.String(), notice.At.UTC(), notice.Session.String(), string(notice.Checkout), string(notice.Kind))
	if err != nil {
		return fmt.Errorf("failed to keep the checkout outcome: %w", err)
	}
	return nil
}

// "shpi" serializes payment and reversal even before either row exists.
const intentLock = 0x73687069

func (i *Inbox) LockIntent(ctx context.Context, intent payments.IntentID) (time.Time, error) {
	tx := i.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, intentLock, intent.String()); err != nil {
		return time.Time{}, fmt.Errorf("failed to lock a payment intent: %w", err)
	}
	hash := sha256.Sum256([]byte(intent))
	var reversed sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT MIN(received_at) FROM stripe_events WHERE reversed_intent = $1`,
		hash[:]).Scan(&reversed); err != nil {
		return time.Time{}, fmt.Errorf("failed to read a prior reversal: %w", err)
	}
	return reversed.Time.UTC(), nil
}

func (i *Inbox) RememberReversal(ctx context.Context, id notices.EventID, intent payments.IntentID) error {
	hash := sha256.Sum256([]byte(intent))
	if _, err := i.db.On(ctx).ExecContext(ctx, `UPDATE stripe_events SET reversed_intent = $1 WHERE id = $2`,
		hash[:], id.String()); err != nil {
		return fmt.Errorf("failed to keep an early reversal: %w", err)
	}
	return nil
}
