package open_push_alert_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

type UseCase interface {
	Execute(ctx context.Context, id push.SendID) error
}

func New(useCase UseCase) OpenPushAlertHandler {
	return OpenPushAlertHandler{useCase: useCase}
}

type OpenPushAlertHandler struct {
	useCase UseCase
}

func (h OpenPushAlertHandler) OpenPushAlert(
	ctx context.Context,
	req *connect.Request[alertsv1.OpenPushAlertRequest],
) (*connect.Response[alertsv1.OpenPushAlertResponse], error) {
	if _, err := caller.AccountOf(ctx); err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	id, err := push.SendIDOf(req.Msg.GetSendId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.useCase.Execute(ctx, id)
	if errors.Is(err, push.ErrNoSend) {
		return nil, connect.NewError(connect.CodeNotFound, push.ErrNoSend)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to keep the tap: %w", err)
	}
	return connect.NewResponse(&alertsv1.OpenPushAlertResponse{}), nil
}
