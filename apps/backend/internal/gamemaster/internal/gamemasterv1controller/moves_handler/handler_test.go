package moves_handler_test

import (
	"context"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/moves_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type guest struct{ account cpsession.AccountID }

func (g guest) Verify(context.Context, string, string, time.Time) (*cpsession.Claims, error) {
	return &cpsession.Claims{Account: g.account}, nil
}

type planner struct {
	now    time.Time
	edited atomic.Bool
}

func (p *planner) Plan(context.Context) (moments.Plan, error) {
	calendar := season.NewCalendar(season.Snapshot{Number: 0, Length: p.now.Sub(season.Origin) + 48*time.Hour}.Restore())
	var entries []schedule.Entry
	if p.edited.Load() {
		entries = append(entries, schedule.EntrySnapshot{
			ID: schedule.EntryID{15: 1}, Kind: schedule.Battle, Set: "rush", Times: 2,
			StartsAt: p.now.Add(2 * time.Hour), EndsAt: p.now.Add(5 * time.Hour),
		}.Restore())
	}
	return moments.NewPlan(calendar, season.Cutoff(17*time.Hour), p.now, nil, entries...), nil
}

type planet struct {
	read chan *planetv1.GetMoveOfferRequest
	move chan *planetv1.MoveTilesRequest
}

func (p planet) GetMoveOffer(_ context.Context, req *connect.Request[planetv1.GetMoveOfferRequest]) (*connect.Response[planetv1.GetMoveOfferResponse], error) {
	p.read <- req.Msg
	return connect.NewResponse(&planetv1.GetMoveOfferResponse{Status: &planetv1.MoveStatus{State: planetv1.MoveState_MOVE_STATE_AVAILABLE}}), nil
}

func (p planet) MoveTiles(_ context.Context, req *connect.Request[planetv1.MoveTilesRequest]) (*connect.Response[planetv1.MoveTilesResponse], error) {
	p.move <- req.Msg
	return connect.NewResponse(&planetv1.MoveTilesResponse{Tiles: 3}), nil
}

func TestOnlyAnIdentifiedAccountReadsAndMovesWithAFreshPlan(t *testing.T) {
	ctx := t.Context()
	now := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(now)
	plan := &planner{now: now}
	world := planet{read: make(chan *planetv1.GetMoveOfferRequest, 1), move: make(chan *planetv1.MoveTilesRequest, 1)}
	viewer := guest{account: cpsession.AccountID{15: 1}}
	service := gamemasterv1controller.GamemasterService{MovesHandler: moves_handler.New(plan, world, clock)}
	_, handler := gamemasterv1connect.NewGamemasterServiceHandler(service, connect.WithInterceptors(gamemasterv1controller.NewCacheInterceptor(), moves_handler.Sessions(viewer, clock)))
	server := httptest.NewServer(handler)
	defer server.Close()
	client := gamemasterv1connect.NewGamemasterServiceClient(server.Client(), server.URL)
	query := connect.NewRequest(&gamemasterv1.GetMoveOfferRequest{})
	command := connect.NewRequest(&gamemasterv1.MoveTilesRequest{CountryId: "fr", SeasonId: "season-0"})
	_, err := client.GetMoveOffer(ctx, query)
	require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = client.MoveTiles(ctx, command)
	require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))

	query.Header().Set(cpconnect.SessionHeader, "guest")
	status, err := client.GetMoveOffer(ctx, query)
	require.NoError(t, err)
	require.Empty(t, status.Header().Get("Cache-Control"))
	require.Equal(t, planetv1.MoveState_MOVE_STATE_AVAILABLE, status.Msg.GetStatus().GetState())
	read := <-world.read
	require.Equal(t, viewer.account.String(), read.GetAccountId())
	require.Equal(t, now.Add(5*time.Hour), read.GetWindow().GetDayEndsAt().AsTime())
	require.Equal(t, now.Add(5*time.Second), read.GetWindow().GetExpiresAt().AsTime())

	plan.edited.Store(true)
	command.Header().Set(cpconnect.SessionHeader, "guest")
	moved, err := client.MoveTiles(ctx, command)
	require.NoError(t, err)
	require.Equal(t, uint32(3), moved.Msg.GetTiles())
	write := <-world.move
	require.Equal(t, viewer.account.String(), write.GetAccountId())
	require.Equal(t, "fr", write.GetCountryId())
	require.Equal(t, "season-0", write.GetExpectedSeasonId())
	require.Equal(t, now.Add(2*time.Hour), write.GetWindow().GetDayEndsAt().AsTime())
}
