package answer_permission_handler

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
	Execute(ctx context.Context, cookieHeader string, granted bool, device pushasks.Device) error
}

func New(useCase UseCase) AnswerPermissionHandler {
	return AnswerPermissionHandler{useCase: useCase}
}

type AnswerPermissionHandler struct {
	useCase UseCase
}

func (h AnswerPermissionHandler) AnswerPermission(
	ctx context.Context,
	req *connect.Request[authv1.AnswerPermissionRequest],
) (*connect.Response[authv1.AnswerPermissionResponse], error) {
	device, err := pushdevice.DeviceOf(req.Msg.GetDevice())
	if err != nil {
		return nil, err //nolint:wrapcheck // a Connect error already.
	}
	err = h.useCase.Execute(ctx, req.Header().Get("Cookie"), req.Msg.GetGranted(), device)
	switch {
	case errors.Is(err, accounts.ErrNoAccount):
		return nil, connect.NewError(connect.CodeUnauthenticated, accounts.ErrNoAccount)
	case errors.Is(err, pushasks.ErrNoYes):
		return nil, connect.NewError(connect.CodeFailedPrecondition, pushasks.ErrNoYes)
	case err != nil:
		return nil, fmt.Errorf("failed to keep the browser's answer: %w", err)
	}
	return connect.NewResponse(&authv1.AnswerPermissionResponse{}), nil
}
