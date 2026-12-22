package titles_query

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/progressionread"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Titles interface {
	Shown(held []string) []*progressionv1.Title
	Worn(held []string, choice string) *progressionv1.Title
	Tracks(held []string, career progressionread.Career) []*progressionv1.Track
}

func NewPostgresQuery(db cppg.Conn, titles Titles, clock cptime.Clock) *PostgresQuery {
	return &PostgresQuery{db: db, titles: titles, clock: clock}
}

type PostgresQuery struct {
	db     cppg.Conn
	titles Titles
	clock  cptime.Clock
}

const career = `
	SELECT
		COALESCE(stats.tiles_taken, 0),
		` + progressionread.StreakNow + `,
		COALESCE(stats.messages_sent, 0),
		COALESCE(stats.bombs_dropped, 0),
		COALESCE(stats.tiles_fortified, 0),
		COALESCE(stats.bonuses_claimed, 0),
		COALESCE(stats.right_answers, 0),
		COALESCE(stats.missions_done, 0),
		COALESCE(stats.fish_fried, 0),
		COALESCE(stats.void_strikes, 0),
		COALESCE(worn_titles.title, ''),
		COALESCE(
			(SELECT array_agg(titles.title ORDER BY titles.earned_at, titles.title) FROM titles WHERE titles.account_id = asked.account_id),
			'{}'
		)
	FROM (SELECT $1::uuid AS account_id) asked
	LEFT JOIN stats ON stats.account_id = asked.account_id
	LEFT JOIN worn_titles ON worn_titles.account_id = asked.account_id
`

func (q *PostgresQuery) Titles(ctx context.Context, account cpsession.AccountID) (*progressionv1.GetTitlesResponse, error) {
	var (
		progress progressionread.Career
		choice   string
		held     []string
	)
	if err := q.db.On(ctx).QueryRowContext(ctx, career, uuid.UUID(account), q.clock.Now().UTC().Format(time.DateOnly)).Scan(
		&progress.TilesTaken, &progress.StreakNow, &progress.MessagesSent,
		&progress.BombsDropped, &progress.TilesFortified, &progress.BonusesClaimed, &progress.RightAnswers, &progress.MissionsDone,
		&progress.FishFried, &progress.VoidStrikes,
		&choice, pq.Array(&held),
	); err != nil {
		return nil, fmt.Errorf("failed to read the titles: %w", err)
	}

	return &progressionv1.GetTitlesResponse{
		Worn:     q.titles.Worn(held, choice),
		Wearable: q.titles.Shown(held),
		Tracks:   q.titles.Tracks(held, progress),
	}, nil
}
