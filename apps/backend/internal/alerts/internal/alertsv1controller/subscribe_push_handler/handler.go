package subscribe_push_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

var (
	ErrNotOffered    = errors.New("this server sends no push alert")
	ErrUnknownDevice = errors.New("a device this build does not know")
)

type UseCase interface {
	Execute(ctx context.Context, account push.AccountID, browser push.Browser) error
}

// No use case: push is off, and every subscription is refused.
func New(useCase UseCase) SubscribePushHandler {
	return SubscribePushHandler{useCase: useCase}
}

func Off() SubscribePushHandler {
	return SubscribePushHandler{}
}

type SubscribePushHandler struct {
	useCase UseCase
}

var devices = map[alertsv1.PushDevice]push.Device{
	alertsv1.PushDevice_PUSH_DEVICE_ANDROID: push.DeviceAndroid,
	alertsv1.PushDevice_PUSH_DEVICE_IPHONE:  push.DeviceIPhone,
	alertsv1.PushDevice_PUSH_DEVICE_DESKTOP: push.DeviceDesktop,
	alertsv1.PushDevice_PUSH_DEVICE_OTHER:   push.DeviceOther,
}

func (h SubscribePushHandler) SubscribePush(
	ctx context.Context,
	req *connect.Request[alertsv1.SubscribePushRequest],
) (*connect.Response[alertsv1.SubscribePushResponse], error) {
	if h.useCase == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, ErrNotOffered)
	}
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	device, ok := devices[req.Msg.GetDevice()]
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %s", ErrUnknownDevice, req.Msg.GetDevice()))
	}
	language, err := push.LanguageOf(req.Msg.GetLanguage())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	err = h.useCase.Execute(ctx, account, push.Browser{
		Endpoint: push.Endpoint(req.Msg.GetEndpoint()),
		Keys:     push.Keys{P256dh: req.Msg.GetP256Dh(), Auth: req.Msg.GetAuth()},
		Device:   device,
		Language: language,
	})
	if errors.Is(err, push.ErrInvalidSubscription) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to keep the browser: %w", err)
	}
	return connect.NewResponse(&alertsv1.SubscribePushResponse{}), nil
}
