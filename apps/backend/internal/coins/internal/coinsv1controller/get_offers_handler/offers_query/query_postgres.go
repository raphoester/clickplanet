package offers_query

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

var document = protojson.UnmarshalOptions{DiscardUnknown: true}

func (q *PostgresQuery) Offers(ctx context.Context) (*coinsv1.GetOffersResponse, error) {
	var kept []byte
	if err := q.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return nil, fmt.Errorf("failed to read the offers: %w", err)
	}
	var rules coinsv1.Rules
	if err := document.Unmarshal(kept, &rules); err != nil {
		return nil, fmt.Errorf("the coin rules kept are no coins.v1.Rules: %w", err)
	}
	return &coinsv1.GetOffersResponse{Offers: rules.GetBonuses(), FlagTime: rules.GetFlagTime()}, nil
}
