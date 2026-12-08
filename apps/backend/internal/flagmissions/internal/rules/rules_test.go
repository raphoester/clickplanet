package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/rules"
)

func TestRulesThatCannotPlaySayWhichNumbers(t *testing.T) {
	_, err := rules.RulesOf(&flagmissionsv1.Rules{
		GoalPercent: 0, LeastGoal: 250, MostGoal: 5_000, FewestPoints: 3, MostPoints: 10,
	})

	require.ErrorIs(t, err, rules.ErrInvalidRules)
	assert.ErrorContains(t, err, "these numbers cannot size a flag mission: goalPercent is 0")
}

func TestNoFlagMissionNumbersCannotPlay(t *testing.T) {
	_, err := rules.RulesOf(&flagmissionsv1.Rules{})

	assert.ErrorIs(t, err, rules.ErrInvalidRules)
}
