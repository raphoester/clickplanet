package level_kept_query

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

func (q *PostgresQuery) LevelKept(ctx context.Context, account accounts.AccountID) (uint32, error) {
	var level uint32
	err := q.db.On(ctx).QueryRowContext(ctx, `SELECT level FROM levels WHERE account_id = $1`, uuid.UUID(account)).
		Scan(&level)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, nil
	case err != nil:
		return 0, fmt.Errorf("failed to read the level kept: %w", err)
	}
	return level, nil
}
