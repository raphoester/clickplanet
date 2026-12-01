// Package leaving_query reads which accounts are leaving: the departure player keeps for each, its latest decision.
package leaving_query

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Leaving(ctx context.Context, accounts []cpsession.AccountID) (*playerv1.GetLeavingResponse, error) {
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.String())
	}

	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT account_id::text FROM departures WHERE account_id = ANY($1::uuid[]) AND leaving ORDER BY account_id
	`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("failed to read the accounts leaving: %w", err)
	}
	defer func() { _ = rows.Close() }()

	answer := &playerv1.GetLeavingResponse{AccountIds: []string{}}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan an account leaving: %w", err)
		}
		answer.AccountIds = append(answer.AccountIds, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the accounts leaving: %w", err)
	}
	return answer, nil
}
