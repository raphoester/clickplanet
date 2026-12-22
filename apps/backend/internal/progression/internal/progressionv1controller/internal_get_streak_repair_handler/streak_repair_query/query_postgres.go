package streak_repair_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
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

// Stats.Repairable in SQL. Pick the latest loss before testing its length.
// Losing a one-day run must not offer an earlier streak again.
const candidate = `
	SELECT to_char(lost_on, 'YYYY-MM-DD'), days
	FROM (
		SELECT lost_on, days
		FROM stats CROSS JOIN LATERAL (VALUES
			(streak_last_day + freezes_held::int + 2, streak_current),
			(streak_lost_on, streak_lost_days)
		) AS runs(lost_on, days)
		WHERE account_id = $1 AND lost_on <= $2::date
		ORDER BY lost_on DESC LIMIT 1
	) latest WHERE days >= 2`

func (q *PostgresQuery) StreakRepair(ctx context.Context, account accounts.AccountID) (*progressionv1.InternalGetStreakRepairResponse, error) {
	answer := &progressionv1.InternalGetStreakRepairResponse{}
	err := q.db.On(ctx).QueryRowContext(ctx, candidate, uuid.UUID(account), q.clock.Now().UTC().Format(time.DateOnly)).
		Scan(&answer.LostOn, &answer.Days)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("read the latest streak loss: %w", err)
	}
	return answer, nil
}
