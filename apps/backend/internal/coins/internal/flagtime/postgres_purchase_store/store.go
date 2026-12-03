package postgres_purchase_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ flagtime.Store = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) Purchase(ctx context.Context, id flagtime.ID) (flagtime.Purchase, error) {
	var (
		kept    flagtime.Snapshot
		account uuid.UUID
		period  string
		price   int64
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT account_id, period, price, bought_at, delivered, refunded FROM flag_time_purchases WHERE id = $1
	`, uuid.UUID(id)).Scan(&account, &period, &price, &kept.BoughtAt, &kept.Delivered, &kept.Refunded)
	if errors.Is(err, sql.ErrNoRows) {
		return flagtime.Purchase{}, fmt.Errorf("%w: %s", flagtime.ErrNoPurchase, id)
	}
	if err != nil {
		return flagtime.Purchase{}, fmt.Errorf("failed to read flag time purchase %s: %w", id, err)
	}
	kept.ID, kept.Account, kept.BoughtAt = id, wallets.AccountID(account), kept.BoughtAt.UTC()
	kept.Offer = flagtime.Offer{Period: flagtime.Period(period), Price: uint64(price)} //nolint:gosec // a check keeps it above 0.
	return kept.Restore(), nil
}

func (s *Store) Save(ctx context.Context, purchase flagtime.Purchase) error {
	kept := purchase.TakeSnapshot()
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO flag_time_purchases (id, account_id, period, price, bought_at, delivered, refunded)
		VALUES ($1, $2, $3::time_period, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET delivered = excluded.delivered, refunded = excluded.refunded
	`, uuid.UUID(kept.ID), uuid.UUID(kept.Account), string(kept.Offer.Period), int64(kept.Offer.Price), //nolint:gosec // prices the sale keeps, far under MaxInt64.
		kept.BoughtAt.UTC(), kept.Delivered, kept.Refunded); err != nil {
		return fmt.Errorf("failed to keep flag time purchase %s: %w", kept.ID, err)
	}
	return nil
}

func (s *Store) Forget(ctx context.Context, account wallets.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM flag_time_purchases WHERE account_id = $1`,
		uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the flag time purchases: %w", err)
	}
	return nil
}
