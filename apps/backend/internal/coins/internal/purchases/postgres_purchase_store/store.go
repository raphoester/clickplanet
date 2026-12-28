package postgres_purchase_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ purchases.Store = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) Purchase(ctx context.Context, id purchases.ID) (purchases.Purchase, error) {
	var (
		kept    purchases.Snapshot
		account uuid.UUID
		item    string
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT account_id, item, quantity, price, bought_at, delivered, kept, refunded FROM purchases WHERE id = $1
	`, uuid.UUID(id)).Scan(&account, &item, &kept.Offer.Quantity, &kept.Offer.Price, &kept.BoughtAt, &kept.Delivered,
		&kept.Kept, &kept.Refunded)
	if errors.Is(err, sql.ErrNoRows) {
		return purchases.Purchase{}, fmt.Errorf("%w: %s", purchases.ErrNoPurchase, id)
	}
	if err != nil {
		return purchases.Purchase{}, fmt.Errorf("failed to read purchase %s: %w", id, err)
	}
	kept.ID, kept.Account, kept.Offer.Item, kept.BoughtAt = id, wallets.AccountID(account), offers.Item(item), kept.BoughtAt.UTC()
	return kept.Restore(), nil
}

func (s *Store) Storage(ctx context.Context, account wallets.AccountID, item offers.Item) (purchases.Storage, error) {
	var storage purchases.Storage
	if err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT coalesce(max(kept), 0), coalesce(bool_or(NOT delivered), false)
		FROM purchases WHERE account_id = $1 AND item = $2 AND refunded < price
	`, uuid.UUID(account), string(item)).Scan(&storage.Level, &storage.Pending); err != nil {
		return purchases.Storage{}, fmt.Errorf("failed to check purchases of %s: %w", item, err)
	}
	return storage, nil
}

func (s *Store) Save(ctx context.Context, purchase purchases.Purchase) error {
	kept := purchase.TakeSnapshot()
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO purchases (id, account_id, item, quantity, price, bought_at, delivered, kept, refunded)
		VALUES ($1, $2, $3::item, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET delivered = excluded.delivered, kept = excluded.kept, refunded = excluded.refunded
	`, uuid.UUID(kept.ID), uuid.UUID(kept.Account), string(kept.Offer.Item), kept.Offer.Quantity,
		int64(kept.Offer.Price), kept.BoughtAt.UTC(), kept.Delivered, kept.Kept, int64(kept.Refunded)); err != nil { //nolint:gosec // prices the offers keep, far under MaxInt64.
		return fmt.Errorf("failed to keep purchase %s: %w", kept.ID, err)
	}
	return nil
}

func (s *Store) Forget(ctx context.Context, account wallets.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM purchases WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the purchases: %w", err)
	}
	return nil
}
