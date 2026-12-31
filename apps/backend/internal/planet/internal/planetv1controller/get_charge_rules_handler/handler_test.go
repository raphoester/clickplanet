package get_charge_rules_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/fish"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_charge_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type toll []clicks.TollStep

func (t toll) Steps() []clicks.TollStep { return t }

func noReach() clicks.Reaching { return false }

func ringOf(rules func() charges.Rules) rallies.Muster {
	return rallies.NewMuster(rules, clicks.Spacing(0.004), &rallies.SequentialIDs{}, cptime.NewFixedClock(time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)))
}

func noCapitalRule() clicks.CapitalRules { return clicks.CapitalRules{} }

func answered(t *testing.T, handler get_charge_rules_handler.GetChargeRulesHandler) *planetv1.GetChargeRulesResponse {
	t.Helper()

	res, err := handler.GetChargeRules(t.Context(), connect.NewRequest(&planetv1.GetChargeRulesRequest{}))
	require.NoError(t, err)
	return res.Msg
}

func TestTheRulesAreThoseInForce(t *testing.T) {
	rules := charges.TestRules()
	inForce := func() charges.Rules { return rules }
	handler := get_charge_rules_handler.New(inForce, charges.NewBombing(inForce, clicks.Spacing(0.004), fish.Even(1)), ringOf(inForce), toll{}, noReach, noCapitalRule)

	rules.Bomb.Rings = 5
	rules.Enclose = charges.EncloseRules{MaxTiles: 40, Held: 4, Unlimited: true}
	rules.Spread = charges.SpreadRules{Clicks: 9, Rings: 2, Unlimited: true}
	rules.Shield.Held = 12
	rules.Shield.PerTile = 20
	rules.Bomb.Off = true
	rules.Virus = charges.VirusRules{Infections: 16, Every: 15 * time.Second, Held: 2}
	rules.Bomb.Held = 3
	rules.Refill.Held = 4
	rules.Mine = charges.MineRules{Held: 5, Rings: 3}
	rules.Trap = charges.TrapRules{Held: 4, Clicks: 12}
	rules.Rally = charges.RallyRules{Held: 2, Rings: 20, Lasts: 2 * time.Minute, Cost: 0.25}
	rules.Bomb.Tsunami = charges.TsunamiRules{Rings: 12, Depth: 3, Bombs: 2, Off: true}
	got := answered(t, handler)

	assert.InDelta(t, 0.02, got.GetBlastRadius(), 1e-9)
	assert.Equal(t, uint32(40), got.GetEnclosureMaxTiles())
	assert.Equal(t, uint32(4), got.GetEnclosures())
	assert.True(t, got.GetEnclosuresUnlimited())
	assert.Equal(t, uint32(9), got.GetSpreadClicks())
	assert.True(t, got.GetSpreadUnlimited())
	assert.Equal(t, uint32(12), got.GetShields())
	assert.Equal(t, uint32(20), got.GetTileShields())
	assert.True(t, got.GetBombsOff())
	assert.Equal(t, uint32(16), got.GetVirusInfections())
	assert.Equal(t, uint32(15_000), got.GetVirusEveryMs())
	assert.Equal(t, uint32(5), got.GetMines())
	assert.Equal(t, uint32(3), got.GetMineRings())
	assert.Equal(t, uint32(4), got.GetTraps())
	assert.Equal(t, uint32(12), got.GetTrapClicks())
	assert.Equal(t, uint32(2), got.GetRallies())
	assert.InDelta(t, 0.08, got.GetRallyRadius(), 1e-9, "20 tile spacings")
	assert.Equal(t, uint32(120_000), got.GetRallyLastsMs())
	assert.InDelta(t, 0.25, got.GetRallyCost(), 1e-9)
	assert.Equal(t, uint32(4), got.GetRefills())
	assert.Equal(t, uint32(3), got.GetBombs())
	assert.Equal(t, uint32(2), got.GetViruses())
	assert.True(t, got.GetWavesOff())
	assert.InDelta(t, 0.048, got.GetWaveReach(), 1e-9, "12 tile spacings")
	assert.Equal(t, uint32(3), got.GetWaveDepth())
	assert.Empty(t, got.GetTollSteps())
}

func TestStorageLimitsChangeWithTheRulesInForce(t *testing.T) {
	rules := charges.TestRules()
	rules.Shield.Held = 60
	inForce := func() charges.Rules { return rules }
	handler := get_charge_rules_handler.New(inForce, charges.NewBombing(inForce, clicks.Spacing(0.004), fish.Even(1)), ringOf(inForce), toll{}, noReach, noCapitalRule)
	limits := func() map[planetv1.BonusKind][]uint32 {
		out := make(map[planetv1.BonusKind][]uint32)
		for _, storage := range answered(t, handler).GetStorageLimits() {
			out[storage.GetKind()] = storage.GetLimits()
		}
		return out
	}
	got := limits()
	assert.Len(t, got, len(charges.Kinds))
	assert.Equal(t, []uint32{63, 66, 69}, got[planetv1.BonusKind_BONUS_KIND_SHIELDS])
	assert.Equal(t, []uint32{18, 20, 22}, got[planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS])
	assert.Equal(t, []uint32{4, 5, 6}, got[planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS])
	assert.Equal(t, []uint32{2, 2, 2}, got[planetv1.BonusKind_BONUS_KIND_REFILL])
	assert.Equal(t, []uint32{4, 5, 6}, got[planetv1.BonusKind_BONUS_KIND_RALLY])
	rules.Shield.Held, rules.Spread.Clicks = 80, 32
	rules.Spread.Storage = charges.StorageRules{}
	got = limits()
	assert.Equal(t, []uint32{84, 88, 92}, got[planetv1.BonusKind_BONUS_KIND_SHIELDS])
	assert.Equal(t, []uint32{32, 32, 32}, got[planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS])
}

func TestThePageIsToldEnclosuresAreOff(t *testing.T) {
	rules := charges.TestRules()
	inForce := func() charges.Rules { return rules }
	handler := get_charge_rules_handler.New(inForce, charges.NewBombing(inForce, clicks.Spacing(0.004), fish.Even(1)), ringOf(inForce), toll{}, noReach, noCapitalRule)

	on := answered(t, handler)
	rules.Enclose.Off = true
	off := answered(t, handler)

	assert.False(t, on.GetEnclosuresOff())
	assert.True(t, off.GetEnclosuresOff())
}

func TestThePageIsToldSpreadsAreOff(t *testing.T) {
	rules := charges.TestRules()
	inForce := func() charges.Rules { return rules }
	handler := get_charge_rules_handler.New(inForce, charges.NewBombing(inForce, clicks.Spacing(0.004), fish.Even(1)), ringOf(inForce), toll{}, noReach, noCapitalRule)

	on := answered(t, handler)
	rules.Spread.Off = true
	off := answered(t, handler)

	assert.False(t, on.GetSpreadOff())
	assert.True(t, off.GetSpreadOff())
}

func TestThePageIsToldRalliesAreOff(t *testing.T) {
	rules := charges.TestRules()
	inForce := func() charges.Rules { return rules }
	handler := get_charge_rules_handler.New(inForce, charges.NewBombing(inForce, clicks.Spacing(0.004), fish.Even(1)), ringOf(inForce), toll{}, noReach, noCapitalRule)

	on := answered(t, handler)
	rules.Rally.Off = true
	off := answered(t, handler)

	assert.False(t, on.GetRalliesOff())
	assert.True(t, off.GetRalliesOff())
}

func TestThePageTracksChargeSwitchesWhilePlaying(t *testing.T) {
	rules := charges.TestRules()
	inForce := func() charges.Rules { return rules }
	handler := get_charge_rules_handler.New(inForce, charges.NewBombing(inForce, clicks.Spacing(0.004), fish.Even(1)), ringOf(inForce), toll{}, noReach, noCapitalRule)
	for _, off := range []bool{false, true, false} {
		rules.Refill.Off, rules.Shield.Off, rules.Virus.Off = off, off, off
		rules.Mine.Off, rules.Trap.Off = off, off
		got := answered(t, handler)
		assert.Equal(t, off, got.GetRefillsOff())
		assert.Equal(t, off, got.GetShieldsOff())
		assert.Equal(t, off, got.GetVirusesOff())
		assert.Equal(t, off, got.GetMinesOff())
		assert.Equal(t, off, got.GetTrapsOff())
		assert.False(t, got.GetBombsOff())
		assert.False(t, got.GetSpreadOff())
		assert.False(t, got.GetEnclosuresOff())
	}
}

func TestTheClientIsToldEveryTollStepInOrder(t *testing.T) {
	steps := toll{{Share: 0.1, Slowdown: 1.5}, {Share: 0.2, Slowdown: 2.5}, {Share: 0.3, Slowdown: 4}}
	got := answered(t, get_charge_rules_handler.New(charges.TestRules, charges.NewBombing(charges.TestRules, clicks.Spacing(0.004), fish.Even(1)),
		ringOf(charges.TestRules), steps, noReach, noCapitalRule)).GetTollSteps()

	require.Len(t, got, 3)
	for i, step := range steps {
		assert.InDelta(t, step.Share, got[i].GetShare(), 1e-9)
		assert.InDelta(t, step.Slowdown, got[i].GetSlowdown(), 1e-9)
	}
}

func TestThePageIsToldTheReachAndTheCapitalRulesInForce(t *testing.T) {
	reach := clicks.Reaching(false)
	capitals := clicks.CapitalRules{}
	handler := get_charge_rules_handler.New(charges.TestRules, charges.NewBombing(charges.TestRules, clicks.Spacing(0.004), fish.Even(1)),
		ringOf(charges.TestRules), toll{}, func() clicks.Reaching { return reach }, func() clicks.CapitalRules { return capitals })

	off := answered(t, handler)
	reach, capitals = true, clicks.CapitalRules{KnockOut: true, FixedShields: true}
	on := answered(t, handler)

	assert.False(t, off.GetReach() || off.GetKnockOut() || off.GetCapitalShieldsFixed())
	assert.True(t, on.GetReach())
	assert.True(t, on.GetKnockOut())
	assert.True(t, on.GetCapitalShieldsFixed())
}
