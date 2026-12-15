package round_query

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/scoringv1controller/scoringread"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Territory interface {
	Snapshot(ctx context.Context, transfersSince time.Time) (books.Snapshot, error)
}

type Scores interface {
	Around(ctx context.Context, book books.BookID, endedAt time.Time) ([]*scoringv1.Score, []*scoringv1.Score, error)
}

var ErrNoRound = errors.New("no round has this id")

// Shown is how many players a round names.
const Shown = 10

func NewPostgresQuery(db cppg.Conn, territory Territory, scores Scores) *PostgresQuery {
	return &PostgresQuery{db: db, territory: territory, scores: scores}
}

type PostgresQuery struct {
	db        cppg.Conn
	territory Territory
	scores    Scores
}

func (q *PostgresQuery) Round(ctx context.Context, id books.RoundID) (*scoringv1.Round, error) {
	round, found, err := q.Live(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: %q", ErrNoRound, id)
	}
	return round, nil
}

// Live is the round a stream shows: none until it is opened.
func (q *PostgresQuery) Live(ctx context.Context, id books.RoundID) (*scoringv1.Round, bool, error) {
	var (
		book, named string
		times       int64
		startsAt    time.Time
		endedAt     sql.NullTime
	)
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT round.book_id, round.times, round.ranking, round.starts_at, scored.ended_at
		FROM rounds AS round LEFT JOIN scored_rounds AS scored USING (round_id)
		WHERE round.round_id = $1
	`, string(id)).Scan(&book, &times, &named, &startsAt, &endedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to read the round: %w", err)
	}
	ranking, err := books.RankingNamed(named)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read the round: %w", err)
	}

	shown := &scoringv1.Round{
		RoundId:         string(id),
		BookId:          book,
		Times:           uint32(times), //nolint:gosec // CHECK (times BETWEEN 1 AND 10).
		StartedAtUnixMs: startsAt.UnixMilli(),
	}
	start, err := q.start(ctx, id)
	if err != nil {
		return nil, false, err
	}
	shown.Start = startOf(start)
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() (err error) {
		shown.Takes, err = q.takes(ctx, id)
		return err
	})
	group.Go(func() (err error) {
		shown.Players, err = q.bestPlayers(ctx, id)
		return err
	})
	if endedAt.Valid {
		shown.EndedAtUnixMs = endedAt.Time.UnixMilli()
		group.Go(func() (err error) {
			shown.Standings, err = q.results(ctx, id)
			return err
		})
		group.Go(func() (err error) {
			shown.Before, shown.After, err = q.scores.Around(ctx, books.BookID(book), endedAt.Time)
			return err //nolint:wrapcheck // the scores query named it.
		})
	} else {
		group.Go(func() error {
			round := books.Round{ID: id, Times: shown.GetTimes(), Ranking: ranking, StartsAt: startsAt}
			return q.live(ctx, round, start, shown)
		})
	}
	if err := group.Wait(); err != nil {
		return nil, false, err //nolint:wrapcheck // each part named what failed.
	}
	return shown, true, nil
}

func (q *PostgresQuery) live(ctx context.Context, round books.Round, start books.Start, shown *scoringv1.Round) error {
	now, err := q.territory.Snapshot(ctx, round.TransfersSince())
	if err != nil {
		return fmt.Errorf("failed to read what each country holds now: %w", err)
	}
	if now.Fights, err = q.fights(ctx, round.ID); err != nil {
		return err
	}
	if len(now.NetTransfers) > 0 {
		shown.NetTransfers = make(map[string]int64, len(now.NetTransfers))
		for country, net := range now.NetTransfers {
			shown.NetTransfers[string(country)] = net
		}
	}
	for _, result := range round.Results(start, now) {
		shown.Standings = append(shown.Standings, &scoringv1.RoundStanding{
			Rank:      result.Rank,
			CountryId: string(result.Country),
			Share:     result.Share,
			Points:    result.Points,
		})
	}
	return nil
}

func (q *PostgresQuery) start(ctx context.Context, id books.RoundID) (books.Start, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `SELECT country, tiles FROM round_starts WHERE round_id = $1`, string(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read what each country held when the round opened: %w", err)
	}
	defer func() { _ = rows.Close() }()

	start := books.Start{}
	for rows.Next() {
		var (
			country string
			tiles   int64
		)
		if err := rows.Scan(&country, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read what a country held when the round opened: %w", err)
		}
		start[books.Country(country)] = uint32(tiles) //nolint:gosec // a country holds a map's tiles at most.
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read what each country held when the round opened: %w", err)
	}
	return start, nil
}

func startOf(start books.Start) []*scoringv1.RoundStart {
	listed := make([]*scoringv1.RoundStart, 0, len(start))
	for country, tiles := range start {
		listed = append(listed, &scoringv1.RoundStart{CountryId: string(country), Tiles: uint64(tiles)})
	}
	slices.SortFunc(listed, func(a, b *scoringv1.RoundStart) int {
		return cmp.Or(cmp.Compare(b.GetTiles(), a.GetTiles()), cmp.Compare(a.GetCountryId(), b.GetCountryId()))
	})
	return listed
}

func (q *PostgresQuery) results(ctx context.Context, id books.RoundID) ([]*scoringv1.RoundStanding, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT rank, country, points, share FROM round_results WHERE round_id = $1 AND points > 0 ORDER BY rank, country
	`, string(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read the round's results: %w", err)
	}
	defer func() { _ = rows.Close() }()

	standings := []*scoringv1.RoundStanding{}
	for rows.Next() {
		var (
			rank, points int64
			standing     = &scoringv1.RoundStanding{}
		)
		if err := rows.Scan(&rank, &standing.CountryId, &points, &standing.Share); err != nil {
			return nil, fmt.Errorf("failed to read a result of the round: %w", err)
		}
		standing.Rank = uint32(rank)     //nolint:gosec // a few hundred countries at most.
		standing.Points = uint32(points) //nolint:gosec // 250 a round at most.
		standings = append(standings, standing)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the round's results: %w", err)
	}
	return standings, nil
}

// fights is the tiles each country's players took in the round, for a fighting ranking's standings.
func (q *PostgresQuery) fights(ctx context.Context, id books.RoundID) (map[books.Country]uint32, error) {
	takes, err := q.takes(ctx, id)
	if err != nil {
		return nil, err
	}
	fights := make(map[books.Country]uint32, len(takes))
	for _, taken := range takes {
		fights[books.Country(taken.GetCountryId())] = uint32(taken.GetTiles()) //nolint:gosec // a country takes a map's tiles at most.
	}
	return fights, nil
}

func (q *PostgresQuery) takes(ctx context.Context, id books.RoundID) ([]*scoringv1.RoundTakes, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT country, tiles FROM round_takes WHERE round_id = $1 ORDER BY tiles DESC, country
	`, string(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read the tiles taken in the round: %w", err)
	}
	defer func() { _ = rows.Close() }()

	takes := []*scoringv1.RoundTakes{}
	for rows.Next() {
		var (
			tiles int64
			taken = &scoringv1.RoundTakes{}
		)
		if err := rows.Scan(&taken.CountryId, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read the tiles a flag took in the round: %w", err)
		}
		taken.Tiles = uint64(tiles) //nolint:gosec // CHECK (tiles > 0).
		takes = append(takes, taken)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the tiles taken in the round: %w", err)
	}
	return takes, nil
}

type line struct {
	account books.AccountID
	country string
	tiles   uint64
}

var bestOfTheRound = `
	SELECT account_id, country, tiles FROM (
		SELECT DISTINCT ON (account_id) account_id, country, tiles FROM round_players
		WHERE round_id = $1
		ORDER BY account_id, tiles DESC, country
	) AS main
	WHERE ` + scoringread.Ranked("main.account_id") + `
	ORDER BY tiles DESC, account_id LIMIT $2
`

// bestPlayers ranks each account by the tiles it took for the flag it took the most for, so it cannot add up several, and
// shows the first Shown the boards would rank.
func (q *PostgresQuery) bestPlayers(ctx context.Context, id books.RoundID) ([]*scoringv1.Standing, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, bestOfTheRound, string(id), Shown)
	if err != nil {
		return nil, fmt.Errorf("failed to read the players of the round: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var lines []line
	for rows.Next() {
		var (
			account uuid.UUID
			each    line
			tiles   int64
		)
		if err := rows.Scan(&account, &each.country, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read a player of the round: %w", err)
		}
		each.account, each.tiles = books.AccountID(account), uint64(tiles) //nolint:gosec // CHECK (tiles > 0).
		lines = append(lines, each)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the players of the round: %w", err)
	}
	return standingsOf(lines), nil
}

func standingsOf(lines []line) []*scoringv1.Standing {
	top := make([]*scoringv1.Standing, 0, len(lines))
	for _, line := range lines {
		rank := uint32(len(top) + 1) //nolint:gosec // at most Shown.
		if len(top) > 0 && top[len(top)-1].GetTiles() == line.tiles {
			rank = top[len(top)-1].GetRank()
		}
		top = append(top, &scoringv1.Standing{
			Rank:      rank,
			AccountId: line.account.String(),
			CountryId: line.country,
			Tiles:     line.tiles,
		})
	}
	return top
}
