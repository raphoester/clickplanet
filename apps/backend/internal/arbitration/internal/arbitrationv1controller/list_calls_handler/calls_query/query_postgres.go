package calls_query

import (
	"context"
	"fmt"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/call_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// Calls reads a subject's calls, the latest first.
func (q *PostgresQuery) Calls(ctx context.Context, task calls.Task, subject calls.Subject) ([]*arbitrationv1.CallFacts, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT `+call_facts.Columns+`
		FROM calls WHERE task = $1::task AND subject = $2 ORDER BY asked_at DESC, id
	`, string(task), string(subject))
	if err != nil {
		return nil, fmt.Errorf("failed to read the calls: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var found []*arbitrationv1.CallFacts
	for rows.Next() {
		facts, err := call_facts.Scan(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to read a call: %w", err)
		}
		found = append(found, facts)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the calls: %w", err)
	}
	return found, nil
}
