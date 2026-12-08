package season_totals_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"connectrpc.com/connect"
	"golang.org/x/sync/singleflight"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Seasons interface {
	Calendar(ctx context.Context) (season.Calendar, error)
}

type Planet interface {
	GetLedgerTotals(
		ctx context.Context,
		req *connect.Request[planetv1.GetLedgerTotalsRequest],
	) (*connect.Response[planetv1.GetLedgerTotalsResponse], error)
}

const askTimeout = 2 * time.Minute

func NewPostgresQuery(db cppg.Conn, seasons Seasons, planet Planet, clock cptime.Clock) *PostgresQuery {
	return &PostgresQuery{
		db: db, seasons: seasons, planet: planet, clock: clock, asked: map[season.Number]*planetv1.LedgerTotals{},
	}
}

// PostgresQuery answers a sealed season's totals as kept beside the seasons. An ended season not kept yet, the break
// before the next reset among them, is asked of planet's ledger once per process.
type PostgresQuery struct {
	db      cppg.Conn
	seasons Seasons
	planet  Planet
	clock   cptime.Clock

	asking singleflight.Group
	mu     sync.Mutex
	asked  map[season.Number]*planetv1.LedgerTotals
}

func (q *PostgresQuery) Totals(ctx context.Context, number season.Number) (*planetv1.LedgerTotals, error) {
	kept, err := q.kept(ctx, number)
	if err == nil {
		return kept, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if totals, ok := q.askedTotals(number); ok {
		return totals, nil
	}
	calendar, err := q.seasons.Calendar(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the seasons: %w", err)
	}
	window, err := calendar.Ended(number, q.clock.Now())
	if err != nil {
		return nil, err //nolint:wrapcheck // the calendar names the season.
	}

	answer := q.asking.DoChan(strconv.FormatUint(uint64(number), 10), func() (any, error) {
		return q.ask(context.WithoutCancel(ctx), window)
	})
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("stopped waiting for season %d's totals: %w", number, ctx.Err())
	case answered := <-answer:
		if answered.Err != nil {
			return nil, answered.Err
		}
		return answered.Val.(*planetv1.LedgerTotals), nil //nolint:forcetypeassert // ask returns no other type.
	}
}

func (q *PostgresQuery) kept(ctx context.Context, number season.Number) (*planetv1.LedgerTotals, error) {
	var encoded []byte
	err := q.db.On(ctx).QueryRowContext(ctx, `SELECT totals FROM season_totals WHERE season = $1`, int64(number)).
		Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err //nolint:wrapcheck // Totals reads this sentinel.
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the totals kept of season %d: %w", number, err)
	}
	totals := &planetv1.LedgerTotals{}
	if err := protojson.Unmarshal(encoded, totals); err != nil {
		return nil, fmt.Errorf("failed to decode the totals kept of season %d: %w", number, err)
	}
	return totals, nil
}

func (q *PostgresQuery) ask(ctx context.Context, window season.Window) (*planetv1.LedgerTotals, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	res, err := q.planet.GetLedgerTotals(ctx, connect.NewRequest(&planetv1.GetLedgerTotalsRequest{
		Since: timestamppb.New(window.StartsAt), Until: timestamppb.New(window.EndsAt),
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask planet for season %d's totals: %w", window.Number, err)
	}
	q.keepAsked(window.Number, res.Msg.GetTotals())
	return res.Msg.GetTotals(), nil
}

func (q *PostgresQuery) askedTotals(number season.Number) (*planetv1.LedgerTotals, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	totals, ok := q.asked[number]
	return totals, ok
}

func (q *PostgresQuery) keepAsked(number season.Number, totals *planetv1.LedgerTotals) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.asked[number] = totals
}
