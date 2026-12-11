package stats_query

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/progressionread"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func NewPostgresQuery(db cppg.Conn, clock cptime.Clock) *PostgresQuery {
	return &PostgresQuery{db: db, clock: clock}
}

type PostgresQuery struct {
	db    cppg.Conn
	clock cptime.Clock
}

// Zeros for an account with no row yet: a guest before its first take is one.
const stats = `
	SELECT
		COALESCE(stats.tiles_taken, 0),
		` + progressionread.StreakNow + `,
		COALESCE(stats.streak_best, 0),
		COALESCE(to_char(stats.streak_last_day, 'YYYY-MM-DD'), ''),
		` + progressionread.FreezesNow + `,
		` + progressionread.FrozenNow + `
	FROM (SELECT $1::uuid AS account_id) asked
	LEFT JOIN stats ON stats.account_id = asked.account_id
`

func (q *PostgresQuery) Stats(ctx context.Context, account accounts.AccountID) (*progressionv1.GetStatsResponse, error) {
	read := &progressionv1.Stats{}
	if err := q.db.On(ctx).QueryRowContext(ctx, stats, uuid.UUID(account), q.clock.Now().UTC().Format(time.DateOnly)).Scan(
		&read.TilesTaken, &read.StreakCurrent, &read.StreakBest, &read.StreakLastDay, &read.FreezesHeld, pq.Array(&read.FrozenDays),
	); err != nil {
		return nil, fmt.Errorf("failed to read the stats: %w", err)
	}
	return &progressionv1.GetStatsResponse{Stats: read}, nil
}
