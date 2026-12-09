package follow_pledge_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/follow_pledge_usecase"
)

var now = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

func TestEveryBrowserOfTheAccountFollowsItsPledge(t *testing.T) {
	store := push.NewInMemoryStore()
	for i, endpoint := range []push.Endpoint{"https://web.push.apple.com/a", "https://web.push.apple.com/b"} {
		account := push.AccountID{15: 1}
		if i == 1 {
			account = push.AccountID{15: 2}
		}
		subscription, err := push.Subscribe(push.SubscriptionID{15: byte(i + 1)}, account, push.Browser{
			Endpoint: endpoint, Keys: push.TestKeys, Device: push.DeviceIPhone, Language: "en",
		}, "ie", now.Add(time.Duration(i)*time.Second))
		require.NoError(t, err)
		require.NoError(t, store.SaveSubscriptions(t.Context(), subscription))
	}
	useCase := follow_pledge_usecase.New(store)

	require.NoError(t, useCase.Execute(t.Context(), push.AccountID{15: 1}, "gb"))
	require.NoError(t, useCase.Execute(t.Context(), push.AccountID{15: 1}, "gb"), "a pledge heard twice")

	kept := store.Subscriptions()
	assert.Equal(t, []nations.Flag{"gb", "ie"}, []nations.Flag{kept[0].Flag, kept[1].Flag}, "the other account stays")
}
