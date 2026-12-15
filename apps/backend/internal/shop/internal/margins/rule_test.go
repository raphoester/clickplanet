package margins_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/margins"
)

func worstCase(t *testing.T) margins.Rule {
	t.Helper()
	rule, err := margins.Snapshot{FixedCents: 26, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 50}.Restore()
	require.NoError(t, err)
	return rule
}

func TestAChargeLeavesMoneyOnlyAboveItsVATAndFee(t *testing.T) {
	rule := worstCase(t)
	// 36/1.27 = 28.35, less 26 and 2.03: 0.31 left. 35/1.27 = 27.56, less 26 and 1.98: nothing left.
	assert.True(t, rule.Leaves(36))
	assert.False(t, rule.Leaves(35))
	assert.False(t, rule.Leaves(0))
}

func TestTheFloorIsStripesMinimumOrTheFirstChargeThatLeavesMoney(t *testing.T) {
	assert.Equal(t, uint32(50), worstCase(t).Floor())
	rule, err := margins.Snapshot{FixedCents: 26, PercentBasisPoints: 565, VATPercent: 27, MinimumCents: 1}.Restore()
	require.NoError(t, err)
	assert.Equal(t, uint32(36), rule.Floor())
	assert.False(t, rule.Allows(35))
	assert.True(t, rule.Allows(36))
	assert.False(t, worstCase(t).Allows(49))
}

func TestARuleThatNoChargeCanMeetIsRefused(t *testing.T) {
	for name, s := range map[string]margins.Snapshot{
		"no minimum":                     {FixedCents: 25, PercentBasisPoints: 150, VATPercent: 20},
		"all VAT":                        {FixedCents: 25, PercentBasisPoints: 150, VATPercent: 100, MinimumCents: 50},
		"a fee as big as VAT's leftover": {FixedCents: 25, PercentBasisPoints: 7875, VATPercent: 27, MinimumCents: 50},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := s.Restore()
			require.ErrorIs(t, err, margins.ErrInvalid)
		})
	}
}
