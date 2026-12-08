package flagmissions_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var monday = time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)

var world = flagmissions.World{
	Territories: []flagmissions.Territory{
		{Flag: "dz", Tiles: 60_000, Shields: 20_000},
		{Flag: "pw", Tiles: 30_000, Shields: 10_000},
		{Flag: "us", Tiles: 10_000, Shields: 5_000},
	},
	CountrySizes: []flagmissions.Holding{{Country: "br", Tiles: 12_000}, {Country: "in", Tiles: 4_000}, {Country: "is", Tiles: 2_999}},
}

// The season so far: Poland leads with 300 points, France has half of it, Germany a sixth, Spain under a fourteenth.
var standing = flagmissions.TestingStanding(map[string]uint32{"pl": 300, "fr": 150, "de": 50, "es": 21})

func dayOf(t *testing.T, snapshot flagmissions.DaySnapshot) flagmissions.Day {
	t.Helper()

	day, err := flagmissions.DayOf(snapshot)
	require.NoError(t, err)
	return day
}

func statusOf(t *testing.T, day flagmissions.Day) flagmissions.Status {
	t.Helper()

	status, ok := day.Status()
	require.True(t, ok, "the day has a mission")
	return status
}

func drawn(t *testing.T, count int, flag string, yesterday flagmissions.Day) []flagmissions.Status {
	t.Helper()

	statuses := make([]flagmissions.Status, 0, count)
	for n := range count {
		statuses = append(statuses, statusOf(t, flagmissions.Draw(days.TestingDayAt(monday.AddDate(0, 0, n)), flag, world, standing, yesterday, flagmissions.TestingSizing())))
	}
	return statuses
}

func TestADayHasOneMissionOfEitherKind(t *testing.T) {
	kinds := cpcolls.NewSet[string]()
	for _, status := range drawn(t, 60, "fr", flagmissions.Day{}) {
		kinds.Add(fmt.Sprintf("%T", status.Mission.Order))
	}

	assert.Equal(t, cpcolls.NewSet("flagmissions.TakeIn", "flagmissions.BreakShields"), kinds)
}

func TestTheLessTheFlagWonInTheSeasonBesideItsLeaderTheMoreItsMissionIsWorth(t *testing.T) {
	want := map[string]uint32{"pl": 3, "fr": 6, "de": 9, "es": 10, "it": 10}

	for flag, points := range want {
		for _, status := range drawn(t, 10, flag, flagmissions.Day{}) {
			assert.Equal(t, points, status.Mission.Points,
				"%s: 300 points lead, 150 is half of it, 50 a sixth, 21 under a fourteenth, none", flag)
		}
	}
}

func TestTheMapsBiggestFlagIsWorthWhatItWonInTheSeason(t *testing.T) {
	status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday), "dz", world, standing, flagmissions.Day{}, flagmissions.TestingSizing()))

	assert.Equal(t, uint32(10), status.Mission.Points, "Algeria holds the most tiles and has won no season points")
}

func TestWithNoSeasonPointsWonAnywhereAMissionIsWorthTheMost(t *testing.T) {
	for _, standing := range []flagmissions.Standing{
		flagmissions.TestingStanding(nil), flagmissions.TestingStanding(map[string]uint32{"pl": 0}),
	} {
		status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday), "pl", world, standing, flagmissions.Day{}, flagmissions.TestingSizing()))

		assert.Equal(t, uint32(10), status.Mission.Points, "a season's first day")
	}
}

func TestAConquestIsOnABigGroundThatIsNotTheFlags(t *testing.T) {
	for _, status := range drawn(t, 60, "br", flagmissions.Day{}) {
		if order, ok := status.Mission.Order.(flagmissions.TakeIn); ok {
			assert.Equal(t, "in", order.Ground, "Iceland is under 3,000 tiles, and Brazil is the flag's own")
		}
	}
}

func groundsOf(t *testing.T, world flagmissions.World, yesterday flagmissions.Day) *cpcolls.Set[string] {
	t.Helper()

	grounds := cpcolls.NewSet[string]()
	for n := range 60 {
		status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday.AddDate(0, 0, n)), "fr", world, standing, yesterday, flagmissions.TestingSizing()))
		if order, ok := status.Mission.Order.(flagmissions.TakeIn); ok {
			grounds.Add(order.Ground)
		}
	}
	return grounds
}

func TestAConquestIsOnAGroundWithRoomForItsGoalBesideTheTilesTheFlagHoldsThere(t *testing.T) {
	held := flagmissions.World{
		Territories:  []flagmissions.Territory{{Flag: "fr", Tiles: 5_000, Grounds: []flagmissions.Holding{{Country: "cn", Tiles: 5_000}}}},
		CountrySizes: []flagmissions.Holding{{Country: "br", Tiles: 12_000}, {Country: "cn", Tiles: 9_000}, {Country: "sd", Tiles: 3_536}},
	}

	assert.Equal(t, cpcolls.NewSet("br"), groundsOf(t, held, dayOf(t, flagmissions.DaySnapshot{Takes: 14_005, TakesFromFlags: 14_005})),
		"a goal of 4,200: Sudan has 3,536 tiles, and France holds 5,000 of China's 9,000")
	assert.Equal(t, cpcolls.NewSet("br", "cn", "sd"), groundsOf(t, held, flagmissions.Day{}),
		"a goal of 250 fits on each")
}

func TestWithNoGroundRoomyEnoughTheGoalIsTheMostRoomThereIs(t *testing.T) {
	held := flagmissions.World{
		Territories:  []flagmissions.Territory{{Flag: "fr", Tiles: 1_000, Grounds: []flagmissions.Holding{{Country: "sd", Tiles: 1_000}}}},
		CountrySizes: []flagmissions.Holding{{Country: "dz", Tiles: 3_568}, {Country: "sd", Tiles: 3_536}},
	}
	busy := dayOf(t, flagmissions.DaySnapshot{Takes: 14_005, TakesFromFlags: 14_005})

	for n := range 30 {
		status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday.AddDate(0, 0, n)), "fr", held, standing, busy, flagmissions.TestingSizing()))
		assert.Equal(t, flagmissions.TakeIn{Ground: "dz", Goal: 3_560}, status.Mission.Order,
			"France holds 1,000 of Sudan's 3,536 tiles, none of Algeria's 3,568, rounded down to 10")
	}
}

func TestTheShieldsToBreakAreARivalsDrawnByTheGroundItHolds(t *testing.T) {
	broken := map[string]int{}
	for _, status := range drawn(t, 2_000, "fr", flagmissions.Day{}) {
		if order, ok := status.Mission.Order.(flagmissions.BreakShields); ok {
			broken[order.Flag]++
		}
	}
	total := broken["dz"] + broken["pw"] + broken["us"]

	assert.InDelta(t, 0.6, float64(broken["dz"])/float64(total), 0.05, "the leader, %d of %d", broken["dz"], total)
	assert.InDelta(t, 0.3, float64(broken["pw"])/float64(total), 0.05, "the runner-up, %d of %d", broken["pw"], total)
	assert.InDelta(t, 0.1, float64(broken["us"])/float64(total), 0.05, "the smallest, %d of %d", broken["us"], total)
}

func rivalsOf(t *testing.T, world flagmissions.World, yesterday flagmissions.Day) *cpcolls.Set[string] {
	t.Helper()

	rivals := cpcolls.NewSet[string]()
	for n := range 60 {
		status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday.AddDate(0, 0, n)), "pl", world, standing, yesterday, flagmissions.TestingSizing()))
		if order, ok := status.Mission.Order.(flagmissions.BreakShields); ok {
			rivals.Add(order.Flag)
		}
	}
	return rivals
}

func TestTheShieldsToBreakAreARivalsWithThatManyShieldsStanding(t *testing.T) {
	shielded := flagmissions.World{
		Territories: []flagmissions.Territory{
			{Flag: "at", Tiles: 27_822, Shields: 23_535},
			{Flag: "sc", Tiles: 18_272, Shields: 300},
			{Flag: "se", Tiles: 28_691, Shields: 14_892},
		},
		CountrySizes: world.CountrySizes,
	}

	assert.Equal(t, cpcolls.NewSet("at", "se"), rivalsOf(t, shielded, dayOf(t, flagmissions.DaySnapshot{
		Takes: 31_000, TakesFromFlags: 9_000, Strikes: 1_234,
	})), "a goal of 3,070: Seychelles holds 18,272 tiles but 300 shields")
	assert.Equal(t, cpcolls.NewSet("at", "sc", "se"), rivalsOf(t, shielded, flagmissions.Day{}), "a goal of 250 fits on each")
}

func TestWithNoRivalShieldedForTheGoalTheDayIsAConquest(t *testing.T) {
	bare := flagmissions.World{Territories: []flagmissions.Territory{{Flag: "sc", Tiles: 18_272, Shields: 3}}, CountrySizes: world.CountrySizes}

	for n := range 30 {
		status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday.AddDate(0, 0, n)), "pl", bare, standing, flagmissions.Day{}, flagmissions.TestingSizing()))
		assert.IsType(t, flagmissions.TakeIn{}, status.Mission.Order, "Seychelles has 3 shields for a goal of 250")
	}

	_, ok := flagmissions.Draw(days.TestingDayAt(monday), "pl", flagmissions.World{Territories: bare.Territories}, standing, flagmissions.Day{}, flagmissions.TestingSizing()).Status()
	assert.False(t, ok, "and with no ground, nothing to aim at")
}

func goalOf(order flagmissions.Order) uint32 {
	switch order := order.(type) {
	case flagmissions.TakeIn:
		return order.Goal
	case flagmissions.BreakShields:
		return order.Goal
	}
	return 0
}

func goalsOf(t *testing.T, yesterday flagmissions.Day) map[string]uint32 {
	t.Helper()

	goals := map[string]uint32{}
	for _, status := range drawn(t, 60, "fr", yesterday) {
		goals[fmt.Sprintf("%T", status.Mission.Order)] = goalOf(status.Mission.Order)
	}
	return goals
}

func TestBothKindsAskThirtyPercentOfAllTheFlagDidToOtherFlagsYesterday(t *testing.T) {
	goals := goalsOf(t, dayOf(t, flagmissions.DaySnapshot{Takes: 12_000, TakesFromFlags: 10_005, Strikes: 1_009}))

	assert.Equal(t, map[string]uint32{"flagmissions.TakeIn": 3_300, "flagmissions.BreakShields": 3_300}, goals,
		"30% of 11,014 tiles of other flags taken and shields broken, rounded down to 10")
}

func TestAFlagThatTakesLandStillHasARealShieldGoal(t *testing.T) {
	goals := goalsOf(t, dayOf(t, flagmissions.DaySnapshot{Takes: 5_500, TakesFromFlags: 5_500, Strikes: 60}))

	assert.Equal(t, map[string]uint32{"flagmissions.TakeIn": 1_660, "flagmissions.BreakShields": 1_660}, goals)
}

func TestAFlagThatDidLittleYesterdayHasTheLeastGoal(t *testing.T) {
	goals := goalsOf(t, dayOf(t, flagmissions.DaySnapshot{Takes: 356, TakesFromFlags: 356, Strikes: 181}))

	assert.Equal(t, map[string]uint32{"flagmissions.TakeIn": 250, "flagmissions.BreakShields": 250}, goals,
		"30% of 537 is under the least")
}

func TestBlankLandTakenSizesNoGoal(t *testing.T) {
	goals := goalsOf(t, dayOf(t, flagmissions.DaySnapshot{Takes: 73_566, TakesFromFlags: 3_400, Strikes: 120}))

	assert.Equal(t, map[string]uint32{"flagmissions.TakeIn": 1_050, "flagmissions.BreakShields": 1_050}, goals,
		"a land rush on a blank map: 30% of the 3,400 tiles of other flags and 120 shields, not of 73,566 tiles")
}

func TestADayThatCountedNoTakesFromFlagsSizesTheGoalFromEveryTake(t *testing.T) {
	goals := goalsOf(t, dayOf(t, flagmissions.DaySnapshot{Takes: 10_005, TakesFromFlagsUncounted: true, Strikes: 1_009}))

	assert.Equal(t, map[string]uint32{"flagmissions.TakeIn": 3_300, "flagmissions.BreakShields": 3_300}, goals,
		"a day kept before takes from flags were counted: 30% of 11,014")
}

func TestTheGoalIsAtMostTheMostGoalWhichEveryKindFindsRoomAndShieldsFor(t *testing.T) {
	goals := goalsOf(t, dayOf(t, flagmissions.DaySnapshot{Takes: 80_000, TakesFromFlags: 80_000, Strikes: 2_000}))

	assert.Equal(t, map[string]uint32{"flagmissions.TakeIn": 5_000, "flagmissions.BreakShields": 5_000}, goals,
		"30% of 82,000 is 24,600, over the most: Brazil has room for 5,000 and every rival the shields")
}

func TestTheMostGoalIsRoundedDownToTenAndNeverUnderTheLeast(t *testing.T) {
	busy := dayOf(t, flagmissions.DaySnapshot{TakesFromFlags: 80_000})
	for most, want := range map[uint32]uint32{4_995: 4_990, 500: 500} {
		sizing, err := flagmissions.SizingOf(flagmissions.SizingSnapshot{
			GoalPercent: 30, LeastGoal: 500, MostGoal: most, FewestPoints: 3, MostPoints: 10,
		})
		require.NoError(t, err)

		status := statusOf(t, flagmissions.Draw(days.TestingDayAt(monday), "fr", world, standing, busy, sizing))

		assert.Equal(t, want, goalOf(status.Mission.Order), "a most of %d", most)
	}
}

func TestWithNothingToAimAtTheDayHasNoMission(t *testing.T) {
	_, ok := flagmissions.Draw(days.TestingDayAt(monday), "fr", flagmissions.World{}, standing, flagmissions.Day{}, flagmissions.TestingSizing()).Status()

	assert.False(t, ok)
}

func TestTheSameDayAndFlagDrawTheSameMissionAndEachHasAnIDOfItsOwn(t *testing.T) {
	day := days.TestingDayAt(monday)

	first, again := flagmissions.Draw(day, "fr", world, standing, flagmissions.Day{}, flagmissions.TestingSizing()), flagmissions.Draw(day, "fr", world, standing, flagmissions.Day{}, flagmissions.TestingSizing())
	assert.Equal(t, first.Snapshot(), again.Snapshot())
	ids := cpcolls.NewSet[flagmissions.MissionID]()
	for _, flag := range []string{"fr", "de"} {
		for n := range 2 {
			ids.Add(statusOf(t, flagmissions.Draw(days.TestingDayAt(monday.AddDate(0, 0, n)), flag, world, standing, flagmissions.Day{}, flagmissions.TestingSizing())).Mission.ID)
		}
	}
	assert.Equal(t, 4, ids.Len())
}

var (
	mission = flagmissions.MissionID{15: 7}
	conquer = &flagmissions.MissionSnapshot{ID: mission, Order: flagmissions.TakeIn{Ground: "br", Goal: 2}, Points: 3}
	shields = &flagmissions.MissionSnapshot{ID: mission, Order: flagmissions.BreakShields{Flag: "dz", Goal: 2}, Points: 1}
)

var position uint64

func take(ground string) flagmissions.Take {
	position++
	return flagmissions.Take{Flag: "fr", Ground: ground, At: monday, Position: position}
}

func strike(owner string) flagmissions.Strike {
	position++
	return flagmissions.Strike{Flag: "fr", Owner: owner, At: monday, Position: position}
}

func TestEveryTakeCountsForTomorrowAndTheOnesOnTheGroundOnTheMission(t *testing.T) {
	day := dayOf(t, flagmissions.DaySnapshot{Mission: conquer})

	day, _ = day.WithTake(take("es"))
	day, done := day.WithTake(take("br"))

	assert.Empty(t, done)
	assert.Equal(t, uint64(2), day.Snapshot().Takes)
	assert.Equal(t, uint32(1), day.Snapshot().Progress)
}

func TestOnlyATileAnotherFlagHeldCountsAsATakeFromAFlag(t *testing.T) {
	day := dayOf(t, flagmissions.DaySnapshot{Mission: conquer})

	for _, previous := range []string{"", "de", "fr", "dz"} {
		taken := take("br")
		taken.Previous = previous
		day, _ = day.WithTake(taken)
	}

	assert.Equal(t, uint64(4), day.Snapshot().Takes)
	assert.Equal(t, uint64(2), day.Snapshot().TakesFromFlags, "a blank tile and the flag's own are none")
	assert.Equal(t, uint32(2), day.Snapshot().Progress, "a conquest counts every tile on its ground")
}

func TestADayThatCountedNoTakesFromFlagsCountsNoneLater(t *testing.T) {
	taken := take("br")
	taken.Previous = "de"

	day, _ := dayOf(t, flagmissions.DaySnapshot{Takes: 40, TakesFromFlagsUncounted: true}).WithTake(taken)

	assert.Equal(t, uint64(41), day.Snapshot().Takes)
	assert.Zero(t, day.Snapshot().TakesFromFlags)
	assert.True(t, day.Snapshot().TakesFromFlagsUncounted)
}

func TestTheTakeThatFinishesTheMissionGivesItsPointsOnce(t *testing.T) {
	day := dayOf(t, flagmissions.DaySnapshot{Mission: conquer, Progress: 1})

	day, done := day.WithTake(take("br"))
	day, again := day.WithTake(take("br"))

	assert.Equal(t, []flagmissions.Done{{Mission: *conquer, Progress: 2, At: monday}}, done)
	assert.Empty(t, again)
	assert.True(t, day.Snapshot().Done)
	assert.Equal(t, uint32(2), day.Snapshot().Progress, "no further than the goal")
}

func TestOnlyTheRivalsShieldsCountAndEachStrikeForTomorrow(t *testing.T) {
	day := dayOf(t, flagmissions.DaySnapshot{Mission: shields})

	day, _ = day.WithStrike(strike("pw"))
	day, _ = day.WithStrike(strike("dz"))
	day, done := day.WithStrike(strike("dz"))

	assert.Equal(t, []flagmissions.Done{{Mission: *shields, Progress: 2, At: monday}}, done)
	assert.Equal(t, uint64(3), day.Snapshot().Strikes)
	assert.Equal(t, flagmissions.LedgerMark{Position: position, Index: 1}, day.Snapshot().StrikesBelow)
}

func TestABombOnTheFlagsOwnShieldsBreaksNothing(t *testing.T) {
	own := strike("fr")

	day, _ := dayOf(t, flagmissions.DaySnapshot{Mission: shields}).WithStrike(own)

	assert.Zero(t, day.Snapshot().Strikes)
	assert.Equal(t, flagmissions.LedgerMark{Position: own.Position, Index: 1}, day.Snapshot().StrikesBelow, "still counted once")
}

func TestATakeMovesNoShieldsAndAStrikeNoGround(t *testing.T) {
	onGround, _ := dayOf(t, flagmissions.DaySnapshot{Mission: shields}).WithTake(take("br"))
	onShields, _ := dayOf(t, flagmissions.DaySnapshot{Mission: conquer}).WithStrike(strike("dz"))

	assert.Zero(t, onGround.Snapshot().Progress)
	assert.Zero(t, onShields.Snapshot().Progress)
}

func TestADayWithNoMissionStillCountsForTomorrow(t *testing.T) {
	taken, struck := take("br"), strike("dz")
	day, done := flagmissions.Day{}.WithTake(taken)
	day, _ = day.WithStrike(struck)

	assert.Empty(t, done)
	assert.Equal(t, flagmissions.DaySnapshot{
		Takes: 1, TakesBelow: flagmissions.LedgerMark{Position: taken.Position, Index: 1},
		Strikes: 1, StrikesBelow: flagmissions.LedgerMark{Position: struck.Position, Index: 1},
	}, day.Snapshot())
}

func TestAMissionWithNoOrderIsRefused(t *testing.T) {
	_, err := flagmissions.DayOf(flagmissions.DaySnapshot{Mission: &flagmissions.MissionSnapshot{ID: mission}})

	assert.ErrorIs(t, err, flagmissions.ErrNoOrder)
}

func TestAnotherSizingDrawsItsOwnGoalsAndPoints(t *testing.T) {
	sizing, err := flagmissions.SizingOf(flagmissions.SizingSnapshot{GoalPercent: 20, LeastGoal: 500, MostGoal: 2_000, FewestPoints: 2, MostPoints: 5})
	require.NoError(t, err)
	busy := dayOf(t, flagmissions.DaySnapshot{Takes: 10_005, TakesFromFlags: 9_005, Strikes: 1_000})
	quiet := dayOf(t, flagmissions.DaySnapshot{Takes: 1_000})

	for n := range 30 {
		day := days.TestingDayAt(monday.AddDate(0, 0, n))
		status := statusOf(t, flagmissions.Draw(day, "fr", world, standing, busy, sizing))
		assert.Equal(t, uint32(3), status.Mission.Points, "half the leader's points: 5 - 3/2, 1.5 rounded to 2")
		assert.Equal(t, uint32(2_000), goalOf(status.Mission.Order), "20% of 10,005 is over the most")
		assert.Equal(t, uint32(500), goalOf(statusOf(t, flagmissions.Draw(day, "fr", world, standing, quiet, sizing)).Mission.Order),
			"20% of 1,000 is under the least")
	}
}

func TestASizingNamesEveryNumberThatCannotPlay(t *testing.T) {
	_, err := flagmissions.SizingOf(flagmissions.SizingSnapshot{GoalPercent: 101, LeastGoal: 9, MostGoal: 8, FewestPoints: 0, MostPoints: 101})

	require.ErrorIs(t, err, flagmissions.ErrInvalidSizing)
	for _, reason := range []string{
		"goalPercent is 101, and must be 1 to 100", "leastGoal is 9, and must be 10 or more",
		"mostGoal is 8, and must be leastGoal (9) or more", "fewestPoints is 0, and must be 1 or more",
		"mostPoints is 101, and must be fewestPoints (0) to 100",
	} {
		assert.Contains(t, err.Error(), reason)
	}
	_, err = flagmissions.SizingOf(flagmissions.SizingSnapshot{GoalPercent: 30, LeastGoal: 250, MostGoal: 5_000, FewestPoints: 6, MostPoints: 5})
	assert.ErrorContains(t, err, "mostPoints is 5, and must be fewestPoints (6) to 100")
}

func TestASizingKeepsItsNumbers(t *testing.T) {
	snapshot := flagmissions.SizingSnapshot{GoalPercent: 1, LeastGoal: 10, MostGoal: 10, FewestPoints: 1, MostPoints: 100}

	sizing, err := flagmissions.SizingOf(snapshot)

	require.NoError(t, err)
	assert.Equal(t, snapshot, sizing.Snapshot())
}
