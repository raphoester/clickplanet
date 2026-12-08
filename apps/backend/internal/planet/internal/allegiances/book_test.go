package allegiances_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	alice = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"
	bob   = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e60"
)

func book() (allegiances.Book, *allegiances.MemoryStore, *cptime.FixedClock) {
	b, store, clock, _ := bookTelling()
	return b, store, clock
}

func bookTelling() (allegiances.Book, *allegiances.MemoryStore, *cptime.FixedClock, *allegiances.RecordedPledges) {
	store := allegiances.NewMemoryStore()
	clock := cptime.NewFixedClock(at)
	told := &allegiances.RecordedPledges{}

	return allegiances.NewBook(store, catalog.NewOpenCatalog(), unlocked, allegiances.EveryFlagStands{}, clock, told), store, clock, told
}

func TestAnAccountIsHeldToItsFlagForAnHourAfterAChange(t *testing.T) {
	b, store, clock := book()
	payer := clicks.Payer{Account: alice}

	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	require.NoError(t, b.Pledge(t.Context(), payer, "de"))

	clock.Advance(59 * time.Minute)
	err := b.Pledge(t.Context(), payer, "fr")
	require.ErrorIs(t, err, allegiances.ErrChangedTooSoon)
	assert.Equal(t, allegiances.Snapshot{Flag: "de", ChangedAt: at}, store.Kept(alice))

	clock.Advance(time.Minute)
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	assert.Equal(t, allegiances.Snapshot{Flag: "fr", ChangedAt: at.Add(time.Hour)}, store.Kept(alice))
}

func TestAReleasedAccountChangesItsFlagAtOnce(t *testing.T) {
	b, store, clock := book()
	payer := clicks.Payer{Account: alice}
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	require.NoError(t, b.Pledge(t.Context(), payer, "de"))
	clock.Advance(time.Minute)

	require.NoError(t, b.Release(t.Context(), alice))
	assert.Equal(t, allegiances.Snapshot{Flag: "de"}, store.Kept(alice))

	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	assert.Equal(t, allegiances.Snapshot{Flag: "fr", ChangedAt: at.Add(time.Minute)}, store.Kept(alice))
}

func TestReleasingAnAccountWithNoFlagKeepsNothing(t *testing.T) {
	b, store, _ := book()

	require.NoError(t, b.Release(t.Context(), bob))

	assert.Equal(t, allegiances.Snapshot{}, store.Kept(bob))
}

func unlocked() allegiances.Lock { return false }

func TestNoAccountChangesItsFlagWhileTheRulesLockThem(t *testing.T) {
	var lock allegiances.Lock
	store := allegiances.NewMemoryStore()
	b := allegiances.NewBook(store, catalog.NewOpenCatalog(), func() allegiances.Lock { return lock }, allegiances.EveryFlagStands{},
		cptime.NewFixedClock(at), &allegiances.RecordedPledges{})
	payer := clicks.Payer{Account: alice}
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))

	lock = true
	err := b.Pledge(t.Context(), payer, "de")
	require.ErrorIs(t, err, allegiances.ErrLocked)
	var refusal allegiances.Refusal
	require.ErrorAs(t, err, &refusal)
	assert.True(t, refusal.Locked)
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: bob}, "de"), "a first flag is still taken")
	flag, err := b.Played(t.Context(), payer, "de")
	require.NoError(t, err)
	assert.Equal(t, "fr", flag, "the lock keeps the account on its flag")

	lock = false
	require.NoError(t, b.Pledge(t.Context(), payer, "de"))
	assert.Equal(t, allegiances.Snapshot{Flag: "de", ChangedAt: at}, store.Kept(alice))
}

func TestEachAccountHasItsOwnFlag(t *testing.T) {
	b, store, _ := book()

	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice, Scope: "1.2.3.4"}, "fr"))
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice, Scope: "1.2.3.4"}, "de"))
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: bob, Scope: "1.2.3.4"}, "fr"))

	assert.Equal(t, "de", store.Kept(alice).Flag)
	assert.Equal(t, "fr", store.Kept(bob).Flag)
}

func TestACallerWithNoAccountPledgesNothingAndPlaysAnyFlag(t *testing.T) {
	b, store, _ := book()
	payer := clicks.Payer{Scope: "1.2.3.4"}

	require.ErrorIs(t, b.Pledge(t.Context(), payer, "fr"), allegiances.ErrNoAccount)
	flag, err := b.Played(t.Context(), payer, "de")
	require.NoError(t, err)
	assert.Equal(t, "de", flag)

	assert.Equal(t, allegiances.Snapshot{}, store.Kept(allegiances.NoAccount))
}

func TestAFlagThatIsNoCountryIsRefusedAndNotKept(t *testing.T) {
	b, store, _ := book()
	payer := clicks.Payer{Account: alice}
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))

	require.ErrorIs(t, b.Pledge(t.Context(), payer, "zz"), clicks.ErrUnknownCountry)

	assert.Equal(t, "fr", store.Kept(alice).Flag)
}

func TestAnAccountPlaysForTheFlagItPledgedWhateverFlagThePageAsks(t *testing.T) {
	b, store, clock := book()
	payer := clicks.Payer{Account: alice}

	_, err := b.Played(t.Context(), payer, "fr")
	require.ErrorIs(t, err, allegiances.ErrNoFlag)
	assert.Equal(t, allegiances.Snapshot{}, store.Kept(alice), "a refused click pledges nothing")
	flag, err := b.Played(t.Context(), payer, "zz")
	require.NoError(t, err, "the click refuses a flag that is no country")
	assert.Equal(t, "zz", flag)

	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	clock.Advance(2 * time.Hour)
	for _, asked := range []string{"fr", "de", "zz", ""} {
		flag, err := b.Played(t.Context(), payer, asked)
		require.NoError(t, err, asked)
		assert.Equal(t, "fr", flag, "a page that asks %q plays for the flag pledged", asked)
	}
}

func TestAFlagThatCannotBeReadPlaysTheFlagAsked(t *testing.T) {
	b, store, _ := book()
	payer := clicks.Payer{Account: alice}
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	store.FailWith(errors.New("postgres is down"))

	flag, err := b.Played(t.Context(), payer, "de")

	require.ErrorIs(t, err, allegiances.ErrUnread)
	assert.Equal(t, "de", flag)
}

func TestEachFlagSetOrChangedIsToldOnceWritten(t *testing.T) {
	b, _, clock, told := bookTelling()
	payer := clicks.Payer{Account: alice}

	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	require.NoError(t, b.Pledge(t.Context(), payer, "de"))
	require.ErrorIs(t, b.Pledge(t.Context(), payer, "it"), allegiances.ErrChangedTooSoon)
	clock.Advance(time.Hour)
	require.NoError(t, b.Pledge(t.Context(), payer, "it"))

	assert.Equal(t, []allegiances.RecordedPledge{
		{Account: alice, Flag: "fr"},
		{Account: alice, Flag: "de", Previous: "fr"},
		{Account: alice, Flag: "it", Previous: "de"},
	}, told.Told())
}

func TestAReleaseTellsNothing(t *testing.T) {
	b, _, _, told := bookTelling()
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, "fr"))

	require.NoError(t, b.Release(t.Context(), alice))

	assert.Len(t, told.Told(), 1)
}

func TestInAnArenaAnAccountWhoseFlagIsOutPicksAFlagStillInAtOnce(t *testing.T) {
	store := allegiances.NewMemoryStore()
	told := &allegiances.RecordedPledges{}
	locked := func() allegiances.Lock { return true }
	payer := clicks.Payer{Account: alice}
	require.NoError(t, allegiances.NewBook(store, catalog.NewOpenCatalog(), locked, allegiances.EveryFlagStands{},
		cptime.NewFixedClock(at), &allegiances.RecordedPledges{}).Pledge(t.Context(), payer, "fr"))
	arena := allegiances.NewBook(store, catalog.NewOpenCatalog(), locked, allegiances.StandingFlags{"de"}, cptime.NewFixedClock(at), told)

	require.ErrorIs(t, arena.Pledge(t.Context(), payer, "it"), allegiances.ErrDown)
	require.NoError(t, arena.Pledge(t.Context(), payer, "de"))

	assert.Equal(t, allegiances.Snapshot{Flag: "de"}, store.Kept(alice))
	assert.Equal(t, []allegiances.RecordedPledge{{Account: alice, Flag: "de", Previous: "fr"}}, told.Told())
}

func TestTheFlagOfAnAccountIsTheOneItPledgedAndNoneBefore(t *testing.T) {
	b, _, _ := book()
	payer := clicks.Payer{Account: alice}

	before, err := b.FlagOf(t.Context(), payer)
	require.NoError(t, err)
	assert.Empty(t, before)

	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	after, err := b.FlagOf(t.Context(), payer)
	require.NoError(t, err)
	assert.Equal(t, "fr", after)

	none, err := b.FlagOf(t.Context(), clicks.Payer{})
	require.NoError(t, err)
	assert.Empty(t, none, "a caller with no account plays for no flag")
}

func TestEveryTellerHearsEachPledge(t *testing.T) {
	first, second := &allegiances.RecordedPledges{}, &allegiances.RecordedPledges{}
	b := allegiances.NewBook(allegiances.NewMemoryStore(), catalog.NewOpenCatalog(), unlocked, allegiances.EveryFlagStands{},
		cptime.NewFixedClock(at), allegiances.Tellers{first, second})

	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, "fr"))

	assert.Equal(t, first.Told(), second.Told())
	assert.Len(t, first.Told(), 1)
}

func TestAFlagOpenedWhileTheServerRunsIsPledgedAndAClosedOneIsRefused(t *testing.T) {
	const rennes = "r-k3p9x2ma0b"
	flags := catalog.NewCatalog(catalog.NewMemoryStore(), catalog.Unlocked)
	store := allegiances.NewMemoryStore()
	b := allegiances.NewBook(store, flags, unlocked, allegiances.EveryFlagStands{}, cptime.NewFixedClock(at),
		&allegiances.RecordedPledges{})

	require.ErrorIs(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, rennes), clicks.ErrUnknownCountry)

	require.NoError(t, flags.Open(t.Context(), rennes, at.Add(-time.Hour)))
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, rennes))
	assert.Equal(t, rennes, store.Kept(alice).Flag)

	require.NoError(t, flags.Close(t.Context(), rennes, at))
	require.ErrorIs(t, b.Pledge(t.Context(), clicks.Payer{Account: bob}, rennes), clicks.ErrUnknownCountry)
}

func TestThePlayersOfAFlagClosedPickAnotherAtOnceAndKeepItWhileALockHolds(t *testing.T) {
	const rennes = "r-k3p9x2ma0b"
	locked := false
	flags := catalog.NewCatalog(catalog.NewMemoryStore(), func() bool { return locked })
	store := allegiances.NewMemoryStore()
	clock := cptime.NewFixedClock(at)
	b := allegiances.NewBook(store, flags, func() allegiances.Lock { return allegiances.Lock(locked) },
		allegiances.EveryFlagStands{}, clock, &allegiances.RecordedPledges{})
	require.NoError(t, flags.Open(t.Context(), rennes, at.Add(-time.Hour)))
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, "fr"))
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, rennes))
	clock.Advance(time.Minute)

	locked = true
	require.NoError(t, flags.Close(t.Context(), rennes, at.Add(time.Minute)))
	require.ErrorIs(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, "de"), allegiances.ErrLocked,
		"a battle plays to its end: the flag closed stays playable, and the lock holds")
	flag, err := b.Played(t.Context(), clicks.Payer{Account: alice}, "de")
	require.NoError(t, err)
	assert.Equal(t, rennes, flag)

	locked = false
	require.NoError(t, b.Pledge(t.Context(), clicks.Payer{Account: alice}, "de"), "no hour of wait")
	assert.Equal(t, "de", store.Kept(alice).Flag)
	require.ErrorIs(t, b.Pledge(t.Context(), clicks.Payer{Account: bob}, rennes), clicks.ErrUnknownCountry)
}

func TestAnAccountThatMovedItsTilesPlaysForTheFlagAtOnceAndStartsNoWait(t *testing.T) {
	b, store, clock, told := bookTelling()
	payer := clicks.Payer{Account: alice}
	require.NoError(t, b.Pledge(t.Context(), payer, "fr"))
	require.NoError(t, b.Pledge(t.Context(), payer, "de"))
	clock.Advance(time.Minute)

	require.NoError(t, b.Move(t.Context(), alice, "r-0000000001"))
	assert.Equal(t, allegiances.Snapshot{Flag: "r-0000000001"}, store.Kept(alice))
	assert.Equal(t, allegiances.RecordedPledge{Account: alice, Flag: "r-0000000001", Previous: "de"}, told.Told()[2])

	require.NoError(t, b.Pledge(t.Context(), payer, "fr"), "no wait started")
}
