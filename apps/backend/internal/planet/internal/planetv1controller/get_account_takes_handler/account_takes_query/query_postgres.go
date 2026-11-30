package account_takes_query

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// The tiles ledger.Taking replays for each account: a take's own row, and each tile a spread, an enclose, a virus or a
// mine took. A forgotten event is grouped alone, by its position.
const takes = `
	WITH takes AS (
		SELECT events.account, events.position, events.forgotten, events.taken_at, events.country, events.previous
		FROM unnest($1::uuid[], $2::bigint[]) AS asked (account, before)
		JOIN ledger_events events ON events.account = asked.account
		WHERE events.kind = 'take' AND events.country <> '' AND events.position < asked.before
		UNION ALL
		SELECT events.account, events.position, events.forgotten, events.taken_at, events.country,
			COALESCE(taken->>'owner', '')
		FROM unnest($1::uuid[], $2::bigint[]) AS asked (account, before)
		JOIN ledger_events events ON events.account = asked.account,
			jsonb_array_elements(COALESCE(events.payload->'taken', '[]'::jsonb)) taken
		WHERE events.kind IN ('spread', 'enclose', 'virus', 'mine') AND events.country <> ''
			AND events.position < asked.before
	)
	SELECT account, country, previous, CASE WHEN forgotten THEN position END, CASE WHEN forgotten THEN taken_at END,
		count(*)
	FROM takes
	GROUP BY account, country, previous, CASE WHEN forgotten THEN position END, CASE WHEN forgotten THEN taken_at END
`

func (q *PostgresQuery) TakesBefore(
	ctx context.Context, accounts []ledger.AccountID, before map[ledger.AccountID]ledger.Position,
) (*planetv1.GetAccountTakesResponse, error) {
	var end int64
	if err := q.db.On(ctx).QueryRowContext(ctx, `SELECT COALESCE(max(position) + 1, 0) FROM ledger_events`).Scan(&end); err != nil {
		return nil, fmt.Errorf("failed to read the ledger's end: %w", err)
	}

	ids := make([]string, len(accounts))
	bounds := make([]int64, len(accounts))
	for i, account := range accounts {
		ids[i] = account.String()
		bounds[i] = end
		if bound, ok := before[account]; ok {
			bounds[i] = int64(bound) //nolint:gosec // a position fits a bigint.
		}
	}

	rows, err := q.db.On(ctx).QueryContext(ctx, takes, pq.Array(ids), pq.Array(bounds))
	if err != nil {
		return nil, fmt.Errorf("failed to read the accounts' takes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	read := map[string]*accountTakes{}
	for rows.Next() {
		var (
			account           uuid.UUID
			country, previous string
			forgotten         sql.NullInt64
			forgottenAt       sql.NullTime
			tiles             int64
		)
		if err := rows.Scan(&account, &country, &previous, &forgotten, &forgottenAt, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read an account's takes: %w", err)
		}
		taken := read[account.String()]
		if taken == nil {
			taken = &accountTakes{taken: map[string]map[string]uint32{}, forgotten: map[int64]*planetv1.TakesForgotten{}}
			read[account.String()] = taken
		}
		taken.add(country, previous, uint32(tiles)) //nolint:gosec // one account's takes of one pair.
		if forgotten.Valid {
			taken.forget(account.String(), forgotten.Int64, forgottenAt.Time, country, previous, uint32(tiles)) //nolint:gosec // as above.
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the accounts' takes: %w", err)
	}

	answer := &planetv1.GetAccountTakesResponse{End: uint64(end)} //nolint:gosec // CHECK (position >= 0).
	for _, account := range slices.Sorted(maps.Keys(read)) {
		answer.Accounts = append(answer.Accounts, read[account].answer(account))
	}
	return answer, nil
}

type accountTakes struct {
	taken     map[string]map[string]uint32
	forgotten map[int64]*planetv1.TakesForgotten
}

func (a *accountTakes) add(country, previous string, tiles uint32) {
	if a.taken[country] == nil {
		a.taken[country] = map[string]uint32{}
	}
	a.taken[country][previous] += tiles
}

func (a *accountTakes) forget(account string, position int64, at time.Time, country, previous string, tiles uint32) {
	event := a.forgotten[position]
	if event == nil {
		event = &planetv1.TakesForgotten{
			AccountId: account,
			Position:  uint64(position), //nolint:gosec // CHECK (position >= 0).
			TakenAt:   timestamppb.New(at.UTC()),
			Taken:     &planetv1.FlagTakes{Country: country},
		}
		a.forgotten[position] = event
	}
	event.Taken.From = append(event.Taken.From, &planetv1.PreviousTiles{Previous: previous, Tiles: tiles})
}

func (a *accountTakes) answer(account string) *planetv1.AccountTakes {
	answer := &planetv1.AccountTakes{AccountId: account}
	for _, country := range slices.Sorted(maps.Keys(a.taken)) {
		taken := &planetv1.FlagTakes{Country: country}
		for _, previous := range slices.Sorted(maps.Keys(a.taken[country])) {
			taken.From = append(taken.From, &planetv1.PreviousTiles{Previous: previous, Tiles: a.taken[country][previous]})
		}
		answer.Taken = append(answer.Taken, taken)
	}
	for _, position := range slices.Sorted(maps.Keys(a.forgotten)) {
		event := a.forgotten[position]
		slices.SortFunc(event.Taken.From, func(a, b *planetv1.PreviousTiles) int {
			return cmp.Compare(a.GetPrevious(), b.GetPrevious())
		})
		answer.Forgotten = append(answer.Forgotten, event)
	}
	return answer
}
