package settle_stakes_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/stakemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/settle_stakes_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in settle_stakes_usecase.In) (int, error)
}

func New(useCase UseCase) SettleStakesHandler {
	return SettleStakesHandler{useCase: useCase}
}

type SettleStakesHandler struct {
	useCase UseCase
}

func (h SettleStakesHandler) SettleStakes(
	ctx context.Context,
	req *connect.Request[planetv1.SettleStakesRequest],
) (*connect.Response[planetv1.SettleStakesResponse], error) {
	id, err := stakes.IDOf(req.Msg.GetStakeId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	receivers := make([]stakes.Receiver, len(req.Msg.GetReceivers()))
	for i, receiver := range req.Msg.GetReceivers() {
		account, err := stakes.AccountIDOf(receiver.GetAccountId())
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		receivers[i] = stakes.Receiver{Account: account, Share: receiver.GetShare(), Epicentre: receiver.GetEpicentreTileId()}
	}
	moved, err := h.useCase.Execute(ctx, settle_stakes_usecase.In{
		Stake: id, Winner: req.Msg.GetWinnerCountryId(), Receivers: receivers,
	})
	if err != nil {
		return nil, stakemessage.ToConnect(err, connect.CodeUnavailable) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.SettleStakesResponse{Moved: uint32(moved)}), nil //nolint:gosec // at most the staked tiles.
}
