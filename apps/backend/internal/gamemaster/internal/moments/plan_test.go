package moments_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
)

var (
	cutoff     = season.Cutoff(21 * time.Hour)
	seasonEnds = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)
	finaleAt   = seasonEnds.Add(-2 * time.Hour)
	rush       = season.Finale{Length: 2 * time.Hour, Set: "rush", Description: "Triple points.", Times: 3}
	early      = schedule.EntryID(uuid.UUID{15: 1})
	late       = schedule.EntryID(uuid.UUID{15: 2})
	last       = schedule.EntryID(uuid.UUID{15: 3})
)

func calendar(finale season.Finale) season.Calendar {
	return season.NewCalendar(season.Snapshot{Number: 0, Length: seasonEnds.Sub(season.Origin), Finale: finale}.Restore())
}

func battle(id schedule.EntryID, startsAt, endsAt time.Time) schedule.Entry {
	return schedule.EntrySnapshot{ID: id, Set: "rush", Kind: schedule.Battle, StartsAt: startsAt, EndsAt: endsAt, Times: 2}.Restore()
}

func at(day, hour int) time.Time {
	return time.Date(2026, 10, day, hour, 0, 0, 0, time.UTC)
}

func TestASeasonWithNoFinaleClosesWithNoTiebreak(t *testing.T) {
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, seasonEnds, nil)

	ended, err := plan.BookClosed("season-0", seasonEnds)

	require.NoError(t, err)
	assert.Equal(t, moments.SeasonEnded{Season: 0, Book: "season-0", EndedAt: seasonEnds}, ended)
	assert.Equal(t, moments.RoundID(""), plan.DueAt(seasonEnds)[len(plan.DueAt(seasonEnds))-1].Tiebreak)
}

func TestABattleThatRunsToTheSeasonsEndIsCutThereAndIsNoFinale(t *testing.T) {
	plan := moments.NewPlan(calendar(season.Finale{}), cutoff, finaleAt, nil, battle(early, finaleAt, seasonEnds.Add(time.Hour)))

	cut, ok := plan.BattleOf(early)

	require.True(t, ok)
	assert.Equal(t, seasonEnds, cut.EndsAt)
	assert.False(t, cut.EndsSeason)
	assert.Equal(t, moments.RoundID(early.String()), cut.Round())
	_, ok = plan.FinaleAt(finaleAt)
	assert.False(t, ok)
}

func TestTheFinaleIsTheSeasonsBattleNamedByItsSeason(t *testing.T) {
	plan := moments.NewPlan(calendar(rush), cutoff, finaleAt, nil, battle(early, finaleAt.Add(-5*time.Hour), finaleAt.Add(-3*time.Hour)))

	finale, ok := plan.FinaleAt(finaleAt)

	require.True(t, ok)
	want := moments.Battle{
		Season: 0, Number: 2, Times: 3, Description: "Triple points.", StartsAt: finaleAt, EndsAt: seasonEnds, EndsSeason: true,
		Set: rush.Set,
	}
	assert.Equal(t, want, finale)
	assert.Equal(t, moments.RoundID("season-0/finale"), finale.Round())
	_, ok = plan.FinaleAt(finaleAt.Add(-time.Second))
	assert.False(t, ok, "it has not started")
	_, ok = plan.BattleOf(schedule.EntryID{})
	assert.False(t, ok, "the finale is no entry's")
	assert.Equal(t, []moments.Battle{want}, plan.FinalesAfter(finaleAt.Add(-time.Second)))
	assert.Empty(t, plan.FinalesAfter(finaleAt))

	ended, err := plan.RoundEnded("season-0/finale", seasonEnds)
	require.NoError(t, err)
	assert.Equal(t, moments.BattleEnded{Battle: want, EndedAt: seasonEnds}, ended)

	closed, err := plan.BookClosed("season-0", seasonEnds)
	require.NoError(t, err)
	assert.Equal(t, moments.SeasonEnded{
		Season: 0, Book: "season-0", Finale: "season-0/finale", FinaleBattle: &moments.BattleEnded{Battle: want, EndedAt: seasonEnds},
		EndedAt: seasonEnds,
	}, closed)
}

func TestTheBattleAtATimeIsTheOneThatRunsTheFinaleIncluded(t *testing.T) {
	plan := moments.NewPlan(calendar(rush), cutoff, at(30, 18), nil, battle(early, at(30, 18), at(30, 21)))

	_, ok := plan.BattleAt(at(30, 18).Add(-time.Second))
	assert.False(t, ok, "it has not started")
	running, ok := plan.BattleAt(at(30, 18))
	require.True(t, ok)
	assert.Equal(t, moments.RoundID(early.String()), running.Round())
	_, ok = plan.BattleAt(at(30, 21))
	assert.False(t, ok, "it ended")
	finale, ok := plan.BattleAt(seasonEnds.Add(-time.Second))
	require.True(t, ok)
	assert.Equal(t, moments.RoundID("season-0/finale"), finale.Round())
	_, ok = plan.BattleAt(seasonEnds)
	assert.False(t, ok, "the season ended")
}

func TestTheFinaleOfASeasonWithNoneNamesNothing(t *testing.T) {
	_, err := moments.NewPlan(calendar(season.Finale{}), cutoff, seasonEnds, nil).RoundEnded("season-0/finale", seasonEnds)

	require.ErrorIs(t, err, moments.ErrUnknownRound)
}

func TestADayKeepsWhatTheBattlesAtItsStartAndItsEndLeaveIt(t *testing.T) {
	plan := moments.NewPlan(calendar(rush), cutoff, at(30, 17), nil, battle(early, at(30, 18), at(30, 21)), battle(late, at(30, 21), at(30, 23)))

	before, ok := plan.DayAt(at(30, 17))
	require.True(t, ok)
	assert.Equal(t, season.Day{Season: 0, Number: 23, StartsAt: at(29, 21), EndsAt: at(30, 18)}, before)
	_, ok = plan.DayAt(at(30, 18))
	assert.False(t, ok, "the battle that ends at the cutoff runs")
	_, ok = plan.DayAt(at(30, 22))
	assert.False(t, ok, "the battle that starts at the cutoff runs")
	after, ok := plan.DayAt(at(30, 23))
	require.True(t, ok)
	assert.Equal(t, season.Day{Season: 0, Number: 24, StartsAt: at(30, 23), EndsAt: at(31, 21)}, after)
	assert.Len(t, plan.DaysOf(0), 24)
	assert.Contains(t, plan.DueAt(at(30, 18)), moments.Command{
		Action: moments.CloseRound, Book: "season-0", Round: "season-0/day-23", At: at(30, 18),
	})
}

func TestABattleEndedEarlyGivesTheRestOfItsDayToTheDayAfter(t *testing.T) {
	endedAt := at(30, 19).Add(10 * time.Minute)
	// The battle of 18:00 to 21:00, its end moved to 19:10 while it ran, planned at 19:00.
	ended := battle(early, at(30, 18), endedAt)
	plan := moments.NewPlan(calendar(rush), cutoff, at(30, 19), nil, ended)

	before, ok := plan.DayAt(at(30, 17))
	require.True(t, ok)
	assert.Equal(t, season.Day{Season: 0, Number: 23, StartsAt: at(29, 21), EndsAt: at(30, 18)}, before)
	_, ok = plan.DayAt(at(30, 19))
	assert.False(t, ok, "the battle runs")
	after, ok := plan.DayAt(endedAt)
	require.True(t, ok)
	assert.Equal(t, season.Day{Season: 0, Number: 24, StartsAt: endedAt, EndsAt: at(31, 21)}, after)
	assert.Len(t, plan.DaysOf(0), 24)
	due := plan.DueAt(endedAt)
	assert.Contains(t, due, moments.Command{
		Action: moments.CloseRound, Book: "season-0", Round: moments.BattleRoundOf(early), At: endedAt,
	})
	assert.Contains(t, due, moments.Command{
		Action: moments.OpenRound, Book: "season-0", Round: "season-0/day-24", Times: 1, At: endedAt,
		Ranking: moments.RankedByHeldAndGain,
	})
	require.NoError(t, plan.Clashes(at(30, 19)), "it started, so it may end off the cutoff")
	require.ErrorIs(t, moments.NewPlan(calendar(rush), cutoff, at(30, 17), nil, ended).Clashes(at(30, 17)), moments.ErrOffCutoff,
		"a battle to come may not")
}

func TestABattleToComeInsideADayLeavesTheDayWhole(t *testing.T) {
	// The battle of 18:00 to 20:00, inside day 23, planned at 17:00: Clashes refuses it at a save, but a schedule kept
	// from before the rule may hold it. It has not run, so it did not end early, and the days keep their cutoffs.
	plan := moments.NewPlan(calendar(rush), cutoff, at(30, 17), nil, battle(early, at(30, 18), at(30, 20)))

	day, ok := plan.DayAt(at(30, 17))
	require.True(t, ok)
	assert.Equal(t, season.Day{Season: 0, Number: 23, StartsAt: at(29, 21), EndsAt: at(30, 21)}, day)
	assert.Equal(t, season.Day{Season: 0, Number: 24, StartsAt: at(30, 21), EndsAt: at(31, 21)}, plan.DaysOf(0)[23])
	assert.NotContains(t, plan.DueAt(at(30, 18)), moments.Command{
		Action: moments.CloseRound, Book: "season-0", Round: "season-0/day-23", At: at(30, 18),
	})

	started := moments.NewPlan(calendar(rush), cutoff, at(30, 18), nil, battle(early, at(30, 18), at(30, 20)))
	assert.Equal(t, []season.Day{
		{Season: 0, Number: 23, StartsAt: at(29, 21), EndsAt: at(30, 18)},
		{Season: 0, Number: 24, StartsAt: at(30, 20), EndsAt: at(31, 21)},
	}, started.DaysOf(0)[22:], "once it runs it is cut as one ended early")
}

func TestBattlesThatFitBetweenTheDaysClashWithNothing(t *testing.T) {
	plan := moments.NewPlan(calendar(rush), cutoff, at(29, 12), nil,
		battle(early, at(30, 18), at(30, 21)), battle(late, at(30, 21), at(30, 23)), battle(last, at(31, 18), finaleAt),
		battle(schedule.EntryID(uuid.UUID{15: 4}), seasonEnds, seasonEnds.Add(time.Hour)),
		schedule.EntrySnapshot{Kind: schedule.Plain, StartsAt: finaleAt, EndsAt: seasonEnds}.Restore(),
	)

	require.NoError(t, plan.Clashes(at(29, 12)), "a plain entry plays under the finale, and a battle after the season is none")
	require.NoError(t, moments.NewPlan(calendar(season.Finale{}), cutoff, at(29, 12), nil, battle(early, at(28, 14), at(28, 16))).Clashes(at(29, 12)),
		"a battle that ended is not judged")
}

func TestABattleThatDoesNotFitBetweenTheDaysClashes(t *testing.T) {
	for name, c := range map[string]struct {
		battles []schedule.Entry
		want    error
	}{
		"at no cutoff":         {battles: []schedule.Entry{battle(early, at(30, 14), at(30, 16))}, want: moments.ErrOffCutoff},
		"over another battle":  {battles: []schedule.Entry{battle(early, at(30, 18), at(30, 21)), battle(late, at(30, 20), at(30, 21))}, want: moments.ErrOverlap},
		"over a whole day":     {battles: []schedule.Entry{battle(early, at(29, 21), at(30, 22))}, want: moments.ErrDayTaken},
		"two over a whole day": {battles: []schedule.Entry{battle(early, at(29, 21), at(30, 9)), battle(late, at(30, 9), at(30, 21))}, want: moments.ErrDayTaken},
	} {
		t.Run(name, func(t *testing.T) {
			err := moments.NewPlan(calendar(season.Finale{}), cutoff, at(29, 12), nil, c.battles...).Clashes(at(29, 12))

			require.ErrorIs(t, err, c.want)
		})
	}
}

func TestASeasonIsSealedOnceTheMapOfTheSeasonAfterItIsReset(t *testing.T) {
	seasons := season.NewCalendar(
		season.Snapshot{Number: 0, Length: seasonEnds.Sub(season.Origin), Finale: rush}.Restore(),
		season.Snapshot{Number: 1, Break: time.Hour, Length: 28 * 24 * time.Hour}.Restore(),
		season.Snapshot{Number: 2, Length: 28 * 24 * time.Hour}.Restore(),
	)
	plan := moments.NewPlan(seasons, cutoff, seasonEnds.Add(30*24*time.Hour), nil)

	unsealed := plan.With(moments.NewKnown(moments.Kept{Closed: []moments.BookID{"season-0"}}, moments.ArenasKept{}))
	sealed := plan.With(moments.NewKnown(moments.Kept{Reset: []moments.BookID{"season-1"}}, moments.ArenasKept{}))

	assert.Empty(t, unsealed.Sealed(), "a revert still reaches an ended season until the map is reset")
	require.Len(t, sealed.Sealed(), 1)
	assert.Equal(t, season.Number(0), sealed.Sealed()[0].Number)
	assert.Equal(t, seasonEnds, sealed.Sealed()[0].EndsAt)
}

func TestScoringWindowFollowsTheRoundEvenWhenTheBattleChanges(t *testing.T) {
	now := at(30, 12)
	dayEnd := at(30, 17).Add(13 * time.Minute)
	daily := season.Cutoff(17*time.Hour + 13*time.Minute)
	plan := moments.NewPlan(calendar(rush), daily, now, nil)
	assert.Equal(t, dayEnd, plan.ScoringAt(now).DayEndsAt)
	shift := at(30, 15)
	plan = moments.NewPlan(calendar(rush), daily, now, nil, battle(early, shift, dayEnd))
	assert.Equal(t, shift, plan.ScoringAt(now).DayEndsAt)
	assert.Zero(t, plan.ScoringAt(shift).DayEndsAt)
	assert.Equal(t, dayEnd, plan.ScoringAt(shift).RoundEndsAt)
	assert.Equal(t, dayEnd.Add(24*time.Hour), plan.ScoringAt(dayEnd).DayEndsAt)
	earlier := at(30, 16)
	plan = moments.NewPlan(calendar(rush), daily, earlier, nil, battle(early, shift, earlier))
	assert.Equal(t, dayEnd.Add(24*time.Hour), plan.ScoringAt(earlier).DayEndsAt)
	assert.Zero(t, plan.ScoringAt(finaleAt).DayEndsAt)
	assert.Equal(t, seasonEnds, plan.ScoringAt(finaleAt).RoundEndsAt)
	assert.Zero(t, plan.ScoringAt(seasonEnds))
}

func TestScoringDayWaitsForPreviousCloseAndTheReset(t *testing.T) {
	seasons := season.NewCalendar(
		season.Snapshot{Number: 0, Length: seasonEnds.Sub(season.Origin)}.Restore(),
		season.Snapshot{Number: 1, Break: time.Hour, Length: 28 * 24 * time.Hour}.Restore(),
	)
	now := seasonEnds.Add(2 * time.Hour)
	plan := moments.NewPlan(seasons, cutoff, now, nil)
	known := moments.Kept{}
	read := func() moments.ScoringWindow {
		return plan.With(moments.NewKnown(known, moments.ArenasKept{})).ScoringAt(now)
	}
	require.Equal(t, "season-1", read().ResetID)
	require.Zero(t, read().DayEndsAt)
	known.Reset = []moments.BookID{"season-1"}
	require.Zero(t, read().DayEndsAt)
	known.Closed = []moments.BookID{"season-0"}
	require.NotZero(t, read().DayEndsAt)
}
