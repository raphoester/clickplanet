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
	shown, err := pushasks.Asked{}.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceIPhone, day)

	require.NoError(t, err)
	assert.Equal(t, pushasks.Snapshot{
		ID: pushasks.AskID{15: 9}, Account: ada, Step: pushasks.StepShown, Device: pushasks.DeviceIPhone, At: day,
	}, shown.TakeSnapshot())
}

func TestACardClosedWithNoAnswerComesBackOnceOnALaterDay(t *testing.T) {
	once := asked(t, step(1, pushasks.StepShown, day))

	_, err := once.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, day.Add(13*time.Hour+59*time.Minute))
	require.ErrorIs(t, err, pushasks.ErrNotAskable, "the same UTC day")

	again, err := once.Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, day.Add(14*time.Hour))
	require.NoError(t, err)

	once = append(once, again)
	_, err = once.Shown(pushasks.AskID{15: 10}, ada, pushasks.DeviceAndroid, day.Add(72*time.Hour))
	require.ErrorIs(t, err, pushasks.ErrNotAskable)
}

func TestAnAnsweredAccountIsNeverAskedAgain(t *testing.T) {
	for _, answer := range []pushasks.Step{pushasks.StepYes, pushasks.StepNo} {
		_, err := asked(t, step(1, pushasks.StepShown, day), step(2, answer, day)).
			Shown(pushasks.AskID{15: 9}, ada, pushasks.DeviceAndroid, day.Add(72*time.Hour))

		require.ErrorIs(t, err, pushasks.ErrNotAskable, answer)
	}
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
	_, err := pushasks.Asked{}.Shown(pushasks.AskID{15: 9}, pushasks.AccountID{}, pushasks.DeviceAndroid, day)
	require.ErrorIs(t, err, pushasks.ErrInvalidAsk)

	_, err = pushasks.Asked{}.Shown(pushasks.AskID{15: 9}, ada, "ipad", day)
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
