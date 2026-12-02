package missions_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
)

var (
	noon  = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	rules = missions.Rules{MaxDonePerDay: 5, Open: 3}
)

var (
	bank    = missions.MissionID{15: 1}
	rival   = missions.MissionID{15: 2}
	ground  = missions.MissionID{15: 3}
	raid    = missions.MissionID{15: 4}
	boxes   = missions.MissionID{15: 5}
	answers = missions.MissionID{15: 6}
	bombs   = missions.MissionID{15: 7}
	walls   = missions.MissionID{15: 8}
	fortify = missions.MissionID{15: 9}
)

var position uint64

func take(flag, previous, ground string) missions.Take {
	position++
	return missions.Take{Flag: flag, Previous: previous, Ground: ground, Position: position}
}

// A slate of these missions drawn at noon, in this order.
func slateOf(t *testing.T, orders map[missions.MissionID]missions.Order, ids ...missions.MissionID) missions.Slate {
	t.Helper()

	snapshot := missions.SlateSnapshot{}
	for n, id := range ids {
		snapshot.Missions = append(snapshot.Missions, missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: id, Order: orders[id]}, Number: n + 1, DrawnAt: noon,
		})
		snapshot.Last = n + 1
	}
	slate, err := missions.SlateOf(snapshot)
	require.NoError(t, err)
	return slate
}

var orders = map[missions.MissionID]missions.Order{
	bank:    missions.TakeFor{Flag: "fr", Goal: 2},
	rival:   missions.TakeFrom{Flag: "dz", Goal: 5},
	ground:  missions.TakeIn{Ground: "br", Goal: 5},
	raid:    missions.TakeFromIn{Flag: "dz", Ground: "br", Goal: 5},
	boxes:   missions.CatchBoxes{Goal: 5},
	answers: missions.AnswerQuizzes{Goal: 5},
	bombs:   missions.BombIn{Ground: "br", Goal: 5},
	walls:   missions.ShieldTiles{Shields: 10, Goal: 5},
	fortify: missions.FortifyTiles{Goal: 50},
}

func progressOf(slate missions.Slate) map[missions.MissionID]uint32 {
	progress := map[missions.MissionID]uint32{}
	for _, each := range slate.Snapshot().Missions {
		if each.Progress > 0 {
			progress[each.Mission.ID] = each.Progress
		}
	}
	return progress
}

func TestAnEmptySlateIsDueAsManyMissionsAsTheRulesKeepOpen(t *testing.T) {
	assert.Equal(t, 3, slateOf(t, orders).Due(noon, rules))
	assert.Equal(t, 2, slateOf(t, orders, bank).Due(noon, rules))
	assert.Equal(t, 1, slateOf(t, orders).Due(noon, missions.Rules{MaxDonePerDay: 5, Open: 1}))
}

func TestNoMissionIsDueWhileTheRulesAreOff(t *testing.T) {
	assert.Zero(t, slateOf(t, orders).Due(noon, missions.Rules{Off: true, MaxDonePerDay: 5, Open: 3}))
}

func TestAMissionLapsesADayAfterItWasDrawnAndAnotherIsDue(t *testing.T) {
	slate := slateOf(t, orders, bank, rival, ground)

	assert.Zero(t, slate.Due(noon.Add(missions.Lapse-time.Second), rules))
	assert.Equal(t, 3, slate.Due(noon.Add(missions.Lapse), rules))
	assert.Empty(t, slate.Statuses(noon.Add(missions.Lapse)), "a mission lapsed is shown no more")
}

func TestAFactCountsOnEveryOpenMissionItFits(t *testing.T) {
	slate := slateOf(t, orders, bank, rival, ground).WithFact(take("fr", "dz", "br"), noon, rules)

	assert.Equal(t, map[missions.MissionID]uint32{bank: 1, rival: 1, ground: 1}, progressOf(slate))
}

func TestATakeForAnotherFlagCountsForTheMissionsItFits(t *testing.T) {
	slate := slateOf(t, orders, bank, rival, ground).WithFact(take("de", "dz", "br"), noon, rules)

	assert.Equal(t, map[missions.MissionID]uint32{rival: 1, ground: 1}, progressOf(slate), "the tiles for France do not")
}

func TestAFactCountsNothingOnAMissionLapsed(t *testing.T) {
	slate := slateOf(t, orders, bank)

	assert.Empty(t, progressOf(slate.WithFact(take("fr", "", ""), noon.Add(missions.Lapse), rules)))
}

func TestAFactToldAfterAReadDrewAMissionCountsOnIt(t *testing.T) {
	slate := slateOf(t, orders, bank)

	assert.Equal(t, map[missions.MissionID]uint32{bank: 1}, progressOf(slate.WithFact(take("fr", "", ""), noon.Add(-time.Second), rules)))
}

func TestNothingCountsWhileTheRulesAreOff(t *testing.T) {
	slate := slateOf(t, orders, bank).WithFact(take("fr", "", ""), noon, missions.Rules{Off: true, MaxDonePerDay: 5, Open: 3})

	assert.Empty(t, progressOf(slate))
	assert.Equal(t, missions.Counted{}, slate.Snapshot().Counted, "and the fact may count once they are on")
}

func TestTheFactThatReachesTheGoalFinishesTheMissionAtItsTime(t *testing.T) {
	slate := slateOf(t, orders, bank).
		WithFact(take("fr", "", ""), noon.Add(time.Minute), rules).
		WithFact(take("fr", "", ""), noon.Add(2*time.Minute), rules)

	assert.Equal(t, noon.Add(2*time.Minute), slate.Snapshot().Missions[0].DoneAt)
	assert.Equal(t, 3, slate.Due(noon.Add(2*time.Minute), rules), "the next comes at once")
}

// An account that finished these many missions, each an hour after the one before, from noon.
func finished(t *testing.T, count int) missions.Slate {
	t.Helper()

	snapshot := missions.SlateSnapshot{}
	for n := range count {
		snapshot.Missions = append(snapshot.Missions, missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: missions.MissionID{14: 1, 15: byte(n)}, Order: missions.CatchBoxes{Goal: 1}},
			Number:  n + 1, DrawnAt: noon, Progress: 1, DoneAt: noon.Add(time.Duration(n) * time.Hour), Paid: true,
		})
		snapshot.Last = n + 1
	}
	slate, err := missions.SlateOf(snapshot)
	require.NoError(t, err)
	return slate
}

func TestAnAccountFinishesAtMostTheRulesMostInADay(t *testing.T) {
	slate := finished(t, 5)
	at := noon.Add(5 * time.Hour)

	assert.Zero(t, slate.Due(at, rules), "none drawn")
	next, capped := slate.NextAt(at, rules)
	require.True(t, capped)
	assert.Equal(t, noon.Add(missions.Window), next, "once the first finished is a day old")

	_, capped = slate.NextAt(noon.Add(missions.Window), rules)
	assert.False(t, capped)
	assert.Equal(t, 1, slate.Due(noon.Add(missions.Window), rules), "the other four are still in the day")
}

func TestNoMoreMissionsAreDrawnThanTheAccountMayStillFinish(t *testing.T) {
	at := noon.Add(4 * time.Hour)

	assert.Equal(t, 2, finished(t, 3).Due(at, rules), "three done leave room for two")
	assert.Equal(t, 1, finished(t, 4).Due(at, rules))

	snapshot := finished(t, 4).Snapshot()
	snapshot.Missions = append(snapshot.Missions,
		missions.DrawnSnapshot{Mission: missions.MissionSnapshot{ID: bank, Order: orders[bank]}, Number: 5, DrawnAt: noon},
	)
	snapshot.Last = 5
	slate, err := missions.SlateOf(snapshot)
	require.NoError(t, err)
	assert.Zero(t, slate.Due(at, rules), "the one open is the fifth")
}

func TestAMissionOpenCountsOnceTheAccountFinishedItsMost(t *testing.T) {
	snapshot := finished(t, 5).Snapshot()
	snapshot.Missions = append(snapshot.Missions,
		missions.DrawnSnapshot{Mission: missions.MissionSnapshot{ID: bank, Order: orders[bank]}, Number: 6, DrawnAt: noon, Progress: 1},
	)
	snapshot.Last = 6
	slate, err := missions.SlateOf(snapshot)
	require.NoError(t, err)
	at := noon.Add(5 * time.Hour)

	slate = slate.WithFact(take("fr", "", ""), at, rules)

	assert.Equal(t, at, slate.Snapshot().Missions[5].DoneAt, "a mission the player sees open can be finished")
	assert.Zero(t, slate.Due(at, rules))
}

func TestEachMissionDoneIsPaidOnce(t *testing.T) {
	slate := slateOf(t, orders, bank, rival).
		WithFact(take("fr", "", ""), noon, rules).
		WithFact(take("fr", "", ""), noon, rules)

	slate, paid := slate.WithPayments()
	assert.Equal(t, []missions.MissionID{bank}, paid)
	_, again := slate.WithPayments()
	assert.Empty(t, again)
}

func TestTheAccountSeesWhatItFinishedInADayThenWhatIsOpen(t *testing.T) {
	snapshot := finished(t, 2).Snapshot()
	snapshot.Missions = append(snapshot.Missions,
		missions.DrawnSnapshot{Mission: missions.MissionSnapshot{ID: bank, Order: orders[bank]}, Number: 3, DrawnAt: noon.Add(time.Hour), Progress: 1},
	)
	snapshot.Last = 3
	slate, err := missions.SlateOf(snapshot)
	require.NoError(t, err)

	statuses := slate.Statuses(noon.Add(missions.Window + 30*time.Minute))

	require.Len(t, statuses, 2, "the first finished is a day old")
	assert.True(t, statuses[0].Done)
	assert.True(t, statuses[0].Paid)
	assert.True(t, statuses[0].LapsesAt.IsZero())
	assert.Equal(t, bank, statuses[1].Mission.ID)
	assert.Equal(t, uint32(1), statuses[1].Progress)
	assert.Equal(t, noon.Add(time.Hour+missions.Lapse), statuses[1].LapsesAt)
}

func TestATakeThatCountsNothingLeavesTheMark(t *testing.T) {
	snapshot := slateOf(t, orders, bank).Snapshot()
	snapshot.Counted = missions.Counted{TakesBelow: missions.LedgerMark{Position: 5}}
	slate, err := missions.SlateOf(snapshot)
	require.NoError(t, err)

	slate = slate.WithFact(missions.Take{Flag: "de", Position: 9}, noon, rules)

	assert.Equal(t, missions.LedgerMark{Position: 5}, slate.Snapshot().Counted.TakesBelow)
}

func TestAWithFactLeavesTheSlateItWasCalledOnAlone(t *testing.T) {
	before := slateOf(t, orders, bank)

	_ = before.WithFact(take("fr", "", ""), noon, rules)

	assert.Empty(t, progressOf(before))
}

var everyFeat = []missions.MissionID{raid, boxes, answers, bombs, walls, fortify}

var featRules = missions.Rules{MaxDonePerDay: 50, Open: 9}

func TestEachFactCountsOnTheMissionsOfItsKind(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fact  missions.Fact
		moved map[missions.MissionID]uint32
	}{
		{"a take from dz in br", take("fr", "dz", "br"), map[missions.MissionID]uint32{raid: 1}},
		{"a take from dz elsewhere", take("fr", "dz", "es"), map[missions.MissionID]uint32{}},
		{"a box", missions.BoxCaught{At: noon}, map[missions.MissionID]uint32{boxes: 1}},
		{"a right answer", missions.RightAnswer{At: noon}, map[missions.MissionID]uint32{answers: 1}},
		{"a bomb on br", missions.BombLanded{Ground: "br", Position: 1}, map[missions.MissionID]uint32{bombs: 1}},
		{"a bomb in the sea", missions.BombLanded{Position: 1}, map[missions.MissionID]uint32{}},
		{"the shield that fills a tile", missions.ShieldPlaced{Shields: 10, Position: 1}, map[missions.MissionID]uint32{walls: 1}},
		{"a shield short of it", missions.ShieldPlaced{Shields: 9, Position: 1}, map[missions.MissionID]uint32{}},
		{"a fortify of 7 tiles", missions.Fortified{Tiles: 7, Position: 1}, map[missions.MissionID]uint32{fortify: 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			slate := slateOf(t, orders, everyFeat...).WithFact(tc.fact, noon, featRules)

			assert.Equal(t, tc.moved, progressOf(slate))
		})
	}
}

func TestAFortifyCountsItsTilesUpToTheGoal(t *testing.T) {
	slate := slateOf(t, orders, everyFeat...).
		WithFact(missions.Fortified{Tiles: 40, Position: 1}, noon, featRules).
		WithFact(missions.Fortified{Tiles: 40, Position: 2}, noon, featRules)

	assert.Equal(t, uint32(50), progressOf(slate)[fortify])
}

func TestEachKindOfFactKeepsItsOwnMark(t *testing.T) {
	slate := slateOf(t, orders, everyFeat...).
		WithFact(missions.Take{Flag: "fr", Previous: "dz", Ground: "br", Position: 9}, noon, featRules).
		WithFact(missions.BombLanded{Ground: "br", Position: 3}, noon, featRules).
		WithFact(missions.ShieldPlaced{Shields: 10, Position: 4}, noon, featRules).
		WithFact(missions.Fortified{Tiles: 1, Position: 5}, noon, featRules).
		WithFact(missions.BoxCaught{At: noon}, noon, featRules).
		WithFact(missions.RightAnswer{At: noon.Add(-time.Hour)}, noon, featRules)

	assert.Equal(t, missions.Counted{
		TakesBelow: missions.LedgerMark{Position: 9, Index: 1}, BombsBelow: 4, ShieldsBelow: 5, FortifiesBelow: 6,
		BoxesUntil: noon, AnswersUntil: noon.Add(-time.Hour),
	}, slate.Snapshot().Counted, "a bomb below the last take still counts")
}

func TestABoxOrAnAnswerToldAgainCountsOnce(t *testing.T) {
	slate := slateOf(t, orders, everyFeat...)

	for range 2 {
		slate = slate.WithFact(missions.BoxCaught{At: noon.Add(time.Nanosecond)}, noon, featRules).
			WithFact(missions.RightAnswer{At: noon}, noon, featRules)
	}
	slate = slate.WithFact(missions.BoxCaught{At: noon.Add(-time.Second)}, noon, featRules)

	assert.Equal(t, map[missions.MissionID]uint32{boxes: 1, answers: 1}, progressOf(slate),
		"a time at or before the mark was counted, to the microsecond postgres keeps")
}

func TestMissionsNumberedOutOfOrderAreRefused(t *testing.T) {
	_, err := missions.SlateOf(missions.SlateSnapshot{Last: 2, Missions: []missions.DrawnSnapshot{
		{Mission: missions.MissionSnapshot{ID: bank, Order: orders[bank]}, Number: 2},
		{Mission: missions.MissionSnapshot{ID: rival, Order: orders[rival]}, Number: 1},
	}})

	assert.ErrorIs(t, err, missions.ErrUnordered)
}

func TestRulesThatCannotPlayAreNamedByTheirPath(t *testing.T) {
	err := missions.RulesOf(&missionsv1.Rules{}).Validate()

	assert.ErrorContains(t, err, "maxDonePerDay is 0, and must be 1 to 50")
	assert.ErrorContains(t, err, "open is 0, and must be 1 to 9")
	assert.NoError(t, missions.Rules{MaxDonePerDay: 5, Open: 3}.Validate())
}
