package lobby_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

var (
	ada  = lobby.AccountID{15: 1}
	bob  = lobby.AccountID{15: 2}
	cleo = lobby.AccountID{15: 3}
	dan  = lobby.AccountID{15: 4}
	eve  = lobby.AccountID{15: 5}
	now  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ohio = lobby.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: 250, Centre: 77}
)

func rules(t *testing.T) lobby.Rules {
	t.Helper()
	kept, err := lobby.RulesOf(lobby.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
	})
	require.NoError(t, err)
	return kept
}

func opened(t *testing.T, teamSize uint32) *lobby.Lobby {
	t.Helper()
	l, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, teamSize, 100, rules(t), now)
	require.NoError(t, err)
	return lobby.LobbyOf(l.Snapshot())
}

func ready(t *testing.T, l *lobby.Lobby, players ...lobby.AccountID) {
	t.Helper()
	for _, player := range players {
		require.NoError(t, l.MarkReady(player))
	}
}

// A lobby of fr (ada, bob) against de (cleo, dan), every bet set, every player ready.
func full(t *testing.T) *lobby.Lobby {
	t.Helper()
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "fr", rules(t)))
	require.NoError(t, l.Join(cleo, "de", rules(t)))
	require.NoError(t, l.Join(dan, "de", rules(t)))
	require.NoError(t, l.SetBet(bob, lobby.Bet{Epicentre: 3, Count: 0}, "earth-2", rules(t)))
	require.NoError(t, l.SetBet(cleo, lobby.Bet{Epicentre: 10, Count: 3}, "earth-2", rules(t)))
	require.NoError(t, l.SetBet(dan, lobby.Bet{Epicentre: 20, Count: 1}, "earth-2", rules(t)))
	ready(t, l, ada, bob, cleo, dan)
	return lobby.LobbyOf(l.Snapshot())
}

func TestTheOrganiserBetsAroundTheRegionsCentre(t *testing.T) {
	l, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 2, 100, rules(t), now)
	require.NoError(t, err)

	snapshot := l.Snapshot()
	assert.Equal(t, lobby.PhaseOpen, snapshot.Phase)
	assert.Equal(t, []lobby.Player{{Account: ada, Country: "fr", Bet: lobby.Bet{Epicentre: 77, Count: 100}}}, snapshot.Players)
	assert.Equal(t, []lobby.Fact{lobby.Opened{Lobby: snapshot}}, l.Facts())
}

func TestAnOrganiserNeedsMoreThanTheRegionShare(t *testing.T) {
	for name, region := range map[string]lobby.Region{
		"half":      {Board: "earth-2", Province: 1, Tiles: 400, Held: 200, Centre: 1},
		"too small": {Board: "earth-2", Province: 1, Tiles: 199, Held: 199, Centre: 1},
	} {
		_, err := lobby.Open(lobby.NewID(), ada, "fr", region, 2, 0, rules(t), now)
		require.ErrorIs(t, err, lobby.ErrRegion, name)
	}
}

func TestAnOpeningOutsideTheRulesIsRefused(t *testing.T) {
	_, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 6, 0, rules(t), now)
	require.ErrorIs(t, err, lobby.ErrTeamSize)
	_, err = lobby.Open(lobby.NewID(), ada, "fr", ohio, 0, 0, rules(t), now)
	require.ErrorIs(t, err, lobby.ErrTeamSize)
	_, err = lobby.Open(lobby.NewID(), ada, "fr", ohio, 2, 1001, rules(t), now)
	require.ErrorIs(t, err, lobby.ErrInvalidBet)
	_, err = lobby.Open(lobby.NewID(), ada, "", ohio, 2, 0, rules(t), now)
	require.ErrorIs(t, err, lobby.ErrNoFlag)
}

func TestAJoinClearsEveryReadyMark(t *testing.T) {
	l := opened(t, 2)
	ready(t, l, ada)
	l = lobby.LobbyOf(l.Snapshot())

	require.NoError(t, l.Join(bob, "de", rules(t)))

	snapshot := l.Snapshot()
	assert.False(t, snapshot.Players[0].Ready)
	assert.Equal(t, []lobby.Fact{
		lobby.Joined{Lobby: snapshot.ID, Version: snapshot.Version, Account: bob, Country: "de"},
		lobby.ReadyCleared{Lobby: snapshot.ID, Version: snapshot.Version},
	}, l.Facts())
}

func TestAJoinTwiceChangesNothing(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	version := l.Snapshot().Version
	require.NoError(t, l.Join(bob, "de", rules(t)))
	assert.Equal(t, version, l.Snapshot().Version)
}

func TestEachCountryHasTheTeamSize(t *testing.T) {
	l := opened(t, 1)
	require.ErrorIs(t, l.Join(bob, "fr", rules(t)), lobby.ErrCountryFull)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	require.NoError(t, l.Join(cleo, "it", rules(t)))
	require.ErrorIs(t, l.Join(dan, "es", rules(t)), lobby.ErrTooManyCountries)
}

func TestAPlayerWithNoFlagCannotJoin(t *testing.T) {
	require.ErrorIs(t, opened(t, 2).Join(bob, "", rules(t)), lobby.ErrNoFlag)
}

func TestAKickedPlayerNeverComesBack(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	require.ErrorIs(t, l.Kick(bob, ada), lobby.ErrNotOrganiser)
	require.ErrorIs(t, l.Kick(ada, ada), lobby.ErrOrganiserStays)

	require.NoError(t, l.Kick(ada, bob))

	require.ErrorIs(t, l.Join(bob, "de", rules(t)), lobby.ErrKicked)
	assert.Len(t, l.Snapshot().Players, 1)
	require.ErrorIs(t, l.Kick(ada, cleo), lobby.ErrNotSeated)
}

func TestTheOrganiserLeavingCancelsTheLobby(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	require.NoError(t, l.Leave(bob, now))
	assert.Len(t, l.Snapshot().Players, 1)
	l = lobby.LobbyOf(l.Snapshot())

	require.NoError(t, l.Leave(ada, now))

	snapshot := l.Snapshot()
	assert.Equal(t, lobby.PhaseCancelled, snapshot.Phase)
	assert.Equal(t, lobby.OrganiserLeft, snapshot.Cancel)
	assert.Equal(t, []lobby.Fact{
		lobby.Left{Lobby: snapshot.ID, Version: snapshot.Version - 1, Account: ada, Reason: lobby.LeftByChoice},
		lobby.BattleCancelled{Lobby: snapshot.ID, Version: snapshot.Version, Reason: lobby.OrganiserLeft},
	}, l.Facts())
}

func TestABetChangeClearsEveryReadyMarkAndTheShortMark(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	ready(t, l, ada, bob)
	l = lobby.LobbyOf(l.Snapshot())

	require.NoError(t, l.SetBet(bob, lobby.Bet{Epicentre: 9, Count: 40}, "earth-2", rules(t)))

	snapshot := l.Snapshot()
	assert.Equal(t, lobby.Player{Account: bob, Country: "de", Bet: lobby.Bet{Epicentre: 9, Count: 40}}, snapshot.Players[1])
	assert.False(t, snapshot.Players[0].Ready)
	assert.Equal(t, []lobby.Fact{
		lobby.BetChanged{Lobby: snapshot.ID, Version: snapshot.Version, Account: bob, Bet: lobby.Bet{Epicentre: 9, Count: 40}},
		lobby.ReadyCleared{Lobby: snapshot.ID, Version: snapshot.Version},
	}, l.Facts())
}

func TestABetStaysInTheRules(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	require.ErrorIs(t, l.SetBet(bob, lobby.Bet{Epicentre: 9, Count: 1001}, "earth-2", rules(t)), lobby.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(bob, lobby.Bet{Count: 4}, "earth-2", rules(t)), lobby.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(bob, lobby.Bet{Epicentre: 9, Count: 4}, "earth-1", rules(t)), lobby.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(bob, lobby.Bet{Epicentre: 9, Count: 4}, "", rules(t)), lobby.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(ada, lobby.Bet{Epicentre: 9, Count: 4}, "earth-2", rules(t)), lobby.ErrInvalidBet)
	require.ErrorIs(t, l.SetBet(cleo, lobby.Bet{Epicentre: 9, Count: 4}, "earth-2", rules(t)), lobby.ErrNotSeated)
	require.NoError(t, l.SetBet(bob, lobby.Bet{}, "earth-2", rules(t)))

	require.NoError(t, l.SetBet(ada, lobby.Bet{Count: 4}, "earth-2", rules(t)))
	assert.Equal(t, lobby.Bet{Epicentre: 77, Count: 4}, l.Snapshot().Players[0].Bet)
}

func TestOnlyAFullReadyLobbyLocks(t *testing.T) {
	l := opened(t, 2)
	ready(t, l, ada)
	require.ErrorIs(t, l.Lock(ada), lobby.ErrTooFewCountries)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	ready(t, l, ada, bob)
	require.ErrorIs(t, l.Lock(ada), lobby.ErrUnevenTeams)
	require.NoError(t, l.Join(cleo, "de", rules(t)))
	require.NoError(t, l.Join(dan, "fr", rules(t)))
	ready(t, l, ada, bob, cleo)
	require.ErrorIs(t, l.Lock(ada), lobby.ErrNotReady)
	ready(t, l, dan)
	require.ErrorIs(t, l.Lock(bob), lobby.ErrNotOrganiser)

	require.NoError(t, l.Lock(ada))

	assert.Equal(t, lobby.PhaseLocking, l.Snapshot().Phase)
	require.ErrorIs(t, l.Join(eve, "de", rules(t)), lobby.ErrNotOpen)
	require.ErrorIs(t, l.Leave(bob, now), lobby.ErrNotOpen)
	require.ErrorIs(t, l.SetBet(bob, lobby.Bet{}, "earth-2", rules(t)), lobby.ErrNotOpen)
}

func lockAll(t *testing.T, l *lobby.Lobby) {
	t.Helper()
	for _, player := range l.Unheld() {
		tiles := make([]lobby.TileID, player.Bet.Count)
		for i := range tiles {
			tiles[i] = player.Bet.Epicentre + lobby.TileID(i)
		}
		lock := lobby.NewLockID()
		require.NoError(t, l.Hold(player.Account, lock, tiles))
		require.NoError(t, l.Confirm(lock, now, rules(t)))
	}
}

func TestEveryBetLockedStartsTheBattleAfterTheDelay(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))
	assert.Len(t, l.Unheld(), 3, "bob's bet of 0 needs no lock")

	lockAll(t, l)

	snapshot := l.Snapshot()
	assert.Equal(t, lobby.PhaseLocked, snapshot.Phase)
	assert.Equal(t, now.Add(5*time.Second), *snapshot.StartsAt)
	assert.Contains(t, l.Facts(), lobby.Fact(lobby.LockingDone{Lobby: snapshot.ID, Version: snapshot.Version, StartsAt: now.Add(5 * time.Second)}))
	assert.False(t, l.Due(now.Add(4*time.Second)))
	assert.True(t, l.Due(now.Add(5*time.Second)))
	require.NoError(t, l.Start())
	assert.Equal(t, lobby.PhasePlaying, l.Snapshot().Phase)
}

func TestALobbyOfZeroBetsLocksAtOnce(t *testing.T) {
	l := opened(t, 1)
	require.NoError(t, l.SetBet(ada, lobby.Bet{}, "earth-2", rules(t)))
	require.NoError(t, l.Join(bob, "de", rules(t)))
	ready(t, l, ada, bob)
	require.NoError(t, l.Lock(ada))

	assert.True(t, l.Seal(now, rules(t)))
	assert.Equal(t, lobby.PhaseLocked, l.Snapshot().Phase)
}

func TestAShortBetGivesTheLocksBackAndOpensTheLobbyAgain(t *testing.T) {
	l := full(t)
	require.NoError(t, l.Lock(ada))
	first := lobby.NewLockID()
	require.NoError(t, l.Hold(ada, first, make([]lobby.TileID, 100)))
	require.NoError(t, l.Confirm(first, now, rules(t)))
	l = lobby.LobbyOf(l.Snapshot())

	require.NoError(t, l.FallShort(cleo, 2))

	assert.Equal(t, lobby.PhaseReopening, l.Snapshot().Phase)
	assert.False(t, l.Release(now), "ada's lock is still held")
	held := l.Holding()
	require.Len(t, held, 1)
	l.Free(held[0].Lock)
	require.True(t, l.Release(now))

	snapshot := l.Snapshot()
	assert.Equal(t, lobby.PhaseOpen, snapshot.Phase)
	assert.True(t, snapshot.Players[2].Short)
	for _, player := range snapshot.Players {
		assert.False(t, player.Ready)
	}
	assert.Contains(t, l.Facts(), lobby.Fact(lobby.BetShort{
		Lobby: snapshot.ID, Version: snapshot.Version - 1, Account: cleo, Count: 3, Held: 2,
	}))
	assert.Contains(t, l.Facts(), lobby.Fact(lobby.Reopened{Lobby: snapshot.ID, Version: snapshot.Version}))
	assert.Contains(t, l.Facts(), lobby.Fact(lobby.ReadyCleared{Lobby: snapshot.ID, Version: snapshot.Version}))

	require.NoError(t, l.SetBet(cleo, lobby.Bet{Epicentre: 10, Count: 2}, "earth-2", rules(t)))
	ready(t, l, ada, bob, cleo, dan)
	require.NoError(t, l.Lock(ada))
	assert.Len(t, l.Unheld(), 3, "a new round locks every bet again")
	lockAll(t, l)
	assert.Equal(t, lobby.PhaseLocked, l.Snapshot().Phase)
}

type equator map[lobby.TileID]lobby.Vec3

func (e equator) Position(tile lobby.TileID) (lobby.Vec3, bool) {
	at, ok := e[tile]
	return at, ok
}

func onTheEquator(last lobby.TileID) equator {
	placed := equator{}
	for tile := lobby.TileID(1); tile <= last; tile++ {
		angle := float64(tile) * 0.01
		placed[tile] = lobby.Vec3{X: math.Cos(angle), Y: math.Sin(angle)}
	}
	return placed
}

func played(t *testing.T) *lobby.Lobby {
	t.Helper()
	l := full(t)
	require.NoError(t, l.Lock(ada))
	lockAll(t, l)
	require.NoError(t, l.Start())
	return lobby.LobbyOf(l.Snapshot())
}

func TestTheWinnersTakeTheLosersBetsByBetSize(t *testing.T) {
	l := played(t)

	require.NoError(t, l.Plan([]lobby.Country{"fr", "de"}, onTheEquator(200)))

	locks, awards, winner := l.Transfer()
	assert.Len(t, locks, 3, "ada's, cleo's and dan's")
	assert.Equal(t, lobby.Country("fr"), winner)
	assert.Equal(t, []lobby.Award{{Account: ada, Tiles: []lobby.TileID{20, 12, 11, 10}}}, awards,
		"bob bet nothing, so ada takes all four, the nearest its epicentre 77 first")
	require.NoError(t, l.Finish(now))
	snapshot := l.Snapshot()
	assert.Equal(t, lobby.PhaseFinished, snapshot.Phase)
	assert.Empty(t, l.Holding())
	assert.Equal(t, []lobby.Fact{lobby.Settling{
		Lobby: snapshot.ID, Version: snapshot.Version - 1, Ranking: []lobby.Country{"fr", "de"},
	}, lobby.BattleFinished{
		Lobby: snapshot.ID, Version: snapshot.Version, Ranking: []lobby.Country{"fr", "de"},
		Outcomes: []lobby.Outcome{{Account: ada, Won: 4}, {Account: bob}, {Account: cleo, Lost: 3}, {Account: dan, Lost: 1}},
		Gifts:    []lobby.Gift{{From: cleo, To: ada, Tiles: 3}, {From: dan, To: ada, Tiles: 1}},
	}}, l.Facts())
}

func TestTheWinnersSplitByTheirBets(t *testing.T) {
	l := played(t)

	require.NoError(t, l.Plan([]lobby.Country{"de", "fr"}, onTheEquator(200)))

	_, awards, winner := l.Transfer()
	assert.Equal(t, lobby.Country("de"), winner)
	require.Len(t, awards, 2)
	assert.Equal(t, cleo, awards[0].Account)
	assert.Len(t, awards[0].Tiles, 75, "cleo bet 3 of the 4 tiles de bet")
	assert.Equal(t, []lobby.TileID{77, 78, 79}, awards[0].Tiles[:3], "the nearest its epicentre 10 first")
	assert.Equal(t, dan, awards[1].Account)
	assert.Len(t, awards[1].Tiles, 25)
	assert.Equal(t, []lobby.Gift{{From: ada, To: cleo, Tiles: 75}, {From: ada, To: dan, Tiles: 25}}, l.Snapshot().Gifts)
}

func TestAWinningTeamThatBetNothingSplitsEqually(t *testing.T) {
	l := full(t)
	require.NoError(t, l.SetBet(ada, lobby.Bet{}, "earth-2", rules(t)))
	ready(t, l, ada, bob, cleo, dan)
	require.NoError(t, l.Lock(ada))
	lockAll(t, l)
	require.NoError(t, l.Start())

	require.NoError(t, l.Plan([]lobby.Country{"fr", "de"}, onTheEquator(200)))

	_, awards, _ := l.Transfer()
	require.Len(t, awards, 2)
	assert.Len(t, awards[0].Tiles, 2)
	assert.Len(t, awards[1].Tiles, 2)
}

func TestARankingThatDoesNotNameTheCountriesIsRefused(t *testing.T) {
	for name, ranking := range map[string][]lobby.Country{
		"one":     {"fr"},
		"other":   {"fr", "it"},
		"twice":   {"fr", "fr"},
		"another": {"fr", "de", "it"},
	} {
		require.ErrorIs(t, played(t).Plan(ranking, onTheEquator(200)), lobby.ErrRanking, name)
	}
}

func TestACancelGivesEveryLockBack(t *testing.T) {
	l := played(t)

	require.NoError(t, l.Cancel(lobby.MatchLost, now))

	assert.Equal(t, lobby.PhaseCancelling, l.Snapshot().Phase)
	require.NoError(t, l.Cancel(lobby.OperatorCalled, now), "a cancel told twice changes nothing")
	for _, held := range l.Holding() {
		assert.False(t, l.Release(now))
		l.Free(held.Lock)
	}
	require.True(t, l.Release(now))
	snapshot := l.Snapshot()
	assert.Equal(t, lobby.PhaseCancelled, snapshot.Phase)
	assert.Equal(t, lobby.MatchLost, snapshot.Cancel)
	assert.Contains(t, l.Facts(), lobby.Fact(lobby.BattleCancelled{Lobby: snapshot.ID, Version: snapshot.Version, Reason: lobby.MatchLost}))
}

func TestASettlingOrFinishedBattleCannotBeCancelled(t *testing.T) {
	l := played(t)
	require.NoError(t, l.Plan([]lobby.Country{"fr", "de"}, onTheEquator(200)))
	require.ErrorIs(t, l.Cancel(lobby.OperatorCalled, now), lobby.ErrSettling)
	require.NoError(t, l.Finish(now))
	require.ErrorIs(t, l.Cancel(lobby.OperatorCalled, now), lobby.ErrOver)
}

func TestAnOpenLobbyCancelsAtOnce(t *testing.T) {
	l := opened(t, 2)
	require.NoError(t, l.Cancel(lobby.OperatorCalled, now))
	assert.Equal(t, lobby.PhaseCancelled, l.Snapshot().Phase)
	assert.True(t, l.Snapshot().Phase.Over())
}
