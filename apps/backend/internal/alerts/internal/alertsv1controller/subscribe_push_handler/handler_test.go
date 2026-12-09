package subscribe_push_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_push_offer_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/subscribe_push_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type recorded struct {
	browsers []push.Browser
}

func (r *recorded) Execute(_ context.Context, _ push.AccountID, browser push.Browser) error {
	r.browsers = append(r.browsers, browser)
	return nil
}

func request() *connect.Request[alertsv1.SubscribePushRequest] {
	return connect.NewRequest(&alertsv1.SubscribePushRequest{
		Endpoint: "https://fcm.googleapis.com/fcm/send/a", P256Dh: push.TestKeys.P256dh, Auth: push.TestKeys.Auth,
		Device: alertsv1.PushDevice_PUSH_DEVICE_IPHONE, Language: "pt-br",
	})
}

func TestOffEverySubscriptionIsRefusedAndNothingIsOffered(t *testing.T) {
	_, err := subscribe_push_handler.Off().SubscribePush(t.Context(), request())
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))

	offer, err := get_push_offer_handler.New("").GetPushOffer(t.Context(), connect.NewRequest(&alertsv1.GetPushOfferRequest{}))
	require.NoError(t, err)
	assert.False(t, offer.Msg.GetOffered())
	assert.Empty(t, offer.Msg.GetVapidPublicKey())
}

func TestOnTheBrowserIsHandedOnInTheRulesWords(t *testing.T) {
	useCase := &recorded{}
	ctx := cpctx.AddAccountToContext(t.Context(), "01a19416-ad77-72b3-8c34-8bbbaec97d8b")

	_, err := subscribe_push_handler.New(useCase).SubscribePush(ctx, request())

	require.NoError(t, err)
	assert.Equal(t, []push.Browser{{
		Endpoint: "https://fcm.googleapis.com/fcm/send/a", Keys: push.TestKeys, Device: push.DeviceIPhone, Language: "pt-BR",
	}}, useCase.browsers)

	offer, err := get_push_offer_handler.New("BKey").GetPushOffer(t.Context(), connect.NewRequest(&alertsv1.GetPushOfferRequest{}))
	require.NoError(t, err)
	assert.True(t, offer.Msg.GetOffered())
	assert.Equal(t, "BKey", offer.Msg.GetVapidPublicKey())
}

func TestAnUnknownDeviceOrNoAccountIsRefused(t *testing.T) {
	_, err := subscribe_push_handler.New(&recorded{}).SubscribePush(t.Context(), request())
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))

	ctx := cpctx.AddAccountToContext(t.Context(), "01a19416-ad77-72b3-8c34-8bbbaec97d8b")
	unknown := request()
	unknown.Msg.Device = alertsv1.PushDevice_PUSH_DEVICE_UNSPECIFIED
	_, err = subscribe_push_handler.New(&recorded{}).SubscribePush(ctx, unknown)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
