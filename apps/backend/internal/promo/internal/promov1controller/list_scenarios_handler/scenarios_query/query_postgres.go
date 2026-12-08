// Package scenarios_query reads every scenario as kept: each one is promo.v1.Scenario as protojson.
package scenarios_query

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// audiences is what a scenario may name, the code's.
func NewPostgresQuery(db cppg.Conn, audiences []string) PostgresQuery {
	return PostgresQuery{db: db, audiences: audiences}
}

type PostgresQuery struct {
	db        cppg.Conn
	audiences []string
}

func (q PostgresQuery) Scenarios(ctx context.Context) (*promov1.ListScenariosResponse, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `SELECT document FROM scenarios ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the scenarios: %w", err)
	}
	defer func() { _ = rows.Close() }()
	answer := &promov1.ListScenariosResponse{Audiences: q.audiences}
	for rows.Next() {
		var document []byte
		if err := rows.Scan(&document); err != nil {
			return nil, fmt.Errorf("failed to read a scenario: %w", err)
		}
		scenario := &promov1.Scenario{}
		if err := protojson.Unmarshal(document, scenario); err != nil {
			return nil, fmt.Errorf("a scenario kept is no promo.v1.Scenario: %w", err)
		}
		answer.Scenarios = append(answer.Scenarios, scenario)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the scenarios: %w", err)
	}
	return answer, nil
}
