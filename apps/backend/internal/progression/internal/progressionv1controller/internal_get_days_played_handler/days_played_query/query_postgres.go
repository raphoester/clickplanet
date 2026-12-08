package days_played_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) DaysPlayed(ctx context.Context, account accounts.AccountID) (uint64, error) {
	var days uint64
	err := q.db.On(ctx).QueryRowContext(ctx, `SELECT days_played FROM stats WHERE account_id = $1`, uuid.UUID(account)).
		Scan(&days)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, nil
	case err != nil:
		return 0, fmt.Errorf("failed to read the days played: %w", err)
	}

	return days, nil
}
