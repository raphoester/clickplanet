package decisions_query

import (
	"context"
	"fmt"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/decision_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Decisions(ctx context.Context, task decisions.Task, subject decisions.Subject, wrong bool, cursor string, limit int) ([]*arbitrationv1.DecisionFacts, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT `+decision_facts.Columns+`,
			left(coalesce(jsonb_path_query_first(content, '$.blocks[*].text') #>> '{}', ''), 120)
		FROM decisions WHERE task = $1 AND ($2 = '' OR subject = $2)
            AND (NOT $3 OR marked_at IS NOT NULL)
            AND ($4 = '' OR (asked_at, id) < (
                SELECT asked_at, id FROM decisions WHERE id = NULLIF($4, '')::uuid AND task = $1
            ))
        ORDER BY asked_at DESC, id DESC LIMIT $5
	`, string(task), string(subject), wrong, cursor, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read the decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var found []*arbitrationv1.DecisionFacts
	for rows.Next() {
		var excerpt string
		facts, err := decision_facts.Scan(rows, &excerpt)
		if err != nil {
			return nil, fmt.Errorf("failed to read a decision: %w", err)
		}
		facts.Excerpt = excerpt
		found = append(found, facts)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the decisions: %w", err)
	}
	return found, nil
}
