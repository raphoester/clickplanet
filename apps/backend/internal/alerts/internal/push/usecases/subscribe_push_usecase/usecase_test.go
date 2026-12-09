package subscribe_push_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/subscribe_push_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	ada = push.AccountID{15: 1}
	bob = push.AccountID{15: 2}
)

type pledged map[links.AccountID]nations.Flag

func (p pledged) FlagOf(_ context.Context, account links.AccountID) (nations.Flag, error) {
	return p[account], nil
}

type unreachable struct{}

func (unreachable) FlagOf(context.Context, links.AccountID) (nations.Flag, error) {
	return "", errors.New("planet is down")
}

func browser(endpoint push.Endpoint) push.Browser {
	return push.Browser{Endpoint: endpoint, Keys: push.TestKeys, Device: push.DeviceAndroid, Language: "fr"}
}

func setUp(allegiances subscribe_push_usecase.Allegiances) (*push.InMemoryStore, *cptime.FixedClock, *subscribe_push_usecase.UseCase) {
	store, clock := push.NewInMemoryStore(), cptime.NewFixedClock(now)
	return store, clock, subscribe_push_usecase.New(clock, store, allegiances, &push.SequentialIDs{}, cpatomic.FakeTransactioner{})
}

func TestABrowserIsKeptWithTheFlagTheAccountPledged(t *testing.T) {
	store, _, useCase := setUp(pledged{ada: "ie"})

	require.NoError(t, useCase.Execute(t.Context(), ada, browser("https://fcm.googleapis.com/fcm/send/a")))

	assert.Equal(t, []push.SubscriptionSnapshot{{
		ID: push.SubscriptionID{0: 0xc, 15: 1}, Account: ada, Endpoint: "https://fcm.googleapis.com/fcm/send/a",
		Keys: push.TestKeys, Device: push.DeviceAndroid, Flag: "ie", Language: "fr", CreatedAt: now,
	}}, store.Subscriptions())
}

func TestABrowserKeptAlreadyMovesToTheAccountThatSubscribes(t *testing.T) {
	store, clock, useCase := setUp(pledged{ada: "ie", bob: "gb"})
	require.NoError(t, useCase.Execute(t.Context(), ada, browser("https://fcm.googleapis.com/fcm/send/a")))
	clock.Advance(time.Hour)

	require.NoError(t, useCase.Execute(t.Context(), bob, browser("https://fcm.googleapis.com/fcm/send/a")))

	kept := store.Subscriptions()
	require.Len(t, kept, 1, "one browser, one row")
	assert.Equal(t, push.SubscriptionID{0: 0xc, 15: 1}, kept[0].ID)
	assert.Equal(t, bob, kept[0].Account)
	assert.Equal(t, nations.Flag("gb"), kept[0].Flag)
}

func TestASixthBrowserForgetsTheOldest(t *testing.T) {
	store, clock, useCase := setUp(pledged{ada: "ie"})
	for _, letter := range "abcdef" {
		require.NoError(t, useCase.Execute(t.Context(), ada, browser(push.Endpoint("https://fcm.googleapis.com/fcm/send/"+string(letter)))))
		clock.Advance(time.Minute)
	}

	kept := store.Subscriptions()
	require.Len(t, kept, push.MostBrowsers)
	assert.Equal(t, push.Endpoint("https://fcm.googleapis.com/fcm/send/b"), kept[0].Endpoint)
}

func TestAnAccountThatNeverPledgedIsKeptWithNoFlag(t *testing.T) {
	store, _, useCase := setUp(pledged{})

	require.NoError(t, useCase.Execute(t.Context(), ada, browser("https://fcm.googleapis.com/fcm/send/a")))

	assert.Empty(t, store.Subscriptions()[0].Flag)
}

func TestAnInvalidBrowserOrPlanetDownKeepsNothing(t *testing.T) {
	store, _, useCase := setUp(pledged{})
	err := useCase.Execute(t.Context(), ada, browser("https://evil.example/push"))
	require.ErrorIs(t, err, push.ErrInvalidSubscription)

	store2, _, down := setUp(unreachable{})
	require.Error(t, down.Execute(t.Context(), ada, browser("https://fcm.googleapis.com/fcm/send/a")))

	assert.Empty(t, store.Subscriptions())
	assert.Empty(t, store2.Subscriptions())
}
