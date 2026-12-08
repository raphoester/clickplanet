package postgres_sale_store

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var _ flagtime.SaleStore = (*Store)(nil)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// Store keeps the flag time half of coins.rules, beside the rates and the bonuses.
type Store struct {
	db cppg.Conn
}

var document = protojson.UnmarshalOptions{DiscardUnknown: true}

func (s *Store) Sale(ctx context.Context) (flagtime.Sale, error) {
	var kept []byte
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return flagtime.Sale{}, fmt.Errorf("failed to read the flag time on sale: %w", err)
	}
	var message coinsv1.Rules
	if err := document.Unmarshal(kept, &message); err != nil {
		return flagtime.Sale{}, fmt.Errorf("the coin rules kept are no coins.v1.Rules: %w", err)
	}
	return flagtime.SaleOf(message.GetFlagTime()) //nolint:wrapcheck // it names every offer that cannot be sold.
}

func (s *Store) Save(ctx context.Context, sale flagtime.Sale) error {
	document, err := protojson.Marshal(sale.Snapshot())
	if err != nil {
		return fmt.Errorf("failed to write the flag time on sale: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `UPDATE rules SET rules = jsonb_set(rules, '{flagTime}', $1::jsonb)`,
		string(document)); err != nil {
		return fmt.Errorf("failed to keep the flag time on sale: %w", err)
	}
	return nil
}
