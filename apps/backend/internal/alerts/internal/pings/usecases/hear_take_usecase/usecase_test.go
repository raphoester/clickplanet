package hear_take_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/discord"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings/usecases/hear_take_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/send_alerts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/roles"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2026, 11, 2, 18, 0, 0, 0, time.UTC)

type fixture struct {
	clock   *cptime.FixedClock
	store   *pings.InMemoryStore
	poster  *pings.RecordedPoster
	book    *roles.Book
	browser *push.InMemoryStore
	pusher  *push.RecordedPusher
	useCase *hear_take_usecase.UseCase
}

func setUp() fixture {
	f := fixture{
		clock: cptime.NewFixedClock(now), store: pings.NewInMemoryStore(), poster: &pings.RecordedPoster{},
		book:    roles.NewBook(roles.NewInMemoryStore(), &roles.FakeMaker{}, nations.NewCatalog(nil)),
		browser: push.NewInMemoryStore(), pusher: &push.RecordedPusher{},
	}
	herald := pings.NewHerald(f.book, nations.NewCatalog(nil), f.poster, pings.Channels{Alerts: "100", Battles: "200"}, "https://clickplanet.lol/play")
	alerts := send_alerts_usecase.New(f.clock, f.browser, f.pusher, &push.SequentialIDs{})
	f.useCase = hear_take_usecase.New(pings.NewWatch(), f.clock, f.store, &pings.SequentialIDs{}, herald, f.browser, alerts,
		cpatomic.FakeTransactioner{})
	return f
}

const endpoint push.Endpoint = "https://fcm.googleapis.com/fcm/send/abc"

func (f fixture) subscribe(t *testing.T, flag nations.Flag) {
	t.Helper()
	subscription, err := push.Subscribe(push.SubscriptionID{15: 1}, push.AccountID{15: 1}, push.Browser{
		Endpoint: endpoint, Keys: push.TestKeys, Device: push.DeviceAndroid, Language: "fr",
	}, flag, now)
	require.NoError(t, err)
	require.NoError(t, f.browser.SaveSubscriptions(t.Context(), subscription))
}

func (f fixture) attack(t *testing.T, victim nations.Flag, at time.Time) {
	t.Helper()
	for range pings.AttackTiles {
		require.NoError(t, f.useCase.Execute(t.Context(), pings.Take{Victim: victim, Attacker: "gb", Ground: "us", At: at}))
	}
}

func TestAnAttackOnALinkedFlagPingsItsRole(t *testing.T) {
	f := setUp()
	role, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)

	f.attack(t, "ie", now)

	require.Len(t, f.poster.Posts, 1)
	assert.Equal(t, discord.ChannelID("100"), f.poster.Posts[0].Channel)
	assert.Equal(t, discord.RoleAudience(role), f.poster.Posts[0].Audience)
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Equal(t, pings.History{now}, history)
}

func TestAFlagNobodyLinkedIsNotPinged(t *testing.T) {
	f := setUp()

	f.attack(t, "ie", now)

	assert.Empty(t, f.poster.Posts)
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Empty(t, history)
}

func TestASecondAttackWithinTheQuietTimeIsNotPinged(t *testing.T) {
	f := setUp()
	_, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)

	f.attack(t, "ie", now)
	f.clock.Advance(time.Hour)
	f.attack(t, "ie", now.Add(time.Hour))
	f.clock.Advance(pings.QuietFor)
	f.attack(t, "ie", now.Add(time.Hour+pings.QuietFor))

	assert.Len(t, f.poster.Posts, 2)
}

func TestAnOldAttackFromABacklogIsNotPinged(t *testing.T) {
	f := setUp()
	_, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)

	f.attack(t, "ie", now.Add(-pings.Fresh-time.Second))

	assert.Empty(t, f.poster.Posts)
}

func TestAPostDiscordRefusedKeepsNoPing(t *testing.T) {
	f := setUp()
	_, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)
	f.poster.Err = discord.ErrRefused

	for i := range pings.AttackTiles {
		err = f.useCase.Execute(t.Context(), pings.Take{Victim: "ie", Attacker: "gb", Ground: "us", At: now})
		if i < pings.AttackTiles-1 {
			require.NoError(t, err)
		}
	}

	require.ErrorIs(t, err, discord.ErrRefused)
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Empty(t, history)
}

func TestAnEnclosureThatAttacksAFlagManyTimesOverPingsItOnce(t *testing.T) {
	f := setUp()
	_, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)
	takes := make([]pings.Take, 0, 10*pings.AttackTiles)
	for range 10 * pings.AttackTiles {
		takes = append(takes, pings.Take{Victim: "ie", Attacker: "gb", Ground: "ie", At: now})
	}

	require.NoError(t, f.useCase.Execute(t.Context(), takes...))

	assert.Len(t, f.poster.Posts, 1, "ten attacks in one batch, one call to defend")
}

func TestAFlagWithBrowsersAndNoDiscordLinkIsAlerted(t *testing.T) {
	f := setUp()
	f.subscribe(t, "ie")

	f.attack(t, "ie", now)

	assert.Empty(t, f.poster.Posts, "no role, no post")
	require.Contains(t, f.pusher.Sent(), endpoint)
	assert.JSONEq(t, `{"kind":"attack","send":"0d000000-0000-0000-0000-000000000001","victim":"ie","attacker":"gb",
		"tiles":200,"ground":"us"}`, string(f.pusher.Sent()[endpoint]))
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Equal(t, pings.History{now}, history, "one attack, one row")
	require.Len(t, f.browser.Sends(), 1)
	assert.Equal(t, push.SendSnapshot{
		ID: push.SendID{0: 0xd, 15: 1}, Account: push.AccountID{15: 1}, Device: push.DeviceAndroid,
		Ping: pings.PingID{0: 0xa, 15: 1}, SentAt: now,
	}, f.browser.Sends()[0])
}

func TestDiscordAndTheBrowsersShareTheCaps(t *testing.T) {
	f := setUp()
	_, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)
	f.subscribe(t, "ie")

	f.attack(t, "ie", now)
	f.clock.Advance(time.Hour)
	f.attack(t, "ie", now.Add(time.Hour))

	assert.Len(t, f.poster.Posts, 1)
	assert.Len(t, f.browser.Sends(), 1, "the second attack is in the quiet time on both channels")
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Equal(t, pings.History{now}, history)
}

func TestAPostDiscordRefusedStillAlertsTheBrowsers(t *testing.T) {
	f := setUp()
	_, err := f.book.Ensure(t.Context(), roles.Nation("ie"))
	require.NoError(t, err)
	f.subscribe(t, "ie")
	f.poster.Err = discord.ErrRefused

	for range pings.AttackTiles {
		err = f.useCase.Execute(t.Context(), pings.Take{Victim: "ie", Attacker: "gb", Ground: "us", At: now})
	}

	require.ErrorIs(t, err, discord.ErrRefused, "the refusal is told")
	assert.Len(t, f.browser.Sends(), 1)
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Equal(t, pings.History{now}, history, "the row is kept: the browsers were told")
}

func TestABrowserOfAnotherFlagIsNotAlerted(t *testing.T) {
	f := setUp()
	f.subscribe(t, "fr")

	f.attack(t, "ie", now)

	assert.Empty(t, f.pusher.Sent())
	history, err := f.store.AttackPingsOf(t.Context(), "ie", now.Add(-pings.Day))
	require.NoError(t, err)
	assert.Empty(t, history)
}
