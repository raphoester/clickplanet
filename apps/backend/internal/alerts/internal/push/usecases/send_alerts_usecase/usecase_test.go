package send_alerts_usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/send_alerts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

func subscribed(t *testing.T, store *push.InMemoryStore, id byte, endpoint push.Endpoint) push.Subscription {
	t.Helper()
	subscription, err := push.Subscribe(push.SubscriptionID{15: id}, push.AccountID{15: id}, push.Browser{
		Endpoint: endpoint, Keys: push.TestKeys, Device: push.DeviceIPhone, Language: "en",
	}, "ie", now.Add(time.Duration(id)*time.Second))
	require.NoError(t, err)
	require.NoError(t, store.SaveSubscriptions(t.Context(), subscription))
	return subscription
}

func TestEveryBrowserIsSentTheAttackWithASendOfItsOwn(t *testing.T) {
	store, pusher := push.NewInMemoryStore(), &push.RecordedPusher{}
	to := push.Subscriptions{
		subscribed(t, store, 1, "https://web.push.apple.com/a"),
		subscribed(t, store, 2, "https://web.push.apple.com/b"),
	}

	err := send_alerts_usecase.New(cptime.NewFixedClock(now), store, pusher, &push.SequentialIDs{}).
		Execute(t.Context(), pings.PingID{15: 9}, pings.Attack{Victim: "ie", Attacker: "gb", Ground: "ie", Tiles: 200}, to)

	require.NoError(t, err)
	assert.Len(t, pusher.Sent(), 2)
	assert.Equal(t, []push.SendSnapshot{
		{ID: push.SendID{0: 0xd, 15: 1}, Account: push.AccountID{15: 1}, Device: push.DeviceIPhone, Ping: pings.PingID{15: 9}, SentAt: now},
		{ID: push.SendID{0: 0xd, 15: 2}, Account: push.AccountID{15: 2}, Device: push.DeviceIPhone, Ping: pings.PingID{15: 9}, SentAt: now},
	}, store.Sends())
}

func TestABrowserThePushServiceForgotIsForgotten(t *testing.T) {
	store := push.NewInMemoryStore()
	pusher := &push.RecordedPusher{
		Gone:    map[push.Endpoint]bool{"https://web.push.apple.com/gone": true},
		Failing: map[push.Endpoint]error{"https://web.push.apple.com/busy": errors.New("503")},
	}
	to := push.Subscriptions{
		subscribed(t, store, 1, "https://web.push.apple.com/gone"),
		subscribed(t, store, 2, "https://web.push.apple.com/busy"),
		subscribed(t, store, 3, "https://web.push.apple.com/fine"),
	}

	err := send_alerts_usecase.New(cptime.NewFixedClock(now), store, pusher, &push.SequentialIDs{}).
		Execute(t.Context(), pings.PingID{15: 9}, pings.Attack{Victim: "ie", Attacker: "gb", Ground: "ie", Tiles: 200}, to)

	require.NoError(t, err, "a failure is logged by the pusher, and not tried again")
	subscriptions := store.Subscriptions()
	left := make([]push.Endpoint, 0, len(subscriptions))
	for _, kept := range subscriptions {
		left = append(left, kept.Endpoint)
	}
	assert.Equal(t, []push.Endpoint{"https://web.push.apple.com/busy", "https://web.push.apple.com/fine"}, left)
	require.Len(t, store.Sends(), 1, "only what the push service took is a send")
	assert.Equal(t, push.AccountID{15: 3}, store.Sends()[0].Account)
}
