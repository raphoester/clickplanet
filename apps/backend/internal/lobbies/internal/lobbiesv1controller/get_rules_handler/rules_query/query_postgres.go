package rules_query

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// The document as postgres_rules_store keeps it.
func (q *PostgresQuery) Rules(ctx context.Context) (*lobbiesv1.GetRulesResponse, error) {
	var kept []byte
	if err := q.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return nil, fmt.Errorf("failed to read the lobbies' rules: %w", err)
	}
	var message lobbiesv1.Rules
	if err := protojson.Unmarshal(kept, &message); err != nil {
		return nil, fmt.Errorf("the lobbies' rules kept are no lobbies.v1.Rules: %w", err)
	}
	return &lobbiesv1.GetRulesResponse{Rules: &message}, nil
}
