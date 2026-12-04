package answer_push_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/authv1controller/pushdevice"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

type UseCase interface {
	Execute(ctx context.Context, cookieHeader string, yes bool, device pushasks.Device) error
}

func New(useCase UseCase) AnswerPushHandler {
	return AnswerPushHandler{useCase: useCase}
}

type AnswerPushHandler struct {
	useCase UseCase
}

func (h AnswerPushHandler) AnswerPush(
	ctx context.Context,
	req *connect.Request[authv1.AnswerPushRequest],
) (*connect.Response[authv1.AnswerPushResponse], error) {
	device, err := pushdevice.DeviceOf(req.Msg.GetDevice())
	if err != nil {
		return nil, err //nolint:wrapcheck // a Connect error already.
	}
	err = h.useCase.Execute(ctx, req.Header().Get("Cookie"), req.Msg.GetYes(), device)
	switch {
	case errors.Is(err, accounts.ErrNoAccount):
		return nil, connect.NewError(connect.CodeUnauthenticated, accounts.ErrNoAccount)
	case errors.Is(err, pushasks.ErrNotAnswerable):
		return nil, connect.NewError(connect.CodeFailedPrecondition, pushasks.ErrNotAnswerable)
	case err != nil:
		return nil, fmt.Errorf("failed to keep the answer: %w", err)
	}
	return connect.NewResponse(&authv1.AnswerPushResponse{}), nil
}
