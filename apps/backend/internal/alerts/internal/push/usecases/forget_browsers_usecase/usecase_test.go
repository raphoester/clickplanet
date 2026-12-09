package forget_browsers_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/forget_browsers_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

var now = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

func TestADeletedAccountLosesItsBrowsersAndKeepsItsSendsWithNoName(t *testing.T) {
	store := push.NewInMemoryStore()
	ada := push.AccountID{15: 1}
	subscription, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, push.Browser{
		Endpoint: "https://web.push.apple.com/a", Keys: push.TestKeys, Device: push.DeviceIPhone, Language: "en",
	}, "ie", now)
	require.NoError(t, err)
	require.NoError(t, store.SaveSubscriptions(t.Context(), subscription))
	sent, err := subscription.Sent(push.SendID{15: 1}, pings.PingID{15: 1}, now)
	require.NoError(t, err)
	require.NoError(t, store.SaveSends(t.Context(), sent))

	useCase := forget_browsers_usecase.New(store, cpatomic.FakeTransactioner{})
	require.NoError(t, useCase.Execute(t.Context(), ada))
	require.NoError(t, useCase.Execute(t.Context(), ada), "told twice")

	assert.Empty(t, store.Subscriptions())
	require.Len(t, store.Sends(), 1, "a count never shrinks")
	assert.Equal(t, push.AccountID{}, store.Sends()[0].Account)
}
