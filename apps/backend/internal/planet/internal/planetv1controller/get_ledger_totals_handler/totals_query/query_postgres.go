package totals_query

import (
	"context"
	"fmt"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/postgres_archived"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

const totals = `
	SELECT
		count(*) FILTER (WHERE kind = 'take'),
		count(*) FILTER (WHERE kind = 'strike'),
		count(*) FILTER (WHERE kind = 'spread'),
		count(*) FILTER (WHERE kind = 'enclose'),
		count(*) FILTER (WHERE kind = 'bomb'),
		count(*) FILTER (WHERE kind = 'shield'),
		count(*) FILTER (WHERE kind = 'fortify'),
		count(*) FILTER (WHERE kind = 'virus'),
		count(*) FILTER (WHERE kind = 'mine'),
		count(DISTINCT account)
	FROM ledger_events
	WHERE position >= $3 AND position < $4 AND taken_at >= $1 AND taken_at < $2
`

func (q *PostgresQuery) Totals(ctx context.Context, since, until time.Time) (*planetv1.LedgerTotals, error) {
	db := q.db.On(ctx)
	archived, err := postgres_archived.Before(ctx, db)
	if err != nil {
		return nil, err //nolint:wrapcheck // Before names the read.
	}
	if since.Before(archived) {
		return nil, fmt.Errorf("%w: the totals from %s count rows from before %s", archives.ErrArchived, since, archived)
	}
	from, err := postgres_ledger_positions.From(ctx, db, since)
	if err != nil {
		return nil, err //nolint:wrapcheck // From names the read.
	}
	to, err := postgres_ledger_positions.Until(ctx, db, until)
	if err != nil {
		return nil, err //nolint:wrapcheck // Until names the read.
	}
	answer := &planetv1.LedgerTotals{}
	err = db.QueryRowContext(ctx, totals, since, until, int64(from), int64(to)).Scan( //nolint:gosec // positions fit a bigint.
		&answer.Takes, &answer.Strikes, &answer.Spreads, &answer.Encloses, &answer.Bombs, &answer.Shields, &answer.Fortifies,
		&answer.Viruses, &answer.Mines, &answer.Accounts,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to count the ledger's events from %s to %s: %w", since, until, err)
	}
	return answer, nil
}
