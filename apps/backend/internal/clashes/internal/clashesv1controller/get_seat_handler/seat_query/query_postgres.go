package seat_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var ErrNoClash = errors.New("nobody opened that clash")

type Seat struct {
	Seated bool
	Over   bool
}

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

const seat = `
	SELECT
		EXISTS (SELECT 1 FROM players WHERE players.clash_id = clashes.clash_id AND players.account_id = $2),
		clashes.phase IN ('finished', 'cancelled')
	FROM clashes
	WHERE clashes.clash_id = $1
`

func (q *PostgresQuery) Seat(ctx context.Context, clash uuid.UUID, account uuid.UUID) (Seat, error) {
	var found Seat
	err := q.db.On(ctx).QueryRowContext(ctx, seat, clash, account).Scan(&found.Seated, &found.Over)
	if errors.Is(err, sql.ErrNoRows) {
		return Seat{}, fmt.Errorf("%w: %s", ErrNoClash, clash)
	}
	if err != nil {
		return Seat{}, fmt.Errorf("failed to read whether %s sits in clash %s: %w", account, clash, err)
	}
	return found, nil
}
