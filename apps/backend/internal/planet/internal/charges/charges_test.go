package charges

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpproto"
)

func TestSwitchesTakeEffectOnHeldChargesAndGrantsUntilReenabled(t *testing.T) {
	off := proto.Bool(true)
	base := rules.Seeded().Rules.GetCharges()
	switches := map[Kind]*planetv1.ChargeRules{
		KindRefill:        {Refill: &planetv1.RefillRules{Off: off}},
		KindSpreadClicks:  {Spread: &planetv1.SpreadRules{Off: off}},
		KindBomb:          {Bomb: &planetv1.BombRules{Off: off}},
		KindEncloseClicks: {Enclose: &planetv1.EncloseRules{Off: off}},
		KindShields:       {Shield: &planetv1.ShieldRules{Off: off}},
		KindVirus:         {Virus: &planetv1.VirusRules{Off: off}},
		KindMine:          {Mine: &planetv1.MineRules{Off: off}},
		KindRally:         {Rally: &planetv1.RallyRules{Off: off}},
		KindTrap:          {Trap: &planetv1.TrapRules{Off: off}},
	}
	for _, kind := range Kinds {
		t.Run(string(kind), func(t *testing.T) {
			ctx := t.Context()
			store := NewMemoryStore()
			current := RulesOf(base)
			wallet := NewCharges(store, func() Rules { return current })
			before, err := wallet.Grant(ctx, "ada", kind, 1)
			require.NoError(t, err)
			require.Equal(t, 1, before.Kept())

			current = RulesOf(cpproto.Overlay(base, switches[kind]))
			require.NoError(t, current.Validate())
			for _, other := range Kinds {
				assert.Equal(t, other == kind, current.Off(other), other)
			}
			require.ErrorIs(t, wallet.Spend(ctx, "ada", kind), ErrOff)
			assert.Equal(t, before.After, store.Kept("ada"))

			grant, err := wallet.Grant(ctx, "bob", kind, 1)
			require.NoError(t, err)
			assert.Empty(t, grant.Paid)
			fill, err := wallet.Fill(ctx, "bob", []Kind{kind})
			require.NoError(t, err)
			assert.Empty(t, fill.Paid)
			assert.Empty(t, store.Kept("bob"))

			current = RulesOf(base)
			require.NoError(t, wallet.Spend(ctx, "ada", kind))
			assert.Empty(t, store.Kept("ada"))
		})
	}
}
