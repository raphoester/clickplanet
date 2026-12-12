package moves_handler

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipscope"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const windowLifetime = 5 * time.Second

var errNoAccount = errors.New("a move requires an account")

func Sessions(verifier cpconnect.SessionVerifier, clock cptime.Clock) connect.Interceptor {
	return cpconnect.NewSessionInterceptor(verifier, clock, errNoAccount, nil,
		cpconnect.Identified(gamemasterv1connect.GamemasterServiceGetMoveOfferProcedure),
		cpconnect.Identified(gamemasterv1connect.GamemasterServiceMoveTilesProcedure))
}

type (
	Planner interface {
		Plan(ctx context.Context) (moments.Plan, error)
	}
	Planet interface {
		GetMoveOffer(context.Context, *connect.Request[planetv1.GetMoveOfferRequest]) (*connect.Response[planetv1.GetMoveOfferResponse], error)
		MoveTiles(context.Context, *connect.Request[planetv1.MoveTilesRequest]) (*connect.Response[planetv1.MoveTilesResponse], error)
	}
)

type MovesHandler struct {
	planner Planner
	planet  Planet
	clock   cptime.Clock
	edits   *sync.RWMutex
}

func New(planner Planner, planet Planet, clock cptime.Clock, edits *sync.RWMutex) MovesHandler {
	return MovesHandler{planner: planner, planet: planet, clock: clock, edits: edits}
}

func (h MovesHandler) window(ctx context.Context) (*planetv1.MoveWindow, error) {
	if cpctx.GetAccount(ctx) == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, errNoAccount)
	}
	// Bound even the time spent reading a schedule. Every request obtains a fresh plan.
	expires := h.clock.Now().Add(windowLifetime)
	plan, err := h.planner.Plan(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not plan the round: %w", err)
	}
	w := plan.ScoringAt(h.clock.Now())
	if w.Book == "" {
		return &planetv1.MoveWindow{}, nil
	}
	out := &planetv1.MoveWindow{ResetId: w.ResetID, ExpiresAt: timestamppb.New(expires), SeasonId: string(w.Book), SeasonStartedAt: timestamppb.New(w.StartedAt)}
	if !w.DayEndsAt.IsZero() {
		out.DayEndsAt = timestamppb.New(w.DayEndsAt)
	}
	if !w.RoundEndsAt.IsZero() {
		out.RoundEndsAt = timestamppb.New(w.RoundEndsAt)
	}
	return out, nil
}

func (h MovesHandler) GetMoveOffer(ctx context.Context, _ *connect.Request[gamemasterv1.GetMoveOfferRequest]) (*connect.Response[gamemasterv1.GetMoveOfferResponse], error) {
	window, err := h.window(ctx)
	if err != nil {
		return nil, err
	}
	answer, err := h.planet.GetMoveOffer(ctx, connect.NewRequest(&planetv1.GetMoveOfferRequest{AccountId: cpctx.GetAccount(ctx), Window: window}))
	if err != nil {
		return nil, fmt.Errorf("failed to read the move: %w", err)
	}
	return connect.NewResponse(&gamemasterv1.GetMoveOfferResponse{Status: answer.Msg.GetStatus()}), nil
}

func (h MovesHandler) MoveTiles(ctx context.Context, req *connect.Request[gamemasterv1.MoveTilesRequest]) (*connect.Response[gamemasterv1.MoveTilesResponse], error) {
	// The estimate may go stale. A command holds its schedule from before the
	// first read until Planet answers or the permission expires, even if the
	// caller disconnects and the loopback RPC loses its reply.
	if !h.edits.TryRLock() {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("schedule changing"))
	}
	ctx, cancel := context.WithTimeout(ctx, windowLifetime)
	defer cancel()
	window, err := h.window(ctx)
	if err != nil {
		h.edits.RUnlock()
		return nil, err
	}
	release := time.AfterFunc(window.GetExpiresAt().AsTime().Sub(h.clock.Now()), h.edits.RUnlock)
	answer, err := h.planet.MoveTiles(ctx, connect.NewRequest(&planetv1.MoveTilesRequest{
		AccountId: cpctx.GetAccount(ctx), Scope: cpipscope.Of(cpctx.GetSourceIP(ctx)), Window: window,
		ExpectedSeasonId: req.Msg.GetSeasonId(), CountryId: req.Msg.GetCountryId(),
	}))
	if (err == nil || connect.CodeOf(err) == connect.CodeFailedPrecondition) && release.Stop() {
		h.edits.RUnlock()
	}
	if err != nil {
		if connect.CodeOf(err) == connect.CodeFailedPrecondition {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("move unavailable"))
		}
		return nil, fmt.Errorf("failed to move tiles: %w", err)
	}
	return connect.NewResponse(&gamemasterv1.MoveTilesResponse{Tiles: answer.Msg.GetTiles()}), nil
}
