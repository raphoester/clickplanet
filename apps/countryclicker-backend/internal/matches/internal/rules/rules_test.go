package rules_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func defaults() rules.Rules {
	return rules.Rules{
		Seats: 12, SeatsPerNation: 3, Length: 10 * time.Minute, Countdown: time.Minute, RematchCountdown: 20 * time.Second,
		ClicksPerSec: 4, ClickBurst: 8, Bots: rules.Normal, NearKm: 1500,
	}
}

func TestTheDefaultsPlayFourNations(t *testing.T) {
	require.NoError(t, defaults().Validate())
	assert.Equal(t, 4, defaults().Nations())
}

func TestSeatsThatDoNotSplitIntoNationsAreRefused(t *testing.T) {
	r := defaults()
	r.Seats = 10
	require.Error(t, r.Validate())

	r.Seats, r.SeatsPerNation = 3, 3
	require.Error(t, r.Validate())
}

func TestAnUnknownDifficultyIsRefused(t *testing.T) {
	r := defaults()
	r.Bots = "brutal"
	require.Error(t, r.Validate())
}

func TestAHarderBotClicksMoreOften(t *testing.T) {
	easy, err := rules.Easy.Interval()
	require.NoError(t, err)
	hard, err := rules.Hard.Interval()
	require.NoError(t, err)
	assert.Less(t, hard, easy)
}

func TestARematchKeepsTheRulesWithItsOwnCountdown(t *testing.T) {
	r := defaults()

	rematch := r.Rematch()

	assert.Equal(t, 20*time.Second, rematch.Countdown)
	rematch.Countdown = r.Countdown
	assert.Equal(t, r, rematch)
}

func TestANegativeRematchCountdownIsRefused(t *testing.T) {
	r := defaults()
	r.RematchCountdown = -time.Second

	require.Error(t, r.Validate())
}
