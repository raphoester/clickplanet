package missions_test

import (
	"fmt"
	"iter"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	ada = missions.AccountID{15: 1}
	bob = missions.AccountID{15: 2}
)

var world = missions.World{
	Territories: []missions.Territory{
		{Flag: "dz", Tiles: 90_000, Grounds: []missions.Holding{{Country: "br", Tiles: 4_000}, {Country: "fr", Tiles: 299}}},
		{Flag: "pw", Tiles: 70_000},
		{Flag: "us", Tiles: 1_000},
		{Flag: "fr", Tiles: 999},
	},
	CountrySizes: []missions.Holding{
		{Country: "br", Tiles: 9_000}, {Country: "fr", Tiles: 3_000}, {Country: "is", Tiles: 2_999}, {Country: "va", Tiles: 1},
	},
}

var (
	takeKinds = []missions.Kind{missions.KindTakeFor, missions.KindTakeFrom, missions.KindTakeIn}
	featKinds = []missions.Kind{
		missions.KindTakeFromIn, missions.KindCatchBoxes, missions.KindAnswerQuizzes, missions.KindBombIn,
		missions.KindShieldTiles, missions.KindFortifyTiles,
	}
)

// Every kind open but the ones kept, so the draw is one of them.
func but(kept ...missions.Kind) []missions.Kind {
	var open []missions.Kind
	for _, kind := range missions.TestingKinds() {
		if !slices.Contains(kept, kind) {
			open = append(open, kind)
		}
	}
	return open
}

func within(t *testing.T, goal, least, most uint32, msg any) {
	t.Helper()

	between(t, goal, least, most, msg)
	assert.Zero(t, goal%10, "%v: a goal is a round number", msg)
}

func between(t *testing.T, goal, least, most uint32, msg any) {
	t.Helper()

	assert.GreaterOrEqual(t, goal, least, msg)
	assert.LessOrEqual(t, goal, most, msg)
}

type drawn struct {
	flag   string
	number int
	order  missions.Order
}

func (d drawn) String() string { return fmt.Sprintf("%s, mission %d", d.flag, d.number) }

// The missions of four players of four flags, count each, from the test world, with the kinds open.
func draws(count int, w missions.World, open []missions.Kind) iter.Seq[drawn] {
	return func(yield func(drawn) bool) {
		for n, flag := range []string{"fr", "br", "is", "dz"} {
			for number := 1; number <= count; number++ {
				mission := missions.Draw(missions.AccountID{15: byte(n + 1)}, number, flag, w, open).Snapshot()
				if !yield(drawn{flag: flag, number: number, order: mission.Order}) {
					return
				}
			}
		}
	}
}

func TestTheBankIsTwoToFourBanksForTheFlag(t *testing.T) {
	goals := cpcolls.NewSet[uint32]()
	for d := range draws(30, world, but(missions.KindTakeFor)) {
		order, ok := d.order.(missions.TakeFor)
		require.True(t, ok, "%s: %T", d, d.order)
		assert.Equal(t, d.flag, order.Flag, d)
		within(t, order.Goal, 120, 240, d)
		goals.Add(order.Goal)
	}

	assert.Greater(t, goals.Len(), 1, "the goal changes with the mission")
}

func TestARivalHoldsAThousandTiles(t *testing.T) {
	for d := range draws(30, world, but(missions.KindTakeFrom)) {
		order, ok := d.order.(missions.TakeFrom)
		require.True(t, ok, "%s: %T", d, d.order)
		assert.Contains(t, []string{"dz", "pw", "us"}, order.Flag, "%s: no rival under 1,000 tiles", d)
		assert.NotEqual(t, d.flag, order.Flag, d)
		within(t, order.Goal, 80, 160, d)
	}
}

func TestTheRivalIsDrawnByTheGroundItHolds(t *testing.T) {
	shares := missions.World{Territories: []missions.Territory{
		{Flag: "dz", Tiles: 60_000}, {Flag: "pw", Tiles: 30_000}, {Flag: "us", Tiles: 10_000},
	}}
	const count = 1_000

	drawn := map[string]int{}
	for number := 1; number <= count; number++ {
		order, ok := missions.Draw(ada, number, "fr", shares, but(missions.KindTakeFrom)).Snapshot().Order.(missions.TakeFrom)
		require.True(t, ok, "mission %d", number)
		drawn[order.Flag]++
	}

	assert.InDelta(t, 0.6, float64(drawn["dz"])/count, 0.05, "the leader, drawn %d of %d", drawn["dz"], count)
	assert.InDelta(t, 0.3, float64(drawn["pw"])/count, 0.05, "the runner-up, drawn %d of %d", drawn["pw"], count)
	assert.InDelta(t, 0.1, float64(drawn["us"])/count, 0.05, "the smallest, drawn %d of %d", drawn["us"], count)
}

func TestWithNoRivalBigEnoughNoMissionTakesFromOne(t *testing.T) {
	empty := missions.World{Territories: []missions.Territory{{Flag: "de", Tiles: 999}}}

	for d := range draws(30, empty, featKinds) {
		order, ok := d.order.(missions.TakeFor)
		require.True(t, ok, "%s: %T: no rival, no ground", d, d.order)
		assert.Equal(t, d.flag, order.Flag, d)
		within(t, order.Goal, 120, 600, d)
	}
}

func TestAGroundIsBigAndNotTheFlags(t *testing.T) {
	for d := range draws(30, world, but(missions.KindTakeIn)) {
		order, ok := d.order.(missions.TakeIn)
		require.True(t, ok, "%s: %T", d, d.order)
		assert.Contains(t, []string{"br", "fr"}, order.Ground, "%s: no ground under 3,000 tiles", d)
		assert.NotEqual(t, d.flag, order.Ground, d)
		within(t, order.Goal, 300, 600, d)
	}
}

func TestAGroundTheFlagHoldsAllButAThousandTilesOfIsNoTarget(t *testing.T) {
	held := missions.World{
		Territories: []missions.Territory{
			{Flag: "fr", Tiles: 10_001, Grounds: []missions.Holding{{Country: "in", Tiles: 2_001}, {Country: "br", Tiles: 8_000}}},
		},
		CountrySizes: []missions.Holding{{Country: "in", Tiles: 3_000}, {Country: "br", Tiles: 9_000}},
	}

	grounds := map[string]*cpcolls.Set[string]{"fr": cpcolls.NewSet[string](), "de": cpcolls.NewSet[string]()}
	for flag, targets := range grounds {
		for number := 1; number <= 60; number++ {
			if order, ok := missions.Draw(ada, number, flag, held, but(missions.KindTakeIn)).Snapshot().Order.(missions.TakeIn); ok {
				targets.Add(order.Ground)
			}
		}
	}

	assert.Equal(t, cpcolls.NewSet("br"), grounds["fr"], "999 tiles of India are not France's, 1,000 of Brazil are")
	assert.Equal(t, cpcolls.NewSet("br", "in"), grounds["de"], "Germany holds none of either")
}

func TestTheFloorsAreAsMuchGroundOnAnyBoard(t *testing.T) {
	fixture, err := cpboards.ScaleOf(cpboards.Fixture)
	require.NoError(t, err)
	small := missions.World{
		Territories: []missions.Territory{
			{Flag: "de", Tiles: 11, Grounds: []missions.Holding{{Country: "pl", Tiles: 3}}},
			{Flag: "it", Tiles: 10},
		},
		CountrySizes: []missions.Holding{{Country: "br", Tiles: 32}, {Country: "is", Tiles: 31}},
		Scale:        fixture,
	}

	assert.Equal(t, []missions.Holding{{Country: "de", Tiles: 11}}, small.RivalsOf("fr"), "11 tiles of the fixture are a rival")
	assert.Equal(t, []missions.Ground{{Country: "br", Open: 32}}, small.GroundsOf("fr"), "32 tiles are a ground")

	earth1 := small
	earth1.Scale = cpboards.Earth1()
	assert.Empty(t, earth1.RivalsOf("fr"), "on earth-1 a rival holds 1,000")
	assert.Empty(t, earth1.GroundsOf("fr"))
}

func TestTwoMissionsInThreeTakeTiles(t *testing.T) {
	takes, count := 0, 0
	for d := range draws(1_000, world, nil) {
		count++
		if slices.Contains(takeKinds, missions.MissionOrderKind(d.order)) {
			takes++
		}
	}

	assert.InDelta(t, 2.0/3, float64(takes)/float64(count), 0.03, "%d of %d", takes, count)
}

func TestAFeatIsOfItsKindsSpan(t *testing.T) {
	kinds := cpcolls.NewSet[string]()
	for d := range draws(200, world, takeKinds) {
		switch order := d.order.(type) {
		case missions.TakeFromIn:
			assert.Equal(t, missions.TakeFromIn{Flag: "dz", Ground: "br", Goal: order.Goal}, order, "%s: dz holds 300 tiles in br alone", d)
			within(t, order.Goal, 40, 80, d)
		case missions.CatchBoxes:
			between(t, order.Goal, 3, 6, d)
		case missions.AnswerQuizzes:
			between(t, order.Goal, 2, 4, d)
		case missions.BombIn:
			assert.Contains(t, []string{"br", "fr"}, order.Ground, "%s: a big ground", d)
			assert.NotEqual(t, d.flag, order.Ground, d)
			between(t, order.Goal, 1, 2, d)
		case missions.ShieldTiles:
			assert.Equal(t, uint32(10), order.Shields, d)
			between(t, order.Goal, 1, 3, d)
		case missions.FortifyTiles:
			within(t, order.Goal, 20, 60, d)
		default:
			assert.Failf(t, "with every take open, a feat", "%s: %T", d, d.order)
		}
		if raid, ok := d.order.(missions.TakeFromIn); ok {
			assert.NotEqual(t, d.flag, raid.Flag, d)
		}
		kinds.Add(fmt.Sprintf("%T", d.order))
	}

	assert.Equal(t, 6, kinds.Len(), "every kind of feat: %v", kinds)
}

func TestWithNothingToAimAtThereIsNoBombAndNoRaid(t *testing.T) {
	bare := missions.World{Territories: []missions.Territory{{Flag: "dz", Tiles: 9_000}}}

	for d := range draws(60, bare, takeKinds) {
		assert.NotContains(t, []string{"missions.BombIn", "missions.TakeFromIn"}, fmt.Sprintf("%T", d.order),
			"%s: no ground to bomb, no rival's ground to raid", d)
	}
}

func TestAMissionIsOfAKindNoneOpenIs(t *testing.T) {
	open := []missions.Kind{missions.KindTakeFor, missions.KindCatchBoxes, missions.KindFortifyTiles}

	for d := range draws(100, world, open) {
		assert.NotContains(t, open, missions.MissionOrderKind(d.order), d)
	}
}

func TestWithEveryKindOpenAMissionStillTakesTiles(t *testing.T) {
	for d := range draws(30, world, missions.TestingKinds()) {
		assert.Contains(t, takeKinds, missions.MissionOrderKind(d.order), d)
	}
}

func TestTheSameAccountAndNumberDrawTheSameMission(t *testing.T) {
	first, again := missions.Draw(ada, 7, "fr", world, nil), missions.Draw(ada, 7, "fr", world, nil)

	assert.Equal(t, first.Snapshot(), again.Snapshot())
}

func TestTwoPlayersOfAFlagDrawTheirOwnMissions(t *testing.T) {
	differ := 0
	for number := 1; number <= 30; number++ {
		if missions.Draw(ada, number, "fr", world, nil).Snapshot().Order != missions.Draw(bob, number, "fr", world, nil).Snapshot().Order {
			differ++
		}
	}

	assert.Greater(t, differ, 20, "of 30")
}

func TestEachMissionDrawnHasAnIDOfItsOwn(t *testing.T) {
	seen := cpcolls.NewSet[missions.MissionID]()
	for _, account := range []missions.AccountID{ada, bob} {
		for number := 1; number <= 10; number++ {
			id := missions.Draw(account, number, "fr", world, nil).Snapshot().ID
			assert.False(t, seen.Contains(id), "%s, mission %d", account, number)
			seen.Add(id)
		}
	}
}

func TestAMissionWithNoOrderIsRefused(t *testing.T) {
	_, err := missions.MissionOf(missions.MissionSnapshot{ID: missions.MissionID{15: 1}})

	assert.ErrorIs(t, err, missions.ErrNoOrder)
}
