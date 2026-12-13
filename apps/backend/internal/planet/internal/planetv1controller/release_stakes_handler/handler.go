package release_stakes_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/stakemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

type UseCase interface {
	Execute(ctx context.Context, id stakes.ID) error
}

func New(useCase UseCase) ReleaseStakesHandler {
	return ReleaseStakesHandler{useCase: useCase}
}

type ReleaseStakesHandler struct {
	useCase UseCase
}

func (h ReleaseStakesHandler) ReleaseStakes(
	ctx context.Context,
	req *connect.Request[planetv1.ReleaseStakesRequest],
) (*connect.Response[planetv1.ReleaseStakesResponse], error) {
	id, err := stakes.IDOf(req.Msg.GetStakeId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, id); err != nil {
		return nil, stakemessage.ToConnect(err, connect.CodeUnavailable) //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.ReleaseStakesResponse{}), nil
}
