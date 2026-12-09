package unsubscribe_push_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

type UseCase interface {
	Execute(ctx context.Context, endpoint push.Endpoint) error
}

func New(useCase UseCase) UnsubscribePushHandler {
	return UnsubscribePushHandler{useCase: useCase}
}

type UnsubscribePushHandler struct {
	useCase UseCase
}

func (h UnsubscribePushHandler) UnsubscribePush(
	ctx context.Context,
	req *connect.Request[alertsv1.UnsubscribePushRequest],
) (*connect.Response[alertsv1.UnsubscribePushResponse], error) {
	if _, err := caller.AccountOf(ctx); err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	if err := h.useCase.Execute(ctx, push.Endpoint(req.Msg.GetEndpoint())); err != nil {
		return nil, fmt.Errorf("failed to forget the browser: %w", err)
	}
	return connect.NewResponse(&alertsv1.UnsubscribePushResponse{}), nil
}
