package stake_tiles_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/stakemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/stake_tiles_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in stake_tiles_usecase.In) (stake_tiles_usecase.Out, error)
}

func New(useCase UseCase, grounds stakemessage.Grounds) StakeTilesHandler {
	return StakeTilesHandler{useCase: useCase, grounds: grounds}
}

type StakeTilesHandler struct {
	useCase UseCase
	grounds stakemessage.Grounds
}

func (h StakeTilesHandler) StakeTiles(
	ctx context.Context,
	req *connect.Request[planetv1.StakeTilesRequest],
) (*connect.Response[planetv1.StakeTilesResponse], error) {
	id, err := stakes.IDOf(req.Msg.GetStakeId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	account, err := stakes.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	out, err := h.useCase.Execute(ctx, stake_tiles_usecase.In{
		Stake: id, Account: account, Epicentre: req.Msg.GetEpicentreTileId(), Count: int(req.Msg.GetCount()),
	})
	if err != nil {
		return nil, stakemessage.ToConnect(err, connect.CodeFailedPrecondition) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	board, err := stakemessage.BoardName(h.grounds, out.Board)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.StakeTilesResponse{Board: board, TileIds: out.Tiles}), nil
}
