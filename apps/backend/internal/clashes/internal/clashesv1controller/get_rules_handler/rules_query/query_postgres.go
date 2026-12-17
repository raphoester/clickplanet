package rules_query

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Rules(ctx context.Context) (*clashesv1.GetRulesResponse, error) {
	var kept []byte
	if err := q.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return nil, fmt.Errorf("failed to read the clashes' rules: %w", err)
	}
	var message clashesv1.Rules
	if err := protojson.Unmarshal(kept, &message); err != nil {
		return nil, fmt.Errorf("the clashes' rules kept are no clashes.v1.Rules: %w", err)
	}
	// Older persisted rules may still carry the retired tester allowlist.
	message.TesterAccountIds = nil
	return &clashesv1.GetRulesResponse{Rules: &message}, nil
}
