package clash_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

var (
	ada  = clash.AccountID{15: 1}
	bob  = clash.AccountID{15: 2}
	cleo = clash.AccountID{15: 3}
	dan  = clash.AccountID{15: 4}
	eve  = clash.AccountID{15: 5}
	now  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ohio = clash.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: 250, Centre: 77}
)

func rules(t *testing.T) clash.Rules {
	t.Helper()
	kept, err := clash.RulesOf(clash.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
		Games: []clash.Game{clash.GamePlane, clash.GameLoop, clash.GameFlag},
	})
	require.NoError(t, err)
	return kept
}

func opened(t *testing.T, teamSize uint32) *clash.Clash {
	t.Helper()
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, teamSize, clash.OpeningBet{Count: 100}, near(77, 100), rules(t), now)
	require.NoError(t, err)
	return clash.ClashOf(l.Snapshot())
}

func near(epicentre clash.TileID, count int) []clash.TileID {
	tiles := make([]clash.TileID, count)
	for i := range tiles {
		tiles[i] = epicentre + clash.TileID(i)
	}
	return tiles
}

func ready(t *testing.T, l *clash.Clash, players ...clash.AccountID) {
	t.Helper()
	for _, player := range players {
		require.NoError(t, l.MarkReady(player))
	}
}

func full(t *testing.T) *clash.Clash {
	t.Helper()
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "fr", 0, nil, rules(t)))
	require.NoError(t, l.Join(cleo, "de", 0, nil, rules(t)))
	require.NoError(t, l.Join(dan, "de", 0, nil, rules(t)))
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 3, Count: 0}, "earth-2", []clash.TileID{}, rules(t)))
	require.NoError(t, l.SetBet(cleo, clash.Bet{Epicentre: 10, Count: 3}, "earth-2", near(10, 3), rules(t)))
	require.NoError(t, l.SetBet(dan, clash.Bet{Epicentre: 20, Count: 1}, "earth-2", near(20, 1), rules(t)))
	ready(t, l, ada, bob, cleo, dan)
	return clash.ClashOf(l.Snapshot())
}

func TestTheOrganiserBetsAroundTheRegionsCentre(t *testing.T) {
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 2, clash.OpeningBet{Count: 100}, near(77, 100), rules(t), now)
	require.NoError(t, err)

	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseOpen, snapshot.Phase)
	assert.Equal(t, []clash.Player{{
		Account: ada, Country: "fr", Level: 12, Bet: clash.Bet{Epicentre: 77, Count: 100}, Stake: near(77, 100),
	}}, snapshot.Players)
	assert.Equal(t, []clash.Fact{clash.Opened{Clash: snapshot}}, l.Facts())
}

func TestThePotIsTheTilesAtStakeNotTheBetsCounts(t *testing.T) {
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 2, clash.OpeningBet{Count: 9}, near(77, 8), rules(t), now)
	require.NoError(t, err)
	assert.Equal(t, uint32(8), l.Pot(), "the organiser asked 9 and holds 8: its bet is short")

	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 3}, "earth-2", near(9, 5), rules(t)))
	assert.Equal(t, uint32(11), l.Pot())
}

func TestAnOrganiserNeedsMoreThanTheRegionShare(t *testing.T) {
	for name, region := range map[string]clash.Region{
		"half":      {Board: "earth-2", Province: 1, Tiles: 400, Held: 200, Centre: 1},
		"too small": {Board: "earth-2", Province: 1, Tiles: 199, Held: 199, Centre: 1},
	} {
		_, err := clash.Open(clash.NewID(), ada, "fr", 12, region, clash.GamePlane, 2, clash.OpeningBet{}, nil, rules(t), now)
		require.ErrorIs(t, err, clash.ErrRegion, name)
	}
}

func TestAnOpeningOutsideTheRulesIsRefused(t *testing.T) {
	_, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 6, clash.OpeningBet{}, nil, rules(t), now)
	require.ErrorIs(t, err, clash.ErrTeamSize)
	_, err = clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 0, clash.OpeningBet{}, nil, rules(t), now)
	require.ErrorIs(t, err, clash.ErrTeamSize)
	_, err = clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 2, clash.OpeningBet{Count: 1001}, []clash.TileID{}, rules(t), now)
	require.ErrorIs(t, err, clash.ErrInvalidBet)
	_, err = clash.Open(clash.NewID(), ada, "", 12, ohio, clash.GamePlane, 2, clash.OpeningBet{}, nil, rules(t), now)
	require.ErrorIs(t, err, clash.ErrNoFlag)
}

func TestAJoinClearsEveryReadyMark(t *testing.T) {
	l := opened(t, 2)
	ready(t, l, ada)
	l = clash.ClashOf(l.Snapshot())

	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))

	snapshot := l.Snapshot()
	assert.False(t, snapshot.Players[0].Ready)
	assert.Equal(t, []clash.Fact{
		clash.Joined{Clash: snapshot.ID, Version: snapshot.Version, Account: bob, Country: "de"},
		clash.ReadyCleared{Clash: snapshot.ID, Version: snapshot.Version},
	}, l.Facts())
}

func TestFixedBuyInKeepsTheOfferAndEveryFullStakeReady(t *testing.T) {
	opening := clash.OpeningBet{Count: 2, FixedBuyIn: true}
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, opening, near(77, 3), rules(t), now)
	require.NoError(t, err)
	opened := l.Snapshot()
	assert.True(t, opened.FixedBuyIn)
	assert.True(t, opened.Players[0].Ready)
	assert.Equal(t, []clash.Fact{clash.Opened{Clash: opened}}, l.Facts())
	l = clash.ClashOf(opened)
	require.ErrorIs(t, l.Join(bob, "de", 3, near(80, 1), rules(t)), clash.ErrShortBet)
	assert.Equal(t, opened, l.Snapshot())
	require.NoError(t, l.Join(bob, "de", 3, near(80, 3), rules(t)))
	joined := l.Snapshot()
	assert.Equal(t, []clash.Fact{
		clash.Joined{Clash: opened.ID, Version: 2, Account: bob, Country: "de", Level: 3},
		clash.BetChanged{Clash: opened.ID, Version: 3, Account: bob, Bet: clash.Bet{Epicentre: 77, Count: 2}, Stake: near(80, 2)},
		clash.ReadyMarked{Clash: opened.ID, Version: 4, Account: bob},
	}, l.Facts())
	require.NoError(t, l.Join(bob, "de", 3, nil, rules(t)))
	require.ErrorIs(t, l.SetBet(ada, clash.Bet{Count: 1}, ohio.Board, near(77, 2), rules(t)), clash.ErrFixedBuyIn)
	require.ErrorIs(t, l.SetBet(bob, clash.Bet{Epicentre: 80, Count: 2}, ohio.Board, near(80, 2), rules(t)), clash.ErrFixedBuyIn)
	require.ErrorIs(t, l.Change(ada, clash.GameLoop, 1, rules(t)), clash.ErrFixedBuyIn)
	require.ErrorIs(t, l.Change(ada, clash.GamePlane, 2, rules(t)), clash.ErrFixedBuyIn)
	assert.Equal(t, joined, l.Snapshot())

	require.NoError(t, l.Join(cleo, "it", 3, near(90, 2), rules(t)))
	require.NoError(t, l.Leave(cleo, now))
	require.NoError(t, l.Join(cleo, "it", 3, near(90, 2), rules(t)))
	require.NoError(t, l.Kick(ada, cleo))
	require.NoError(t, l.Lock(ada))
	require.NoError(t, l.Stop(clash.StoppedMapBusy))
	require.True(t, l.Release(now))
	require.NoError(t, l.Lock(ada))
}

func TestZeroBuyInAlsoSeatsPlayersReadyAtTheRegionCentre(t *testing.T) {
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{FixedBuyIn: true}, nil, rules(t), now)
	require.NoError(t, err)
	require.ErrorIs(t, l.CheckBuyIn(nil), clash.ErrFixedBuyIn)
	require.NoError(t, l.CheckBuyIn(new(uint32)))
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	for _, seat := range l.Snapshot().Players {
		assert.Equal(t, clash.Bet{Epicentre: ohio.Centre}, seat.Bet)
		assert.Empty(t, seat.Stake)
		assert.True(t, seat.Ready)
	}
	require.NoError(t, l.Lock(ada))
	assert.True(t, l.Seal(now, rules(t)))
}

func TestAJoinTwiceChangesNothing(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	version := l.Snapshot().Version
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	assert.Equal(t, version, l.Snapshot().Version)
}

func TestEachCountryHasTheTeamSize(t *testing.T) {
	l := opened(t, 1)
	require.ErrorIs(t, l.Join(bob, "fr", 0, nil, rules(t)), clash.ErrCountryFull)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.Join(cleo, "it", 0, nil, rules(t)))
	require.ErrorIs(t, l.Join(dan, "es", 0, nil, rules(t)), clash.ErrTooManyCountries)
}

func TestAPlayerWithNoFlagCannotJoin(t *testing.T) {
	require.ErrorIs(t, opened(t, 2).Join(bob, "", 0, nil, rules(t)), clash.ErrNoFlag)
}

func TestAKickedPlayerNeverComesBack(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.ErrorIs(t, l.Kick(bob, ada), clash.ErrNotOrganiser)
	require.ErrorIs(t, l.Kick(ada, ada), clash.ErrOrganiserStays)

	require.NoError(t, l.Kick(ada, bob))

	require.ErrorIs(t, l.Join(bob, "de", 0, nil, rules(t)), clash.ErrKicked)
	assert.Len(t, l.Snapshot().Players, 1)
	require.ErrorIs(t, l.Kick(ada, cleo), clash.ErrNotSeated)
}

func TestTheOrganiserLeavingCancelsTheClash(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.Leave(bob, now))
	assert.Len(t, l.Snapshot().Players, 1)
	l = clash.ClashOf(l.Snapshot())

	require.NoError(t, l.Leave(ada, now))

	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseCancelled, snapshot.Phase)
	assert.Equal(t, clash.OrganiserLeft, snapshot.Cancel)
	assert.Equal(t, []clash.Fact{
		clash.Left{Clash: snapshot.ID, Version: snapshot.Version - 1, Account: ada, Reason: clash.LeftByChoice},
		clash.Cancelled{Clash: snapshot.ID, Version: snapshot.Version, Reason: clash.OrganiserLeft},
	}, l.Facts())
}

func TestABetChangeClearsEveryReadyMarkAndTheShortMark(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	ready(t, l, ada, bob)
	l = clash.ClashOf(l.Snapshot())

	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 40}, "earth-2", near(9, 40), rules(t)))

	snapshot := l.Snapshot()
	assert.Equal(t, clash.Player{
		Account: bob, Country: "de", Bet: clash.Bet{Epicentre: 9, Count: 40}, Stake: near(9, 40),
	}, snapshot.Players[1])
	assert.False(t, snapshot.Players[0].Ready)
	assert.Equal(t, []clash.Fact{
		clash.BetChanged{
			Clash: snapshot.ID, Version: snapshot.Version, Account: bob, Bet: clash.Bet{Epicentre: 9, Count: 40},
			Stake: near(9, 40),
		},
		clash.ReadyCleared{Clash: snapshot.ID, Version: snapshot.Version},
	}, l.Facts())
}

func TestABetStaysInTheRules(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.ErrorIs(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 1001}, "earth-2", near(9, 1000), rules(t)), clash.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(bob, clash.Bet{Count: 4}, "earth-2", near(77, 4), rules(t)), clash.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 4}, "earth-1", near(9, 4), rules(t)), clash.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 4}, "", near(9, 4), rules(t)), clash.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(ada, clash.Bet{Epicentre: 9, Count: 4}, "earth-2", near(9, 4), rules(t)), clash.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(cleo, clash.Bet{Epicentre: 9, Count: 4}, "earth-2", near(9, 4), rules(t)), clash.ErrNotSeated)
	require.NoError(t, l.SetBet(bob, clash.Bet{}, "earth-2", []clash.TileID{}, rules(t)))

	require.NoError(t, l.SetBet(ada, clash.Bet{Count: 4}, "earth-2", near(77, 4), rules(t)))
	assert.Equal(t, clash.Bet{Epicentre: 77, Count: 4}, l.Snapshot().Players[0].Bet)
}

func TestAPlayerSitsWithItsLevel(t *testing.T) {
	l := opened(t, 2)

	require.NoError(t, l.Join(bob, "de", 7, nil, rules(t)))

	snapshot := l.Snapshot()
	assert.Equal(t, uint32(12), snapshot.Players[0].Level)
	assert.Equal(t, uint32(7), snapshot.Players[1].Level)
	assert.Contains(t, l.Facts(), clash.Fact(clash.Joined{
		Clash: snapshot.ID, Version: snapshot.Version, Account: bob, Country: "de", Level: 7,
	}))
}

func TestABetOverFewerTilesThanItsCountShowsShortWithTheTilesHeld(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))

	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 40}, "earth-2", near(9, 25), rules(t)))

	snapshot := l.Snapshot()
	assert.True(t, snapshot.Players[1].Short)
	assert.Equal(t, near(9, 25), snapshot.Players[1].Stake)
	assert.Contains(t, l.Facts(), clash.Fact(clash.BetChanged{
		Clash: snapshot.ID, Version: snapshot.Version, Account: bob, Bet: clash.Bet{Epicentre: 9, Count: 40},
		Stake: near(9, 25), Short: true,
	}))
	l = clash.ClashOf(snapshot)
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 40}, "earth-2", near(9, 25), rules(t)))
	assert.Empty(t, l.Facts(), "the same bet over the same tiles changes nothing")
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 40}, "earth-2", near(9, 60), rules(t)))
	assert.False(t, l.Snapshot().Players[1].Short, "the same bet over more tiles held is no longer short")
	assert.Equal(t, near(9, 40), l.Snapshot().Players[1].Stake)
}

func TestAPlayerShortOfItsBetCannotBeReady(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 40}, "earth-2", near(9, 25), rules(t)))

	require.ErrorIs(t, l.MarkReady(bob), clash.ErrShortBet)

	assert.False(t, l.Snapshot().Players[1].Ready)
}

func TestARestakeShowsTheTilesLostSinceTheBetAndKeepsTheReadyMarks(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 40}, "earth-2", near(9, 40), rules(t)))
	ready(t, l, ada)
	l = clash.ClashOf(l.Snapshot())

	require.NoError(t, l.Restake(bob, near(9, 37)))

	snapshot := l.Snapshot()
	assert.True(t, snapshot.Players[0].Ready)
	assert.Equal(t, clash.Player{
		Account: bob, Country: "de", Bet: clash.Bet{Epicentre: 9, Count: 40}, Stake: near(9, 37), Short: true,
	}, snapshot.Players[1])
	assert.Equal(t, []clash.Fact{clash.BetChanged{
		Clash: snapshot.ID, Version: snapshot.Version, Account: bob, Bet: clash.Bet{Epicentre: 9, Count: 40}, Previous: 40,
		Stake: near(9, 37), Short: true,
	}}, l.Facts())
	require.ErrorIs(t, l.MarkReady(bob), clash.ErrShortBet)
	l = clash.ClashOf(l.Snapshot())
	require.NoError(t, l.Restake(bob, near(9, 37)))
	assert.Empty(t, l.Facts(), "the same tiles held change nothing")
	require.NoError(t, l.Restake(bob, near(9, 45)))
	require.NoError(t, l.MarkReady(bob))
	assert.Equal(t, near(9, 40), l.Snapshot().Players[1].Stake)
}

func TestAPlayerSeesTheResultOfAClashOnceItIsOver(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.ErrorIs(t, l.SeeResult(bob), clash.ErrNotOver)
	require.NoError(t, l.Cancel(clash.OperatorCalled, now))
	version := l.Snapshot().Version
	l = clash.ClashOf(l.Snapshot())

	require.NoError(t, l.SeeResult(bob))
	require.NoError(t, l.SeeResult(bob))

	snapshot := l.Snapshot()
	assert.True(t, snapshot.Players[1].ResultSeen)
	assert.False(t, snapshot.Players[0].ResultSeen, "each player sees its own")
	assert.Equal(t, version, snapshot.Version, "no other player sees it")
	assert.Empty(t, l.Facts())
	require.ErrorIs(t, l.SeeResult(cleo), clash.ErrNotSeated)
}

func TestAnOrganiserWhoLeftHasSeenTheEndOfItsClash(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))

	require.NoError(t, l.Leave(ada, now))

	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseCancelled, snapshot.Phase)
	assert.True(t, snapshot.Players[0].ResultSeen)
	assert.False(t, snapshot.Players[1].ResultSeen, "bob did not leave: he learns it was called off")
}

func TestAnOrganiserWhoPledgedAnotherFlagHasSeenTheEndOfItsClash(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))

	require.NoError(t, l.Unseat(map[clash.AccountID]clash.Country{ada: "it", bob: "fr", cleo: "de", dan: "de"}, now))

	seen := map[clash.AccountID]bool{}
	for _, player := range l.Snapshot().Players {
		seen[player.Account] = player.ResultSeen
	}
	assert.Equal(t, map[clash.AccountID]bool{ada: true, bob: false, cleo: false, dan: false}, seen)
}

func TestTheLockedTilesBecomeTheStake(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))
	lock := clash.NewLockID()

	require.NoError(t, l.Hold(cleo, lock, []clash.TileID{30, 31, 32}))

	assert.Equal(t, []clash.TileID{30, 31, 32}, l.Snapshot().Players[2].Stake)
	assert.False(t, l.Snapshot().Players[2].Short)
}

func TestOnlyAFullReadyClashLocks(t *testing.T) {
	l := opened(t, 2)
	ready(t, l, ada)
	require.ErrorIs(t, l.Lock(ada), clash.ErrTooFewCountries)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	ready(t, l, ada, bob)
	require.ErrorIs(t, l.Lock(ada), clash.ErrUnevenTeams)
	require.NoError(t, l.Join(cleo, "de", 0, nil, rules(t)))
	require.NoError(t, l.Join(dan, "fr", 0, nil, rules(t)))
	ready(t, l, ada, bob, cleo)
	require.ErrorIs(t, l.Lock(ada), clash.ErrNotReady)
	ready(t, l, dan)
	require.ErrorIs(t, l.Lock(bob), clash.ErrNotOrganiser)

	require.NoError(t, l.Lock(ada))

	assert.Equal(t, clash.PhaseLocking, l.Snapshot().Phase)
	require.ErrorIs(t, l.Join(eve, "de", 0, nil, rules(t)), clash.ErrNotOpen)
	require.ErrorIs(t, l.Leave(bob, now), clash.ErrNotOpen)
	require.ErrorIs(t, l.SetBet(bob, clash.Bet{}, "earth-2", []clash.TileID{}, rules(t)), clash.ErrNotOpen)
}

func lockAll(t *testing.T, l *clash.Clash) {
	t.Helper()
	for _, player := range l.Unheld() {
		lock := clash.NewLockID()
		require.NoError(t, l.Hold(player.Account, lock, near(player.Bet.Epicentre, int(player.Bet.Count))))
		require.NoError(t, l.Confirm(lock, now, rules(t)))
	}
}

func TestEveryBetLockedStartsTheClashAfterTheDelay(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))
	assert.Len(t, l.Unheld(), 3, "bob's bet of 0 needs no lock")

	lockAll(t, l)

	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseLocked, snapshot.Phase)
	assert.Equal(t, now.Add(5*time.Second), *snapshot.StartsAt)
	assert.Contains(t, l.Facts(), clash.Fact(clash.LockingDone{
		Clash: snapshot.ID, Version: snapshot.Version, StartsAt: now.Add(5 * time.Second), Stakes: []clash.Stake{
			{Account: ada, Tiles: near(77, 100)},
			{Account: bob, Tiles: []clash.TileID{}},
			{Account: cleo, Tiles: near(10, 3)},
			{Account: dan, Tiles: near(20, 1)},
		},
	}))
	assert.False(t, l.Due(now.Add(4*time.Second)))
	assert.True(t, l.Due(now.Add(5*time.Second)))
	require.NoError(t, l.Start())
	assert.Equal(t, clash.PhasePlaying, l.Snapshot().Phase)
}

func TestAClashOfZeroBetsLocksAtOnce(t *testing.T) {
	l := opened(t, 1)
	require.NoError(t, l.SetBet(ada, clash.Bet{}, "earth-2", []clash.TileID{}, rules(t)))
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	ready(t, l, ada, bob)
	require.NoError(t, l.Lock(ada))

	assert.True(t, l.Seal(now, rules(t)))
	assert.Equal(t, clash.PhaseLocked, l.Snapshot().Phase)
}

func TestAShortBetGivesTheLocksBackAndOpensTheClashAgain(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))
	first := clash.NewLockID()
	require.NoError(t, l.Hold(ada, first, near(77, 100)))
	require.NoError(t, l.Confirm(first, now, rules(t)))
	l = clash.ClashOf(l.Snapshot())

	require.NoError(t, l.FallShort(cleo, near(10, 2)))

	assert.Equal(t, clash.PhaseReopening, l.Snapshot().Phase)
	assert.False(t, l.Release(now), "ada's lock is still held")
	held := l.Holding()
	require.Len(t, held, 1)
	l.Free(held[0].Lock)
	require.True(t, l.Release(now))

	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseOpen, snapshot.Phase)
	assert.True(t, snapshot.Players[2].Short)
	assert.Equal(t, near(10, 2), snapshot.Players[2].Stake, "the stake shows the tiles it held")
	for _, player := range snapshot.Players {
		assert.False(t, player.Ready)
	}
	assert.Contains(t, l.Facts(), clash.Fact(clash.BetShort{
		Clash: snapshot.ID, Version: snapshot.Version - 1, Account: cleo, Count: 3, Held: 2, Stake: near(10, 2),
	}))
	assert.Contains(t, l.Facts(), clash.Fact(clash.Reopened{Clash: snapshot.ID, Version: snapshot.Version}))
	assert.Contains(t, l.Facts(), clash.Fact(clash.ReadyCleared{Clash: snapshot.ID, Version: snapshot.Version}))

	require.NoError(t, l.SetBet(cleo, clash.Bet{Epicentre: 10, Count: 2}, "earth-2", near(10, 2), rules(t)))
	ready(t, l, ada, bob, cleo, dan)
	require.NoError(t, l.Lock(ada))
	assert.Len(t, l.Unheld(), 3, "a new round locks every bet again")
	lockAll(t, l)
	assert.Equal(t, clash.PhaseLocked, l.Snapshot().Phase)
}

type equator map[clash.TileID]clash.Vec3

func (e equator) Position(tile clash.TileID) (clash.Vec3, bool) {
	at, ok := e[tile]
	return at, ok
}

func onTheEquator(last clash.TileID) equator {
	placed := equator{}
	for tile := clash.TileID(1); tile <= last; tile++ {
		angle := float64(tile) * 0.01
		placed[tile] = clash.Vec3{X: math.Cos(angle), Y: math.Sin(angle)}
	}
	return placed
}

func played(t *testing.T) *clash.Clash {
	t.Helper()
	l := full(t)
	require.NoError(t, l.Lock(ada))
	lockAll(t, l)
	require.NoError(t, l.Start())
	return clash.ClashOf(l.Snapshot())
}

func TestTheWinnersTakeTheLosersBetsByBetSize(t *testing.T) {
	l := played(t)

	require.NoError(t, l.Plan([]clash.Country{"fr", "de"}, onTheEquator(200)))

	locks, awards, winner := l.Transfer()
	assert.Len(t, locks, 3, "ada's, cleo's and dan's")
	assert.Equal(t, clash.Country("fr"), winner)
	assert.Equal(t, []clash.Award{{Account: ada, Tiles: []clash.TileID{20, 12, 11, 10}}}, awards,
		"bob bet nothing, so ada takes all four, the nearest its epicentre 77 first")
	require.NoError(t, l.Finish(now))
	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseFinished, snapshot.Phase)
	assert.Empty(t, l.Holding())
	assert.Equal(t, []clash.Fact{clash.Settling{
		Clash: snapshot.ID, Version: snapshot.Version - 1, Ranking: []clash.Country{"fr", "de"},
	}, clash.Finished{
		Clash: snapshot.ID, Version: snapshot.Version, Ranking: []clash.Country{"fr", "de"},
		Outcomes: []clash.Outcome{{Account: ada, Won: 4}, {Account: bob}, {Account: cleo, Lost: 3}, {Account: dan, Lost: 1}},
		Gifts:    []clash.Gift{{From: cleo, To: ada, Tiles: 3}, {From: dan, To: ada, Tiles: 1}},
	}}, l.Facts())
}

func TestTheWinnersSplitByTheirBets(t *testing.T) {
	l := played(t)

	require.NoError(t, l.Plan([]clash.Country{"de", "fr"}, onTheEquator(200)))

	_, awards, winner := l.Transfer()
	assert.Equal(t, clash.Country("de"), winner)
	require.Len(t, awards, 2)
	assert.Equal(t, cleo, awards[0].Account)
	assert.Len(t, awards[0].Tiles, 75, "cleo bet 3 of the 4 tiles de bet")
	assert.Equal(t, []clash.TileID{77, 78, 79}, awards[0].Tiles[:3], "the nearest its epicentre 10 first")
	assert.Equal(t, dan, awards[1].Account)
	assert.Len(t, awards[1].Tiles, 25)
	assert.Equal(t, []clash.Gift{{From: ada, To: cleo, Tiles: 75}, {From: ada, To: dan, Tiles: 25}}, l.Snapshot().Gifts)
}

func TestAWinningTeamThatBetNothingSplitsEqually(t *testing.T) {
	l := full(t)
	require.NoError(t, l.SetBet(ada, clash.Bet{}, "earth-2", []clash.TileID{}, rules(t)))
	ready(t, l, ada, bob, cleo, dan)
	require.NoError(t, l.Lock(ada))
	lockAll(t, l)
	require.NoError(t, l.Start())

	require.NoError(t, l.Plan([]clash.Country{"fr", "de"}, onTheEquator(200)))

	_, awards, _ := l.Transfer()
	require.Len(t, awards, 2)
	assert.Len(t, awards[0].Tiles, 2)
	assert.Len(t, awards[1].Tiles, 2)
}

func TestARankingThatDoesNotNameTheCountriesIsRefused(t *testing.T) {
	for name, ranking := range map[string][]clash.Country{
		"one":     {"fr"},
		"other":   {"fr", "it"},
		"twice":   {"fr", "fr"},
		"another": {"fr", "de", "it"},
	} {
		require.ErrorIs(t, played(t).Plan(ranking, onTheEquator(200)), clash.ErrRanking, name)
	}
}

func TestACancelStopsTheMatchAndGivesEveryLockBack(t *testing.T) {
	l := played(t)

	require.NoError(t, l.Cancel(clash.MatchLost, now))

	assert.Equal(t, clash.PhaseCancelling, l.Snapshot().Phase)
	assert.True(t, l.Snapshot().StopMatch, "its match may fly on")
	require.NoError(t, l.Cancel(clash.OperatorCalled, now), "a cancel told twice changes nothing")
	for _, held := range l.Holding() {
		assert.False(t, l.Release(now))
		l.Free(held.Lock)
	}
	assert.False(t, l.Release(now), "the match is not stopped yet")
	l.MatchStopped()
	require.True(t, l.Release(now))
	snapshot := l.Snapshot()
	assert.Equal(t, clash.PhaseCancelled, snapshot.Phase)
	assert.Equal(t, clash.MatchLost, snapshot.Cancel)
	assert.Contains(t, l.Facts(), clash.Fact(clash.Cancelled{Clash: snapshot.ID, Version: snapshot.Version, Reason: clash.MatchLost}))
}

func TestASettlingOrFinishedClashCannotBeCancelled(t *testing.T) {
	l := played(t)
	require.NoError(t, l.Plan([]clash.Country{"fr", "de"}, onTheEquator(200)))
	require.ErrorIs(t, l.Cancel(clash.OperatorCalled, now), clash.ErrSettling)
	require.NoError(t, l.Finish(now))
	require.ErrorIs(t, l.Cancel(clash.OperatorCalled, now), clash.ErrOver)
}

func TestAnOpenClashCancelsAtOnce(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Cancel(clash.OperatorCalled, now))
	assert.Equal(t, clash.PhaseCancelled, l.Snapshot().Phase)
	assert.True(t, l.Snapshot().Phase.Over())
}

func TestAClashPlaysTheGameItsOrganiserPicked(t *testing.T) {
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GameLoop, 2, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	assert.Equal(t, clash.GameLoop, l.Snapshot().Game)
	opened, ok := l.Facts()[0].(clash.Opened)
	require.True(t, ok)
	assert.Equal(t, clash.GameLoop, opened.Clash.Game, "joiners see the game before they bet")

	planeOnly := rules(t).Snapshot()
	planeOnly.Games = []clash.Game{clash.GamePlane}
	kept, err := clash.RulesOf(planeOnly)
	require.NoError(t, err)
	_, err = clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GameLoop, 2, clash.OpeningBet{}, nil, kept, now)
	require.ErrorIs(t, err, clash.ErrGameRefused)
}

func TestTheOrganiserChangesTheGameAndTeamSizeWhileOpenAndEveryReadyMarkClears(t *testing.T) {
	l := full(t)

	require.NoError(t, l.Change(ada, clash.GameLoop, 3, rules(t)))

	snapshot := l.Snapshot()
	assert.Equal(t, clash.GameLoop, snapshot.Game)
	assert.Equal(t, uint32(3), snapshot.TeamSize)
	for _, player := range snapshot.Players {
		assert.False(t, player.Ready, player.Account)
	}
	assert.Equal(t, []clash.Fact{
		clash.Changed{
			Clash: snapshot.ID, Version: snapshot.Version, Game: clash.GameLoop, TeamSize: 3,
			WasGame: clash.GamePlane, WasTeamSize: 2,
		},
		clash.ReadyCleared{Clash: snapshot.ID, Version: snapshot.Version},
	}, l.Facts())
}

func TestAChangeToTheSameSettingsTellsNothing(t *testing.T) {
	l := full(t)

	require.NoError(t, l.Change(ada, clash.GamePlane, 2, rules(t)))

	assert.Empty(t, l.Facts())
	for _, player := range l.Snapshot().Players {
		assert.True(t, player.Ready, player.Account)
	}
}

func TestAChangeIsTheOrganisersAndKeepsToTheRules(t *testing.T) {
	l := full(t)
	only, err := clash.RulesOf(clash.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, Games: []clash.Game{clash.GamePlane},
	})
	require.NoError(t, err)

	require.ErrorIs(t, l.Change(bob, clash.GameLoop, 2, rules(t)), clash.ErrNotOrganiser)
	require.ErrorIs(t, l.Change(ada, clash.GameLoop, 2, only), clash.ErrGameRefused)
	require.ErrorIs(t, l.Change(ada, clash.GameFlag, 2, only), clash.ErrGameRefused)
	require.ErrorIs(t, l.Change(ada, clash.GamePlane, 0, rules(t)), clash.ErrTeamSize)
	require.ErrorIs(t, l.Change(ada, clash.GamePlane, 6, rules(t)), clash.ErrTeamSize)
	assert.Empty(t, l.Facts())
}

func TestATeamSizeBelowTheSeatsTakenIsRefused(t *testing.T) {
	l := full(t)

	err := l.Change(ada, clash.GamePlane, 1, rules(t))

	require.ErrorIs(t, err, clash.ErrSeatsTaken)
	require.ErrorIs(t, err, clash.ErrTeamSize)
	assert.Equal(t, uint32(2), l.Snapshot().TeamSize)
	require.NoError(t, l.Kick(ada, bob))
	require.NoError(t, l.Kick(ada, dan))
	require.NoError(t, l.Change(ada, clash.GamePlane, 1, rules(t)))
	assert.Equal(t, uint32(1), l.Snapshot().TeamSize)
}

func TestNothingChangesOnceTheClashLocks(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))

	require.ErrorIs(t, l.Change(ada, clash.GameLoop, 2, rules(t)), clash.ErrNotOpen)
	lockAll(t, l)
	require.ErrorIs(t, l.Change(ada, clash.GameLoop, 2, rules(t)), clash.ErrNotOpen)
	assert.Equal(t, clash.GamePlane, l.Snapshot().Game)
}

func TestAChangeToFlagChaseAndBackClearsTheReadyMarks(t *testing.T) {
	l := full(t)

	require.NoError(t, l.Change(ada, clash.GameFlag, 2, rules(t)))
	require.NoError(t, l.Change(ada, clash.GamePlane, 2, rules(t)))

	snapshot := l.Snapshot()
	assert.Equal(t, clash.GamePlane, snapshot.Game)
	for _, player := range snapshot.Players {
		assert.False(t, player.Ready, player.Account)
	}
	assert.Equal(t, []clash.Fact{
		clash.Changed{
			Clash: snapshot.ID, Version: snapshot.Version - 1, Game: clash.GameFlag, TeamSize: 2,
			WasGame: clash.GamePlane, WasTeamSize: 2,
		},
		clash.ReadyCleared{Clash: snapshot.ID, Version: snapshot.Version - 1},
		clash.Changed{
			Clash: snapshot.ID, Version: snapshot.Version, Game: clash.GamePlane, TeamSize: 2,
			WasGame: clash.GameFlag, WasTeamSize: 2,
		},
	}, l.Facts())
}
