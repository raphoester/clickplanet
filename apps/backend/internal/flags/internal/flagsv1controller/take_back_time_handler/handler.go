package take_back_time_handler

import (
	"context"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type UseCase interface {
	Execute(ctx context.Context, id grants.GrantID) error
}

func New(useCase UseCase) TakeBackTimeHandler {
	return TakeBackTimeHandler{useCase: useCase}
}

type TakeBackTimeHandler struct {
	useCase UseCase
}

func (h TakeBackTimeHandler) TakeBackTime(
	ctx context.Context,
	req *connect.Request[flagsv1.TakeBackTimeRequest],
) (*connect.Response[flagsv1.TakeBackTimeResponse], error) {
	id, err := grants.ParseGrantID(req.Msg.GetGrantId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, id); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), nil
}
