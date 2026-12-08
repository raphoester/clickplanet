package takes_by_country_query

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// A count below zero is a revert told before the takes it forgot: none to show yet.
const takesByCountry = `
	SELECT true, country, taken_for FROM takes_by_country WHERE account_id = $1 AND taken_for > 0
	UNION ALL
	SELECT false, country, taken_against FROM takes_by_country WHERE account_id = $1 AND taken_against > 0
	ORDER BY 3 DESC, 2
`

func (q *PostgresQuery) TakesByCountry(ctx context.Context, account accounts.AccountID) (*progressionv1.GetTakesByCountryResponse, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, takesByCountry, uuid.UUID(account))
	if err != nil {
		return nil, fmt.Errorf("failed to read the account's takes by country: %w", err)
	}
	defer func() { _ = rows.Close() }()

	answer := &progressionv1.GetTakesByCountryResponse{}
	for rows.Next() {
		var (
			playsFor bool
			country  = &progressionv1.CountryTiles{}
		)
		if err := rows.Scan(&playsFor, &country.CountryId, &country.Tiles); err != nil {
			return nil, fmt.Errorf("failed to read a country of the account's takes: %w", err)
		}
		if playsFor {
			answer.PlaysFor = append(answer.PlaysFor, country)
		} else {
			answer.PlaysAgainst = append(answer.PlaysAgainst, country)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the account's takes by country: %w", err)
	}
	return answer, nil
}
