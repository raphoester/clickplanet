package take_back_time_handler

import (
	"context"
	"log/slog"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type UseCase interface {
	Execute(ctx context.Context, id grants.GrantID) error
}

func New(useCase UseCase, logger *slog.Logger) TakeBackTimeHandler {
	return TakeBackTimeHandler{useCase: useCase, logger: logger}
}

// TakeBackTimeHandler is the call's edge: a payment's time, taken back once, before its grant or after.
type TakeBackTimeHandler struct {
	useCase UseCase
	logger  *slog.Logger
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
	h.logger.InfoContext(ctx, "time paid for taken back", slog.String("grant", id.String()))
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), nil
}
