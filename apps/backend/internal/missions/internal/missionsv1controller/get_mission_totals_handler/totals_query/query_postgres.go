package totals_query

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const longest = 31 * 24 * time.Hour

var (
	ErrInvalidWindow = errors.New("the totals are read over a since before its until, at most 31 days apart")
	ErrUnknownKind   = errors.New("not a kind of mission")
)

// The names postgres_mission_store keeps each kind under: the parity test reads back every kind it keeps.
var kinds = map[string]missionsv1.MissionKind{
	"take_for":       missionsv1.MissionKind_MISSION_KIND_TAKE_FOR,
	"take_from":      missionsv1.MissionKind_MISSION_KIND_TAKE_FROM,
	"take_in":        missionsv1.MissionKind_MISSION_KIND_TAKE_IN,
	"take_from_in":   missionsv1.MissionKind_MISSION_KIND_TAKE_FROM_IN,
	"catch_boxes":    missionsv1.MissionKind_MISSION_KIND_CATCH_BOXES,
	"answer_quizzes": missionsv1.MissionKind_MISSION_KIND_ANSWER_QUIZZES,
	"bomb_in":        missionsv1.MissionKind_MISSION_KIND_BOMB_IN,
	"shield_tiles":   missionsv1.MissionKind_MISSION_KIND_SHIELD_TILES,
	"fortify_tiles":  missionsv1.MissionKind_MISSION_KIND_FORTIFY_TILES,
}

func NewPostgresQuery(db cppg.Conn, clock cptime.Clock) *PostgresQuery {
	return &PostgresQuery{db: db, clock: clock}
}

type PostgresQuery struct {
	db    cppg.Conn
	clock cptime.Clock
}

// Every mission drawn in each UTC day that started in the window. A mission is done once its progress reaches its
// goal, and progress stops there.
const drawn = `
	WITH told AS (
		SELECT to_char(starts_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS day_id, starts_at, starts_at + interval '1 day' AS ends_at
		FROM generate_series(
			date_trunc('day', $1::timestamptz AT TIME ZONE 'UTC') AT TIME ZONE 'UTC', $2::timestamptz, interval '1 day'
		) AS starts_at
		WHERE starts_at >= $1 AND starts_at < $2
	), drawn AS (
		SELECT told.day_id AS day, m.account_id, m.kind::text AS kind, (m.payload->>'goal')::bigint AS goal,
		       m.progress::bigint AS progress, m.done_at IS NOT NULL AS done, m.paid
		FROM told
		JOIN drawn_missions AS m ON m.drawn_at >= told.starts_at AND m.drawn_at < told.ends_at
	)`

const byDay = drawn + `
	SELECT told.day_id, told.starts_at, told.ends_at, count(a.account_id), count(a.account_id) FILTER (WHERE a.done > 0)
	FROM told LEFT JOIN (
		SELECT day, account_id, count(*) FILTER (WHERE done) AS done FROM drawn GROUP BY day, account_id
	) AS a ON a.day = told.day_id
	GROUP BY told.day_id, told.starts_at, told.ends_at
	ORDER BY told.starts_at`

const byKind = drawn + `
	SELECT day, kind, count(*), count(*) FILTER (WHERE progress > 0), count(*) FILTER (WHERE done),
	       count(*) FILTER (WHERE paid), sum(goal), sum(progress)
	FROM drawn GROUP BY day, kind`

// Unset until is now.
func (q *PostgresQuery) Totals(ctx context.Context, since, until time.Time) (*missionsv1.GetMissionTotalsResponse, error) {
	if until.IsZero() {
		until = q.clock.Now()
	}
	if since.IsZero() || !since.Before(until) || until.Sub(since) > longest {
		return nil, ErrInvalidWindow
	}

	days, err := q.days(ctx, since, until)
	if err != nil {
		return nil, err
	}
	if err := q.kinds(ctx, since, until, days); err != nil {
		return nil, err
	}
	for _, day := range days {
		slices.SortFunc(day.Kinds, func(a, b *missionsv1.KindTotals) int { return cmp.Compare(a.GetKind(), b.GetKind()) })
	}
	return &missionsv1.GetMissionTotalsResponse{Days: days}, nil
}

func (q *PostgresQuery) days(ctx context.Context, since, until time.Time) ([]*missionsv1.DayTotals, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, byDay, since, until)
	if err != nil {
		return nil, fmt.Errorf("failed to read the days' missions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var days []*missionsv1.DayTotals
	for rows.Next() {
		var (
			day              = &missionsv1.DayTotals{Day: &missionsv1.Day{}}
			startsAt, endsAt time.Time
		)
		if err := rows.Scan(&day.Day.Id, &startsAt, &endsAt, &day.Briefs, &day.FinishedAny); err != nil {
			return nil, fmt.Errorf("failed to read a day's missions: %w", err)
		}
		day.Day.StartsAt, day.Day.EndsAt = timestamppb.New(startsAt), timestamppb.New(endsAt)
		days = append(days, day)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the days' missions: %w", err)
	}
	return days, nil
}

func (q *PostgresQuery) kinds(ctx context.Context, since, until time.Time, days []*missionsv1.DayTotals) error {
	rows, err := q.db.On(ctx).QueryContext(ctx, byKind, since, until)
	if err != nil {
		return fmt.Errorf("failed to read the days' missions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	byID := make(map[string]*missionsv1.DayTotals, len(days))
	for _, day := range days {
		byID[day.GetDay().GetId()] = day
	}
	for rows.Next() {
		var (
			dayID, name string
			totals      = &missionsv1.KindTotals{}
		)
		if err := rows.Scan(&dayID, &name, &totals.Drawn, &totals.Started, &totals.Done, &totals.Paid, &totals.Goals,
			&totals.Progress); err != nil {
			return fmt.Errorf("failed to read a day's missions: %w", err)
		}
		kind, ok := kinds[name]
		if !ok {
			return fmt.Errorf("%w: %q", ErrUnknownKind, name)
		}
		totals.Kind = kind
		if day, ok := byID[dayID]; ok {
			day.Kinds = append(day.Kinds, totals)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the days' missions: %w", err)
	}
	return nil
}
