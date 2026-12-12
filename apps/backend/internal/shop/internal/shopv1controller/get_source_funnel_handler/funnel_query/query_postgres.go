// Package funnel_query reads, per source a checkout carried, the Stripe pages opened and the ones paid.
package funnel_query

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

func NewPostgresQuery(db cppg.Conn) PostgresQuery {
	return PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// A page paid is a payment of its source: a week's page, or a month's or a year's first invoice, kept once per
// payment however often and in whatever order Stripe told it. A renewal keeps no source, and a refund later keeps its
// payment.
const funnel = `
	SELECT asked.source,
		(SELECT count(*) FROM checkouts WHERE checkouts.source = asked.source AND session_id IS NOT NULL),
		(SELECT count(*) FROM payments WHERE payments.source = asked.source)
	FROM unnest($1::text[]) WITH ORDINALITY AS asked(source, position)
	ORDER BY asked.position
`

func (q PostgresQuery) Funnel(ctx context.Context, sources []orders.Source) (*shopv1.GetSourceFunnelResponse, error) {
	tags := make([]string, 0, len(sources))
	for _, source := range sources {
		tags = append(tags, source.String())
	}
	rows, err := q.db.On(ctx).QueryContext(ctx, funnel, pq.Array(tags))
	if err != nil {
		return nil, fmt.Errorf("failed to read the sources' funnel: %w", err)
	}
	defer func() { _ = rows.Close() }()
	answer := &shopv1.GetSourceFunnelResponse{Funnels: make([]*shopv1.SourceFunnel, 0, len(sources))}
	for rows.Next() {
		var funnel shopv1.SourceFunnel
		if err := rows.Scan(&funnel.Source, &funnel.Opened, &funnel.Paid); err != nil {
			return nil, fmt.Errorf("failed to read a source's funnel: %w", err)
		}
		answer.Funnels = append(answer.Funnels, &funnel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the sources' funnel: %w", err)
	}
	return answer, nil
}
