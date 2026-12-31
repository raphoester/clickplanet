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
			upgrade, err := wallet.Expand(ctx, "bob", kind, 1)
			require.NoError(t, err)
			assert.Equal(t, upgrade.Before, upgrade.After)
			assert.Empty(t, store.Kept("bob"))

			current = RulesOf(base)
			require.NoError(t, wallet.Spend(ctx, "ada", kind))
			assert.Empty(t, store.Kept("ada"))
		})
	}
}

func TestExtraSpaceFillsOnlyFromOrdinaryGrantsAndSurvivesSmallerRules(t *testing.T) {
	ctx := t.Context()
	rules := TestRules()
	rules.Shield.Held = 60
	wallet := NewCharges(NewMemoryStore(), func() Rules { return rules })
	for _, kind := range []Kind{KindShields, KindSpreadClicks} {
		for level := 1; level <= 2; level++ {
			gain, err := wallet.Expand(ctx, "ada", kind, level)
			require.NoError(t, err)
			assert.Empty(t, gain.Paid)
			assert.Zero(t, gain.Count(kind))
		}
	}

	_, err := wallet.Grant(ctx, "ada", KindShields, 12)
	require.NoError(t, err)
	filled, err := wallet.Fill(ctx, "ada", []Kind{KindShields, KindSpreadClicks})
	require.NoError(t, err)
	assert.Equal(t, Held{Shields: 60, SpreadClicks: 16, ShieldStorageLevel: 2, SpreadStorageLevel: 2}, filled.After)
	extra := map[Kind]int{KindShields: 6, KindSpreadClicks: 4}
	for _, kind := range Kinds {
		gain, err := wallet.Grant(ctx, "ada", kind, 100)
		require.NoError(t, err)
		assert.Equal(t, rules.Size(kind)+extra[kind], gain.After.Count(kind), kind)
		other, err := wallet.Grant(ctx, "bob", kind, 100)
		require.NoError(t, err)
		assert.Equal(t, rules.Size(kind), other.After.Count(kind), kind)
	}

	rules.Shield.Held, rules.Spread.Clicks = 12, 4
	filled, err = wallet.Fill(ctx, "ada", Kinds)
	require.NoError(t, err)
	assert.Zero(t, filled.Kept())
	assert.Equal(t, 66, filled.After.Shields)
	assert.Equal(t, 20, filled.After.SpreadClicks)
}

func TestCapacityCanExpandAFullStackUnlessItIsOffOrUnlimited(t *testing.T) {
	ctx := t.Context()
	rules := TestRules()
	hands := NewMemoryStore()
	wallet := NewCharges(hands, func() Rules { return rules })
	hands.Keep("ada", Held{Shields: 30, SpreadClicks: 16})
	rules.Shield.Off, rules.Spread.Off = true, true
	for _, kind := range []Kind{KindShields, KindSpreadClicks} {
		gain, err := wallet.Expand(ctx, "ada", kind, 1)
		require.NoError(t, err)
		assert.Equal(t, gain.Before, gain.After)
	}
	rules.Shield.Off, rules.Spread.Off, rules.Spread.Unlimited = false, false, true
	gain, err := wallet.Expand(ctx, "ada", KindSpreadClicks, 1)
	require.NoError(t, err)
	assert.Equal(t, gain.Before, gain.After)
	rules.Enclose.Unlimited = true
	gain, err = wallet.Expand(ctx, "ada", KindEncloseClicks, 1)
	require.NoError(t, err)
	assert.Equal(t, gain.Before, gain.After)
	gain, err = wallet.Expand(ctx, "ada", KindShields, 1)
	require.NoError(t, err)
	assert.Equal(t, Held{Shields: 30, SpreadClicks: 16, ShieldStorageLevel: 1}, gain.After)
	require.ErrorIs(t, gain.After.GrantError(), ErrInvalidCapacity, "an operator grant cannot buy space")
}

func TestEachNewStorageUpgradeAddsOneEmptySlotAtTheSeededBase(t *testing.T) {
	ctx := t.Context()
	rules := TestRules()
	for _, kind := range []Kind{KindEncloseClicks, KindRefill, KindVirus, KindTrap, KindBomb, KindMine, KindRally} {
		t.Run(string(kind), func(t *testing.T) {
			wallet := NewCharges(NewMemoryStore(), TestRules)
			gain, err := wallet.Expand(ctx, "ada", kind, 1)
			require.NoError(t, err)
			assert.Equal(t, 1, gain.After.StorageLevel(kind))
			assert.Zero(t, gain.After.Count(kind))
			require.ErrorIs(t, gain.After.GrantError(), ErrInvalidCapacity)
			filled, err := wallet.Fill(ctx, "ada", []Kind{kind})
			require.NoError(t, err)
			assert.Equal(t, rules.Size(kind), filled.After.Count(kind))
			topUp, err := wallet.Grant(ctx, "ada", kind, 100)
			require.NoError(t, err)
			assert.Equal(t, 1, topUp.Count(kind))
			assert.Equal(t, rules.Size(kind)+1, topUp.After.Count(kind))
		})
	}
}

func TestStorageFollowsBaseAndLevelRulesWithoutRewritingTheHand(t *testing.T) {
	ctx := t.Context()
	current := TestRules()
	current.Shield.Held = 60
	wallet := NewCharges(NewMemoryStore(), func() Rules { return current })
	for _, step := range []struct{ target, want int }{{2, 0}, {1, 1}, {1, 1}, {3, 1}, {2, 2}} {
		gain, err := wallet.Expand(ctx, "ada", KindShields, step.target)
		require.NoError(t, err)
		assert.Equal(t, Held{ShieldStorageLevel: step.want}, gain.After)
	}
	for _, test := range []struct{ base, bps, want int }{
		{60, 1000, 66}, {80, 1000, 88}, {80, 1250, 90}, {83, 1250, 93},
	} {
		current.Shield.Held, current.Shield.Storage[1] = test.base, test.bps
		gain, err := wallet.Grant(ctx, "ada", KindShields, 100)
		require.NoError(t, err)
		assert.Equal(t, Held{ShieldStorageLevel: 2, Shields: test.want}, gain.After)
	}
	gain, err := wallet.Expand(ctx, "ada", KindShields, 3)
	require.NoError(t, err)
	assert.Equal(t, Held{ShieldStorageLevel: 3, Shields: 93}, gain.After)
	_, err = wallet.Expand(ctx, "ada", KindShields, 4)
	require.ErrorIs(t, err, ErrInvalidCapacity)
}

func TestABattleCanSuspendStorageWithoutLosingLevelsOrCharges(t *testing.T) {
	ctx := t.Context()
	current := TestRules()
	wallet := NewCharges(NewMemoryStore(), func() Rules { return current })
	_, err := wallet.Expand(ctx, "ada", KindSpreadClicks, 1)
	require.NoError(t, err)

	current.Spread.Clicks, current.Spread.Storage = 32, StorageRules{}
	gain, err := wallet.Expand(ctx, "ada", KindSpreadClicks, 2)
	require.NoError(t, err)
	assert.Equal(t, gain.Before, gain.After, "no purchase while storage is suspended")
	for _, player := range []Holder{"ada", "bob"} {
		gain, err = wallet.Grant(ctx, player, KindSpreadClicks, 40)
		require.NoError(t, err)
		assert.Equal(t, 32, gain.After.SpreadClicks)
	}
	current = TestRules()
	gain, err = wallet.Grant(ctx, "ada", KindSpreadClicks, 1)
	require.NoError(t, err)
	assert.Equal(t, Held{SpreadStorageLevel: 1, SpreadClicks: 32}, gain.After)
	for range 16 {
		require.NoError(t, wallet.Spend(ctx, "ada", KindSpreadClicks))
	}
	gain, err = wallet.Grant(ctx, "ada", KindSpreadClicks, 8)
	require.NoError(t, err)
	assert.Equal(t, 18, gain.After.SpreadClicks)
	current.Spread.Clicks = 5
	gain, err = wallet.Expand(ctx, "bob", KindSpreadClicks, 1)
	require.NoError(t, err)
	assert.Equal(t, gain.Before, gain.After, "an increase rounded down to zero cannot be sold")
}
