package ask_push_handler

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
	Execute(ctx context.Context, cookieHeader string, device pushasks.Device, prompts bool) (bool, error)
}

func New(useCase UseCase) AskPushHandler {
	return AskPushHandler{useCase: useCase}
}

type AskPushHandler struct {
	useCase UseCase
}

func (h AskPushHandler) AskPush(
	ctx context.Context,
	req *connect.Request[authv1.AskPushRequest],
) (*connect.Response[authv1.AskPushResponse], error) {
	device, err := pushdevice.DeviceOf(req.Msg.GetDevice())
	if err != nil {
		return nil, err //nolint:wrapcheck // a Connect error already.
	}
	asked, err := h.useCase.Execute(ctx, req.Header().Get("Cookie"), device, req.Msg.GetPrompts())
	if errors.Is(err, accounts.ErrNoAccount) {
		return nil, connect.NewError(connect.CodeUnauthenticated, accounts.ErrNoAccount)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to ask for push: %w", err)
	}
	return connect.NewResponse(&authv1.AskPushResponse{Asked: asked}), nil
}
