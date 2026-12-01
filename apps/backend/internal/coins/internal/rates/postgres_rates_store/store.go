package postgres_rates_store

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ rates.Store = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

func (s *Store) Rates(ctx context.Context) (rates.Rates, error) {
	var kept []byte
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT rates FROM rates`).Scan(&kept); err != nil {
		return nil, fmt.Errorf("failed to read the coin rates: %w", err)
	}
	var message coinsv1.Rules
	if err := protojson.Unmarshal(kept, &message); err != nil {
		return nil, fmt.Errorf("the coin rates kept are no coins.v1.Rules: %w", err)
	}
	return rates.RatesOf(&message) //nolint:wrapcheck // it names every rate that cannot play.
}

func (s *Store) Save(ctx context.Context, kept rates.Rates) error {
	document, err := protojson.Marshal(kept.Snapshot())
	if err != nil {
		return fmt.Errorf("failed to write the coin rates: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO rates (rates) VALUES ($1) ON CONFLICT (singleton) DO UPDATE SET rates = EXCLUDED.rates
	`, string(document)); err != nil {
		return fmt.Errorf("failed to keep the coin rates: %w", err)
	}
	return nil
}
