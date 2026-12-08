package moments_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
)

// Two arena battles back to back on Fri 30 Oct, 18:00 to 21:00 and 21:00 to 23:00: day 23 ends at 18:00, day 24 starts at 23:00.
var (
	firstStarts  = at(30, 18)
	secondStarts = at(30, 21)
	secondEnds   = at(30, 23)
	first        = moments.BattleRoundOf(early)
	second       = moments.BattleRoundOf(late)
)

func backToBack(known moments.Known) moments.Plan {
	return moments.NewPlan(calendar(season.Finale{}), cutoff, firstStarts, nil,
		battle(early, firstStarts, secondStarts), battle(late, secondStarts, secondEnds)).With(known)
}

func both(scored, closed []moments.RoundID) moments.Known {
	return knowing([]moments.Judgement{{Round: first, Mode: moments.Arena}, {Round: second, Mode: moments.Arena}},
		scored, closed)
}

func knowing(judged []moments.Judgement, scored, closed []moments.RoundID) moments.Known {
	return moments.NewKnown(moments.Kept{Scored: scored}, moments.ArenasKept{Judged: judged, Closed: closed})
}

func TestABattleIsJudgedAnArenaBattleWhenItsSetSaysSoUnlessItOpensItsBook(t *testing.T) {
	plan := backToBack(knowing(nil, nil, nil))

	running, ok := plan.Unjudged(firstStarts)
	require.True(t, ok)
	assert.Equal(t, moments.Judgement{Round: first, Mode: moments.Arena}, plan.Judge(running, moments.SetPlays{Arena: true}))
	assert.Equal(t, moments.Judgement{Round: first, Mode: moments.Plain}, plan.Judge(running, moments.SetPlays{}))
	assert.Equal(t, moments.Judgement{Round: first, Mode: moments.Arena, KnockOut: true},
		plan.Judge(running, moments.SetPlays{Arena: true, KnockOut: true}))
	assert.Equal(t, "rush", string(running.Set))

	opener := moments.NewPlan(calendar(season.Finale{}), cutoff, season.Origin, nil, battle(early, season.Origin, season.Origin.Add(time.Hour)))
	atStart, ok := opener.Unjudged(season.Origin)
	require.True(t, ok)
	assert.Equal(t, moments.Judgement{Round: moments.BattleRoundOf(early), Mode: moments.Plain, KnockOut: true},
		opener.Judge(atStart, moments.SetPlays{Arena: true, KnockOut: true}), "the season's reset blanked the map already")

	_, ok = backToBack(knowing([]moments.Judgement{{Round: first, Mode: moments.Plain}}, nil, nil)).Unjudged(firstStarts)
	assert.False(t, ok, "judged once")
}

func TestAnArenaOpensOnceTheRoundBeforeItIsScored(t *testing.T) {
	assert.Empty(t, backToBack(both(nil, nil)).ArenasDueAt(firstStarts))

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.OpenArena, Arena: first, At: firstStarts, EndsAt: secondStarts, Set: "rush"},
	}, backToBack(both([]moments.RoundID{"season-0/day-23"}, nil)).ArenasDueAt(firstStarts.Add(3*time.Second)))
}

func TestAnArenaBattlesRoundOpensFromNothingOnceItsArenaOpenedAndItsArenaOpensNoMore(t *testing.T) {
	judged := []moments.Judgement{{Round: first, Mode: moments.Arena}}
	scored := moments.Kept{Scored: []moments.RoundID{"season-0/day-23"}}
	now := firstStarts.Add(5 * time.Second)
	open := moments.Command{Action: moments.OpenRound, Book: "season-0", Round: first, Times: 2, At: firstStarts, FromNothing: true, Ranking: moments.RankedByFighters}

	waiting := backToBack(moments.NewKnown(scored, moments.ArenasKept{Judged: judged}))
	opened := backToBack(moments.NewKnown(scored, moments.ArenasKept{
		Judged: judged, Opened: []moments.RoundID{first}, Ends: []moments.ArenaEnd{{Arena: first, EndsAt: secondStarts}},
	}))

	assert.NotContains(t, waiting.DueAt(now), open, "the round waits for the blank map")
	assert.Contains(t, opened.DueAt(now), open)
	assert.Empty(t, opened.ArenasDueAt(now))
}

func TestABattleWhoseSetPlaysTheKnockOutOpensRankedOnTheFlagsStillStanding(t *testing.T) {
	scored := moments.Kept{Scored: []moments.RoundID{"season-0/day-23"}}
	now := firstStarts.Add(5 * time.Second)

	siege := backToBack(moments.NewKnown(scored, moments.ArenasKept{
		Judged: []moments.Judgement{{Round: first, Mode: moments.Arena, KnockOut: true}}, Opened: []moments.RoundID{first},
	}))
	knockOut := backToBack(moments.NewKnown(scored, moments.ArenasKept{
		Judged: []moments.Judgement{{Round: first, Mode: moments.Plain, KnockOut: true}},
	}))

	assert.Contains(t, siege.DueAt(now), moments.Command{
		Action: moments.OpenRound, Book: "season-0", Round: first, Times: 2, At: firstStarts, FromNothing: true, Ranking: moments.RankedByKnockOut,
	})
	assert.Contains(t, knockOut.DueAt(now), moments.Command{
		Action: moments.OpenRound, Book: "season-0", Round: first, Times: 2, At: firstStarts, Ranking: moments.RankedByKnockOut,
	}, "the knock-out on the world's map too")
}

func TestTheNextArenaWaitsForTheMapOfTheOneBefore(t *testing.T) {
	scored := []moments.RoundID{"season-0/day-23", first}

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.CloseArena, Arena: first, At: secondStarts, EndsAt: secondStarts},
	}, backToBack(both(scored, nil)).ArenasDueAt(secondStarts.Add(3*time.Second)), "the second opens on the first's map")

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.OpenArena, Arena: second, At: secondStarts, EndsAt: secondEnds, Set: "rush"},
	}, backToBack(both(scored, []moments.RoundID{first})).ArenasDueAt(secondStarts.Add(6*time.Second)))
}

func TestAnArenaClosesOnceItsBattleIsScoredAndUntilPlanetTellsItClosed(t *testing.T) {
	scored := []moments.RoundID{"season-0/day-23", first, second}
	plan := backToBack(both(scored, []moments.RoundID{first}))

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.CloseArena, Arena: second, At: secondEnds, EndsAt: secondEnds},
	}, plan.ArenasDueAt(secondEnds.Add(time.Hour)))
	assert.Empty(t, backToBack(both(scored, []moments.RoundID{first, second})).ArenasDueAt(secondEnds.Add(time.Hour)))
}

func TestWhatComesAfterAnArenaBattleWaitsForItsMap(t *testing.T) {
	waiting := backToBack(both([]moments.RoundID{"season-0/day-23", first, second}, []moments.RoundID{first}))

	assert.True(t, waiting.Waits(secondEnds))
	assert.False(t, waiting.Waits(secondStarts.Add(-time.Second)))
	_, ok := waiting.DayAt(secondEnds.Add(time.Minute))
	assert.False(t, ok, "day 24 is not told before the map is back")
	for _, command := range waiting.DueAt(secondEnds.Add(time.Minute)) {
		assert.NotEqual(t, moments.OpenRound, command.Action, "%v", command)
	}

	back := backToBack(both([]moments.RoundID{"season-0/day-23", first, second}, []moments.RoundID{first, second}))
	day, ok := back.DayAt(secondEnds.Add(time.Minute))
	require.True(t, ok)
	assert.Equal(t, 24, int(day.Number))
	assert.Contains(t, back.DueAt(secondEnds.Add(time.Minute)),
		moments.Command{Action: moments.OpenRound, Book: "season-0", Round: "season-0/day-24", Times: 1, At: secondEnds, Ranking: moments.RankedByHeldAndGain})
}

func TestAPlanThatKnowsNoArenaOpensEveryRoundOnTime(t *testing.T) {
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, firstStarts, nil, battle(early, firstStarts, secondStarts))

	assert.Contains(t, plan.DueAt(firstStarts),
		moments.Command{Action: moments.OpenRound, Book: "season-0", Round: first, Times: 2, At: firstStarts, Ranking: moments.RankedByFighters})
}

func TestAPlanJudgedOpensTheBattleAsAPlanReadAfterTheJudgementWasKept(t *testing.T) {
	unjudged := backToBack(knowing(nil, []moments.RoundID{"season-0/day-23"}, nil))
	arena := moments.Judgement{Round: first, Mode: moments.Arena}

	judged := unjudged.Judged(arena)

	kept := backToBack(knowing([]moments.Judgement{arena}, []moments.RoundID{"season-0/day-23"}, nil))
	assert.Equal(t, kept.DueAt(firstStarts), judged.DueAt(firstStarts))
	assert.Equal(t, kept.ArenasDueAt(firstStarts), judged.ArenasDueAt(firstStarts))
	_, ok := unjudged.Unjudged(firstStarts)
	assert.True(t, ok, "the plan judged is a copy")
}

func TestAPlanThatKnowsNoArenaStaysSoOnceJudged(t *testing.T) {
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, firstStarts, nil, battle(early, firstStarts, secondStarts))

	judged := plan.Judged(moments.Judgement{Round: first, Mode: moments.Arena})

	assert.Equal(t, plan.DueAt(firstStarts), judged.DueAt(firstStarts))
}

var firstTurn = schedule.TurnSnapshot{Entry: early, Set: "rush", Kind: schedule.Battle, StartsAt: firstStarts, EndsAt: secondStarts}

func TestABattlesSetWaitsForItsJudgement(t *testing.T) {
	now := firstStarts.Add(time.Second)

	assert.True(t, backToBack(knowing(nil, nil, nil)).SetWaits(firstTurn, now))
	assert.False(t, backToBack(knowing([]moments.Judgement{{Round: first, Mode: moments.Plain}}, nil, nil)).
		SetWaits(firstTurn, now), "a plain battle plays its set at once")
}

func TestAnArenaBattlesSetWaitsForItsArenaOpened(t *testing.T) {
	now := firstStarts.Add(3 * time.Second)
	judged := []moments.Judgement{{Round: first, Mode: moments.Arena}}

	waiting := backToBack(moments.NewKnown(moments.Kept{}, moments.ArenasKept{Judged: judged}))
	opened := backToBack(moments.NewKnown(moments.Kept{}, moments.ArenasKept{Judged: judged, Opened: []moments.RoundID{first}}))

	assert.True(t, waiting.SetWaits(firstTurn, now), "it would play on the map from before")
	assert.False(t, opened.SetWaits(firstTurn, now))
}

func TestATurnOfNoBattleOfThePlanWaitsForNothing(t *testing.T) {
	plan := backToBack(knowing(nil, nil, nil))
	now := firstStarts.Add(time.Second)

	assert.False(t, plan.SetWaits(schedule.TurnSnapshot{Set: "default", Kind: schedule.Plain}, now))
	assert.False(t, plan.SetWaits(schedule.TurnSnapshot{Set: "rush", Kind: schedule.Battle}, now), "an entry the plan has no battle of")
	assert.False(t, backToBack(moments.Known{}).SetWaits(firstTurn, now), "a plan that knows no arena battles")
}

// An arena opened for the first battle, 18:00 to 21:00, whose end planet keeps at endsAt.
func openedFirst(endsAt time.Time) moments.Known {
	return moments.NewKnown(moments.Kept{Scored: []moments.RoundID{"season-0/day-23"}}, moments.ArenasKept{
		Judged: []moments.Judgement{{Round: first, Mode: moments.Arena}}, Opened: []moments.RoundID{first},
		Ends: []moments.ArenaEnd{{Arena: first, EndsAt: endsAt}},
	})
}

func TestAnArenaWhoseEndPlanetKeepsIsItsBattlesGetsNoMove(t *testing.T) {
	assert.Empty(t, backToBack(openedFirst(secondStarts)).ArenasDueAt(firstStarts.Add(time.Hour)))
}

func TestAnArenaBattleEndedSoonerMovesItsArenasEnd(t *testing.T) {
	sooner := firstStarts.Add(70 * time.Minute)
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, firstStarts.Add(time.Hour), nil,
		battle(early, firstStarts, sooner), battle(late, secondStarts, secondEnds)).With(openedFirst(secondStarts))

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.MoveArenaEnd, Arena: first, At: sooner, EndsAt: sooner},
	}, plan.ArenasDueAt(firstStarts.Add(time.Hour)))
}

func TestASeasonEndMovedIntoAnArenaBattleMovesItsArenasEnd(t *testing.T) {
	seasonCut := firstStarts.Add(90 * time.Minute)
	cut := season.NewCalendar(season.Snapshot{Number: 0, Length: seasonCut.Sub(season.Origin)}.Restore())
	plan := moments.NewPlan(cut, cutoff, firstStarts.Add(time.Hour), nil,
		battle(early, firstStarts, secondStarts)).With(openedFirst(secondStarts))

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.MoveArenaEnd, Arena: first, At: seasonCut, EndsAt: seasonCut},
	}, plan.ArenasDueAt(firstStarts.Add(time.Hour)))
}

func TestAMoveGoesBeforeTheCloseOfAnArenaBattleThatEndedAlready(t *testing.T) {
	sooner := firstStarts.Add(70 * time.Minute)
	known := moments.NewKnown(moments.Kept{Scored: []moments.RoundID{"season-0/day-23", first}}, moments.ArenasKept{
		Judged: []moments.Judgement{{Round: first, Mode: moments.Arena}}, Opened: []moments.RoundID{first},
		Ends: []moments.ArenaEnd{{Arena: first, EndsAt: secondStarts}},
	})
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, sooner, nil,
		battle(early, firstStarts, sooner), battle(late, secondStarts, secondEnds)).With(known)

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.MoveArenaEnd, Arena: first, At: sooner, EndsAt: sooner},
		{Action: moments.CloseArena, Arena: first, At: sooner, EndsAt: sooner},
	}, plan.ArenasDueAt(sooner.Add(2*time.Second)))
}

func TestAnArenaOpenedBeforeItsEndWasKeptIsToldItOnce(t *testing.T) {
	known := moments.NewKnown(moments.Kept{Scored: []moments.RoundID{"season-0/day-23"}}, moments.ArenasKept{
		Judged: []moments.Judgement{{Round: first, Mode: moments.Arena}}, Opened: []moments.RoundID{first},
	})

	assert.Equal(t, []moments.ArenaCommand{
		{Action: moments.MoveArenaEnd, Arena: first, At: secondStarts, EndsAt: secondStarts},
	}, backToBack(known).ArenasDueAt(firstStarts.Add(time.Hour)), "planet answers the same end as no change")
}

func TestAClosedArenaGetsNoMove(t *testing.T) {
	sooner := firstStarts.Add(70 * time.Minute)
	known := moments.NewKnown(moments.Kept{Scored: []moments.RoundID{"season-0/day-23", first}}, moments.ArenasKept{
		Judged: []moments.Judgement{{Round: first, Mode: moments.Arena}}, Opened: []moments.RoundID{first},
		Closed: []moments.RoundID{first}, Ends: []moments.ArenaEnd{{Arena: first, EndsAt: secondStarts}},
	})
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, sooner, nil,
		battle(early, firstStarts, sooner)).With(known)

	assert.Empty(t, plan.ArenasDueAt(sooner.Add(time.Minute)))
}
