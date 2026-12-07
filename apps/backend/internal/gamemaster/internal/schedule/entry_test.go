package schedule_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
)

var now = finale.Add(-time.Hour)

const words schedule.Description = "Triple points. A bonus box every minute."

func draft(set schedule.SetName, startsAt, endsAt time.Time, priority schedule.Priority) schedule.Draft {
	return schedule.Draft{
		Set: set, Kind: schedule.Battle, Description: words, StartsAt: startsAt, EndsAt: endsAt, Priority: priority, Times: 3,
	}
}

func TestADraftIsRefusedWithEveryReason(t *testing.T) {
	long := draft("Calm!", now, now.Add(-time.Minute), 0)
	long.Description = schedule.Description(strings.Repeat("x", schedule.MaxDescription+1))

	_, err := schedule.NewEntry(id(1), long, now)

	require.ErrorIs(t, err, schedule.ErrInvalidEntry)
	require.ErrorIs(t, err, schedule.ErrLongDescription)
	assert.Contains(t, err.Error(), `"Calm!" is no rule set's name`)
	assert.Contains(t, err.Error(), "the description is too long: 301 characters, at most 300")
	assert.Contains(t, err.Error(), "not after now")
	assert.Contains(t, err.Error(), "not after its start")
}

func TestADescriptionIsCountedInCharactersAndMayBeEmpty(t *testing.T) {
	for _, description := range []schedule.Description{"", schedule.Description(strings.Repeat("é", schedule.MaxDescription))} {
		fits := draft("calm", finale, battleEnds, 1)
		fits.Description = description

		_, err := schedule.NewEntry(id(1), fits, now)

		require.NoError(t, err)
	}
}

func TestAnEntryOfAKindNobodyKnowsIsRefused(t *testing.T) {
	for _, kind := range []schedule.Kind{"", "siege"} {
		unknown := draft("calm", finale, battleEnds, 1)
		unknown.Kind = kind

		_, err := schedule.NewEntry(id(1), unknown, now)

		require.ErrorIs(t, err, schedule.ErrUnknownKind, "%q", kind)
		assert.NotErrorIs(t, err, schedule.ErrInvalidEntry)
	}
}

func TestABattleScoresOneToTenTimesAndAPlainEntryNone(t *testing.T) {
	for _, refused := range []struct {
		kind  schedule.Kind
		times schedule.Times
	}{{schedule.Battle, 0}, {schedule.Battle, 11}, {schedule.Plain, 1}} {
		asked := draft("calm", finale, battleEnds, 1)
		asked.Kind, asked.Times = refused.kind, refused.times

		_, err := schedule.NewEntry(id(1), asked, now)

		require.ErrorIs(t, err, schedule.ErrInvalidEntry, "%s × %d", refused.kind, refused.times)
	}
	for _, times := range []schedule.Times{1, 10} {
		asked := draft("calm", finale, battleEnds, 1)
		asked.Times = times

		_, err := schedule.NewEntry(id(1), asked, now)

		require.NoError(t, err)
	}
}

func TestAnyPriorityIsScheduled(t *testing.T) {
	_, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 0), now)

	require.NoError(t, err)
}

func TestAnEntryWithNoEndIsRefused(t *testing.T) {
	_, err := schedule.NewEntry(id(1), draft("calm", finale, time.Time{}, 1), now)

	require.ErrorIs(t, err, schedule.ErrInvalidEntry)
}

func TestAnEntryThatStartedNeitherChangesNorGoes(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)

	require.NoError(t, made.Changeable(finale.Add(-time.Nanosecond)))
	require.ErrorIs(t, made.Changeable(finale), schedule.ErrStarted, "at its start")
	require.ErrorIs(t, made.Changeable(battleEnds.Add(time.Hour)), schedule.ErrStarted, "and once it ended")
	_, err = made.Edited(draft("calm", battleEnds, battleEnds.Add(time.Hour), 1), finale.Add(time.Minute))
	require.ErrorIs(t, err, schedule.ErrStarted)
}

func TestARunningEntryMayEndSooner(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)
	running := finale.Add(30 * time.Minute)

	ended, err := made.Edited(draft("calm", finale, running.Add(time.Minute), 1), running)

	require.NoError(t, err)
	assert.Equal(t, schedule.EntrySnapshot{
		ID: id(1), Set: "calm", Kind: schedule.Battle, Description: words, StartsAt: finale, EndsAt: running.Add(time.Minute),
		Priority: 1, Times: 3, MadeAt: now,
	}, ended.TakeSnapshot(), "it keeps its place in a tie")
}

func TestARunningEntryEndsNeitherLaterNorInThePastNorChangesAnythingElse(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)
	running := finale.Add(30 * time.Minute)

	for name, asked := range map[string]schedule.Draft{
		"later":       draft("calm", finale, battleEnds.Add(time.Minute), 1),
		"in the past": draft("calm", finale, running.Add(-time.Minute), 1),
	} {
		_, err := made.Edited(asked, running)
		require.ErrorIs(t, err, schedule.ErrInvalidEntry, name)
	}
	_, err = made.Edited(draft("rush", finale, running.Add(time.Minute), 1), running)
	require.ErrorIs(t, err, schedule.ErrStarted, "another set")
	_, err = made.Edited(draft("calm", finale, running.Add(time.Minute), 2), running)
	require.ErrorIs(t, err, schedule.ErrStarted, "another priority")
	_, err = made.Edited(draft("calm", finale, battleEnds, 1), running)
	require.ErrorIs(t, err, schedule.ErrStarted, "the same end is no change")
	_, err = made.Edited(draft("calm", finale, battleEnds.Add(-time.Minute), 1), battleEnds)
	require.ErrorIs(t, err, schedule.ErrStarted, "once it ended")
}

func TestARunningEntryMayEndNow(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)
	running := finale.Add(30 * time.Minute)

	ended, err := made.Edited(draft("calm", finale, running, 1), running)

	require.NoError(t, err)
	assert.Equal(t, running, ended.TakeSnapshot().EndsAt)
}

func TestAFinishedBattleEndsAtTheTimeAsked(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)
	running := finale.Add(30 * time.Minute)

	ended, moved, err := made.Finished(running.Add(30*time.Second), running)

	require.NoError(t, err)
	assert.True(t, moved)
	assert.Equal(t, running.Add(30*time.Second), ended.TakeSnapshot().EndsAt)
}

func TestAFinishedBattleThatEndsByThenAlreadyStaysAsItIs(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)

	for name, endsAt := range map[string]time.Time{"at its end": battleEnds, "after it": battleEnds.Add(time.Minute)} {
		ended, moved, err := made.Finished(endsAt, finale.Add(30*time.Minute))
		require.NoError(t, err, name)
		assert.False(t, moved, name)
		assert.Equal(t, battleEnds, ended.TakeSnapshot().EndsAt, name)
	}
}

func TestAFinishedBattleWhoseTimePassedEndsNow(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)
	late := finale.Add(30 * time.Minute)

	ended, moved, err := made.Finished(late.Add(-time.Minute), late)

	require.NoError(t, err)
	assert.True(t, moved)
	assert.Equal(t, late, ended.TakeSnapshot().EndsAt, "the earliest end the schedule allows")
}

func TestAnEntryThatDoesNotRunIsNotFinished(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)

	_, _, err = made.Finished(finale.Add(-time.Minute), finale.Add(-2*time.Minute))

	require.ErrorIs(t, err, schedule.ErrInvalidEntry)
}

func TestARunningEntryMayChangeItsPointsAndWordsAndNothingElse(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)
	running := finale.Add(30 * time.Minute)
	asked := draft("calm", finale, battleEnds, 1)
	asked.Times, asked.Description = 10, "Points ×10."

	rescored, err := made.Edited(asked, running)

	require.NoError(t, err)
	assert.Equal(t, schedule.EntrySnapshot{
		ID: id(1), Set: "calm", Kind: schedule.Battle, Description: "Points ×10.", StartsAt: finale, EndsAt: battleEnds,
		Priority: 1, Times: 10, MadeAt: now,
	}, rescored.TakeSnapshot(), "it keeps its place in a tie")

	tooMany := asked
	tooMany.Times = schedule.MaxTimes + 1
	_, err = made.Edited(tooMany, running)
	require.ErrorIs(t, err, schedule.ErrInvalidEntry, "its points are checked as any battle's")
	elsewhere := asked
	elsewhere.Set = "rush"
	_, err = made.Edited(elsewhere, running)
	require.ErrorIs(t, err, schedule.ErrStarted, "and its set stays")
	_, err = made.Edited(asked, battleEnds)
	require.ErrorIs(t, err, schedule.ErrStarted, "once it ended")
}

func TestAnEditIsCheckedAsANewEntry(t *testing.T) {
	made, err := schedule.NewEntry(id(1), draft("calm", finale, battleEnds, 1), now)
	require.NoError(t, err)

	_, err = made.Edited(draft("calm", now.Add(-time.Minute), battleEnds, 1), now)

	require.ErrorIs(t, err, schedule.ErrInvalidEntry, "it would start in the past")
}
