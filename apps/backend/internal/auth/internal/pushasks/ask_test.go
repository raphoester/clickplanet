package pushasks_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

var (
	day = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	ada = pushasks.AccountID{15: 1}
)

func asked(t *testing.T, snapshots ...pushasks.Snapshot) pushasks.Asked {
	t.Helper()
	kept := make(pushasks.Asked, 0, len(snapshots))
	for _, snapshot := range snapshots {
		ask, err := snapshot.Restore()
		require.NoError(t, err)
		kept = append(kept, ask)
	}
	return kept
}

func step(id byte, step pushasks.Step, at time.Time) pushasks.Snapshot {
	return pushasks.Snapshot{ID: pushasks.AskID{15: id}, Account: ada, Step: step, Device: pushasks.DeviceAndroid, At: at}
}

func TestAnAccountNeverAskedIsShownTheCard(t *testing.T) {
	shown, err := pushasks.Asked{}.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceIPhone, true, day)

	require.NoError(t, err)
	assert.Equal(t, pushasks.Snapshot{
		ID: pushasks.AskID{15: 9}, Account: ada, Step: pushasks.StepShown, Device: pushasks.DeviceIPhone, At: day,
	}, shown.TakeSnapshot())
}

func TestACardClosedWithNoAnswerComesBackOnceOnALaterDay(t *testing.T) {
	once := asked(t, step(1, pushasks.StepShown, day))

	_, err := once.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, true, day.Add(13*time.Hour+59*time.Minute))
	require.ErrorIs(t, err, pushasks.ErrNotAskable, "the same UTC day")

	again, err := once.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, true, day.Add(14*time.Hour))
	require.NoError(t, err)

	once = append(once, again)
	_, err = once.Shown(pushasks.AskID{15: 10}, ada, pushasks.DeviceAndroid, true, day.Add(72*time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNotAskable)
}

func TestAnAccountThatSaidNoIsNeverAskedAgain(t *testing.T) {
	_, err := asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepNo, day)).
		Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, true, day.Add(72*time.Hour))

	require.ErrorIs(t, err, pushasks.ErrNotAskable)
}

func reasked(id byte, at time.Time, kind pushasks.Step) pushasks.Snapshot {
	snapshot := step(id, kind, at)
	snapshot.Reask = true
	return snapshot
}

func TestAYesNoBrowserAnsweredIsAskedOnceMoreOnALaterDay(t *testing.T) {
	fakeDoor := asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepYes, day))

	_, err := fakeDoor.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, true, day.Add(time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNotAskable, "the same UTC day as the yes")

	again, err := fakeDoor.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, true, day.Add(24*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, reasked(9, day.Add(24*time.Hour), pushasks.StepShown), again.TakeSnapshot())

	_, err = fakeDoor.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, false, day.Add(24*time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNotAskable, "a page that asks no browser")

	_, err = append(fakeDoor, again).Shown(pushasks.AskID{15: 10}, ada, pushasks.DeviceAndroid, true, day.Add(72*time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNotAskable, "a single time, answered or not")
}

func TestAYesTheBrowserAnsweredIsNotAskedAgain(t *testing.T) {
	_, err := asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepYes, day), step(3, pushasks.StepDenied, day)).
		Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, true, day.Add(72*time.Hour))

	require.ErrorIs(t, err, pushasks.ErrNotAskable)
}

func TestTheReaskTakesItsOwnAnswerAndTheBrowsers(t *testing.T) {
	kept := asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepYes, day),
		reasked(3, day.Add(24*time.Hour), pushasks.StepShown))

	yes, err := kept.Answered(pushasks.AskID{15: 4}, ada, true, pushasks.DeviceAndroid, day.Add(25*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, reasked(4, day.Add(25*time.Hour), pushasks.StepYes), yes.TakeSnapshot())

	kept = append(kept, yes)
	_, err = kept.Answered(pushasks.AskID{15: 5}, ada, false, pushasks.DeviceAndroid, day.Add(25*time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNotAnswerable)

	granted, err := kept.Permitted(pushasks.AskID{15: 5}, ada, true, pushasks.DeviceAndroid, day.Add(25*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, reasked(5, day.Add(25*time.Hour), pushasks.StepGranted), granted.TakeSnapshot())

	_, err = append(kept, granted).Permitted(pushasks.AskID{15: 6}, ada, false, pushasks.DeviceAndroid, day.Add(25*time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNoYes, "told once")
}

func TestOnlyAYesTakesTheBrowsersAnswer(t *testing.T) {
	for _, kept := range []pushasks.Asked{
		{},
		asked(t, step(1, pushasks.StepShown, day)),
		asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepNo, day)),
		asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepYes, day),
			reasked(3, day.Add(24*time.Hour), pushasks.StepShown), reasked(4, day.Add(24*time.Hour), pushasks.StepNo)),
	} {
		_, err := kept.Permitted(pushasks.AskID{15: 9}, ada, true, pushasks.DeviceAndroid, day.Add(48*time.Hour))

		require.ErrorIs(t, err, pushasks.ErrNoYes, len(kept))
	}

	denied, err := asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepYes, day)).
		Permitted(pushasks.AskID{15: 9}, ada, false, pushasks.DeviceIPhone, day)
	require.NoError(t, err)
	assert.Equal(t, pushasks.StepDenied, denied.TakeSnapshot().Step)
	assert.False(t, denied.TakeSnapshot().Reask)
}

func TestTheAnswerToTheCardShownIsKept(t *testing.T) {
	shown := asked(t, step(1, pushasks.StepShown, day))

	yes, err := shown.Answered(pushasks.AskID{15: 2}, ada, true, pushasks.DeviceDesktop, day.Add(time.Minute))
	require.NoError(t, err)
	no, err := shown.Answered(pushasks.AskID{15: 3}, ada, false, pushasks.DeviceDesktop, day.Add(time.Minute))
	require.NoError(t, err)

	assert.Equal(t, pushasks.StepYes, yes.TakeSnapshot().Step)
	assert.Equal(t, pushasks.StepNo, no.TakeSnapshot().Step)
}

func TestOnlyACardShownAndNotAnsweredTakesAnAnswer(t *testing.T) {
	_, err := pushasks.Asked{}.Answered(pushasks.AskID{15: 2}, ada, true, pushasks.DeviceAndroid, day)
	require.ErrorIs(t, err, pushasks.ErrNotAnswerable)

	_, err = asked(t, step(1, pushasks.StepShown, day), step(2, pushasks.StepNo, day)).
		Answered(pushasks.AskID{15: 3}, ada, true, pushasks.DeviceAndroid, day)
	require.ErrorIs(t, err, pushasks.ErrNotAnswerable)
}

func TestAStepNamesAnAccountAKnownStepAndDevice(t *testing.T) {
	_, err := pushasks.Asked{}.Shown(pushasks.AskID{15: 9}, pushasks.AccountID{}, pushasks.DeviceAndroid, true, day)
	require.ErrorIs(t, err, pushasks.ErrInvalidAsk)

	_, err = pushasks.Asked{}.Shown(pushasks.AskID{15: 9}, ada, "ipad", true, day)
	require.ErrorIs(t, err, pushasks.ErrInvalidAsk)

	_, err = pushasks.Snapshot{ID: pushasks.AskID{15: 9}, Step: "maybe", Device: pushasks.DeviceOther, At: day}.Restore()
	require.ErrorIs(t, err, pushasks.ErrInvalidAsk)
}

func TestAnAnonymizedStepKeepsAllButTheAccount(t *testing.T) {
	kept := asked(t, step(1, pushasks.StepYes, day))

	anonymized := pushasks.AllAnonymized(kept)

	assert.Equal(t, []pushasks.Snapshot{{
		ID: pushasks.AskID{15: 1}, Step: pushasks.StepYes, Device: pushasks.DeviceAndroid, At: day,
	}}, []pushasks.Snapshot{anonymized[0].TakeSnapshot()})
}
