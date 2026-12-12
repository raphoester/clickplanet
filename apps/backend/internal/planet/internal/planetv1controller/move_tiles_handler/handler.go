package move_tiles_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/move_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/movemessage"
)

type UseCase interface {
	Execute(ctx context.Context, in move_tiles_usecase.In) (int, error)
}

func New(useCase UseCase) MoveTilesHandler {
	return MoveTilesHandler{useCase: useCase}
}

type MoveTilesHandler struct {
	useCase UseCase
}

func (h MoveTilesHandler) MoveTiles(
	ctx context.Context,
	req *connect.Request[planetv1.MoveTilesRequest],
) (*connect.Response[planetv1.MoveTilesResponse], error) {
	account, err := moves.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, moves.ErrNoAccount)
	}
	moved, err := h.useCase.Execute(ctx, move_tiles_usecase.In{Account: account, Flag: req.Msg.GetCountryId(), Scope: req.Msg.GetScope(), Window: movemessage.Window(req.Msg.GetWindow()), ExpectedSeason: req.Msg.GetExpectedSeasonId()})
	switch {
	case err == nil:
		return connect.NewResponse(&planetv1.MoveTilesResponse{Tiles: uint32(moved)}), nil //nolint:gosec // bounded by the map.
	case errors.Is(err, moves.ErrUnavailable), errors.Is(err, clicks.ErrUnknownCountry):
		return nil, connect.NewError(connect.CodeFailedPrecondition, moves.ErrUnavailable)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
