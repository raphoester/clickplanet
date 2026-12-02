package postgres_offers_store

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ offers.Store = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var document = protojson.UnmarshalOptions{DiscardUnknown: true}

func (s *Store) Offers(ctx context.Context) (offers.Offers, error) {
	var kept []byte
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return nil, fmt.Errorf("failed to read the offers: %w", err)
	}
	var message coinsv1.Rules
	if err := document.Unmarshal(kept, &message); err != nil {
		return nil, fmt.Errorf("the coin rules kept are no coins.v1.Rules: %w", err)
	}
	return offers.OffersOf(message.GetBonuses()) //nolint:wrapcheck // it names every offer that cannot be sold.
}

func (s *Store) Save(ctx context.Context, kept offers.Offers) error {
	document, err := protojson.Marshal(&coinsv1.Rules{Bonuses: kept.Snapshot()})
	if err != nil {
		return fmt.Errorf("failed to write the offers: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		UPDATE rules SET rules = jsonb_set(rules, '{bonuses}', coalesce($1::jsonb -> 'bonuses', '[]'::jsonb))
	`, string(document)); err != nil {
		return fmt.Errorf("failed to keep the offers: %w", err)
	}
	return nil
}
