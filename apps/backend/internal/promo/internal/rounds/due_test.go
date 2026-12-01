package rounds_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

func TestTheMailsDueNextAreTheRunningStepsByTheirDueTime(t *testing.T) {
	cyd := rounds.AccountID{15: 3}
	read := facts()
	sale := sales.New(50, now.Add(30*time.Hour))
	read.Sale = &sale
	read.Running = []sequences.Sequence{
		running(ada, 0, now.Add(-time.Hour), now.Add(-time.Hour)),
		running(bob, 1, now.Add(-time.Hour), now.Add(-2*time.Hour)),
		running(cyd, 0, now.Add(5*time.Hour), now.Add(-time.Hour)),
	}

	due := rounds.DueWithin(read, 6*time.Hour)

	assert.Equal(t, []rounds.Due{
		{Account: ada, Scenario: flagWaiting, Step: 0, At: now.Add(time.Hour)},
		{Account: bob, Scenario: flagWaiting, Step: 1, At: now.Add(6 * time.Hour), LastCall: true},
	}, due, "bob's last call on the sale's last day, cyd's first step past the window")

	off := scenarios.TestFlagWaiting()
	off.On = false
	read.Scenarios = facts(off).Scenarios
	assert.Empty(t, rounds.DueWithin(read, 6*time.Hour), "a scenario off holds its sequences")
}
