package push_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
)

var (
	now = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	ada = push.AccountID{15: 1}
	bob = push.AccountID{15: 2}
)

func browser(endpoint push.Endpoint) push.Browser {
	return push.Browser{Endpoint: endpoint, Keys: push.TestKeys, Device: push.DeviceAndroid, Language: "fr"}
}

func TestABrowserOfAKnownPushServiceSubscribes(t *testing.T) {
	for _, endpoint := range []push.Endpoint{
		"https://fcm.googleapis.com/fcm/send/abc:def",
		"https://updates.push.services.mozilla.com/wpush/v2/gAAA",
		"https://web.push.apple.com/QGuQ",
		"https://wns2-par02p.notify.windows.com/w/?token=BQYAAA",
	} {
		_, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, browser(endpoint), "ie", now)

		assert.NoError(t, err, endpoint)
	}
}

func TestAnEndpointIsAPushServicesHttpsAddress(t *testing.T) {
	for _, endpoint := range []push.Endpoint{
		"http://fcm.googleapis.com/fcm/send/abc",
		"https://fcm.googleapis.com:8443/fcm/send/abc",
		"https://user@fcm.googleapis.com/fcm/send/abc",
		"https://169.254.169.254/latest/meta-data",
		"https://notify.windows.com.evil.example/w",
		"https://localhost/push",
		"",
	} {
		_, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, browser(endpoint), "ie", now)

		require.ErrorIs(t, err, push.ErrInvalidSubscription, endpoint)
	}
}

func TestTheBrowsersKeysAndDeviceAreChecked(t *testing.T) {
	for name, change := range map[string]func(*push.Browser){
		"p256dh":  func(b *push.Browser) { b.Keys.P256dh = "short" },
		"auth":    func(b *push.Browser) { b.Keys.Auth = push.TestKeys.P256dh },
		"device":  func(b *push.Browser) { b.Device = "ipad" },
		"no lang": func(b *push.Browser) { b.Language = "" },
	} {
		subscribing := browser("https://fcm.googleapis.com/fcm/send/abc")
		change(&subscribing)

		_, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, subscribing, "ie", now)

		require.ErrorIs(t, err, push.ErrInvalidSubscription, name)
	}
}

func TestALanguageIsACanonicalTag(t *testing.T) {
	language, err := push.LanguageOf("pt-br")
	require.NoError(t, err)
	assert.Equal(t, push.Language("pt-BR"), language)

	_, err = push.LanguageOf("not a language at all")
	require.ErrorIs(t, err, push.ErrInvalidSubscription)
}

func TestABrowserSubscribedAgainMovesToTheAccount(t *testing.T) {
	kept, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, browser("https://fcm.googleapis.com/fcm/send/a"), "ie", now)
	require.NoError(t, err)

	renewed, err := kept.Renewed(bob, browser("https://fcm.googleapis.com/fcm/send/a"), "gb", now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, push.SubscriptionSnapshot{
		ID: push.SubscriptionID{15: 1}, Account: bob, Endpoint: "https://fcm.googleapis.com/fcm/send/a", Keys: push.TestKeys,
		Device: push.DeviceAndroid, Flag: "gb", Language: "fr", CreatedAt: now.Add(time.Hour),
	}, renewed.TakeSnapshot())

	_, err = kept.Renewed(bob, browser("https://fcm.googleapis.com/fcm/send/b"), "gb", now)
	require.ErrorIs(t, err, push.ErrInvalidSubscription)
}

func TestTheFlagFollowsThePledge(t *testing.T) {
	kept, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, browser("https://fcm.googleapis.com/fcm/send/a"), "ie", now)
	require.NoError(t, err)

	assert.False(t, kept.Follow("ie"))
	assert.True(t, kept.Follow("gb"))
	assert.Equal(t, "gb", string(kept.TakeSnapshot().Flag))
}

func TestASixthBrowserPushesTheOldestOut(t *testing.T) {
	kept := make(push.Subscriptions, 0, push.MostBrowsers)
	for i := range push.MostBrowsers {
		subscription, err := push.Subscribe(push.SubscriptionID{15: byte(i + 1)}, ada,
			browser(push.Endpoint("https://fcm.googleapis.com/fcm/send/"+string(rune('a'+i)))), "ie", now.Add(time.Duration(i)*time.Second))
		require.NoError(t, err)
		kept = append(kept, subscription)
	}

	crowded := kept.Crowded("https://fcm.googleapis.com/fcm/send/z")
	require.Len(t, crowded, 1)
	assert.Equal(t, push.SubscriptionID{15: 1}, crowded[0].TakeSnapshot().ID)
	assert.Empty(t, kept.Crowded("https://fcm.googleapis.com/fcm/send/c"), "a browser kept already crowds nobody")
	assert.Empty(t, kept[:4].Crowded("https://fcm.googleapis.com/fcm/send/z"))
}

func TestASendIsOpenedOnce(t *testing.T) {
	subscription, err := push.Subscribe(push.SubscriptionID{15: 1}, ada, browser("https://fcm.googleapis.com/fcm/send/a"), "ie", now)
	require.NoError(t, err)
	send, err := subscription.Sent(push.SendID{15: 1}, pings.PingID{15: 1}, now)
	require.NoError(t, err)

	assert.True(t, send.Open(now.Add(time.Minute)))
	assert.False(t, send.Open(now.Add(time.Hour)))
	assert.Equal(t, now.Add(time.Minute), send.TakeSnapshot().OpenedAt)
	assert.Equal(t, push.AccountID{}, send.Anonymized().TakeSnapshot().Account)
}

func TestAnAlertIsTheFactsAloneAndSmall(t *testing.T) {
	alert := push.Alert{Send: push.SendID{15: 7}, Attack: pings.Attack{
		Victim: "ie", Attacker: "r-jz9cwqzp0k", Ground: "us", Tiles: 240,
		View: pings.View{Lat: 40.4167, Lon: -100.0049, Zoom: 3.04},
	}}

	payload, err := alert.Payload()

	require.NoError(t, err)
	assert.JSONEq(t, `{"kind":"attack","send":"00000000-0000-0000-0000-000000000007","victim":"ie",
		"attacker":"r-jz9cwqzp0k","tiles":240,"ground":"us","lat":40.42,"lon":-100,"zoom":3}`, string(payload))
	assert.Less(t, len(payload), push.MaxPayload)
}
