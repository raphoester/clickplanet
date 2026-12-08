package forgetting

import (
	"context"
	"fmt"
	"strconv"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Forgetting string

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

const counted = `SELECT COALESCE((SELECT forgetting FROM ledger_forgetting), 0)`

func (q *PostgresQuery) Forgetting(ctx context.Context) (Forgetting, error) {
	var forgetting int64
	if err := q.db.On(ctx).QueryRowContext(ctx, counted).Scan(&forgetting); err != nil {
		return "", fmt.Errorf("failed to read what the reverts forgot: %w", err)
	}
	return Forgetting(strconv.FormatInt(forgetting, 10)), nil
}
