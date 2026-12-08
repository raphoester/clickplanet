package languages_query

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

const kept = `
	SELECT asked.account_id::text, languages.language::text, languages.picked
	FROM (
		SELECT account_id, min(position) AS position
		FROM unnest($1::uuid[]) WITH ORDINALITY AS asked (account_id, position)
		GROUP BY account_id
	) asked
	JOIN languages ON languages.account_id = asked.account_id
	ORDER BY asked.position
`

func (q *PostgresQuery) Languages(ctx context.Context, accounts []cpsession.AccountID) (*playerv1.GetLanguagesResponse, error) {
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.String())
	}

	rows, err := q.db.On(ctx).QueryContext(ctx, kept, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("failed to read the languages: %w", err)
	}
	defer func() { _ = rows.Close() }()

	answer := &playerv1.GetLanguagesResponse{Languages: make([]*playerv1.AccountLanguage, 0, len(accounts))}
	for rows.Next() {
		found := &playerv1.AccountLanguage{Language: &playerv1.Language{}}
		if err := rows.Scan(&found.AccountId, &found.Language.Tag, &found.Language.Picked); err != nil {
			return nil, fmt.Errorf("failed to scan a language: %w", err)
		}
		answer.Languages = append(answer.Languages, found)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the languages: %w", err)
	}
	return answer, nil
}
