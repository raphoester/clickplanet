package emails_query

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// No row means in.
func (q *PostgresQuery) EmailsOn(ctx context.Context, account accounts.AccountID) (bool, error) {
	var on bool
	if err := q.db.On(ctx).QueryRowContext(ctx,
		`SELECT NOT EXISTS (SELECT 1 FROM optouts WHERE account_id = $1)`, uuid.UUID(account),
	).Scan(&on); err != nil {
		return false, fmt.Errorf("failed to read whether %s gets the marketing emails: %w", account, err)
	}
	return on, nil
}
