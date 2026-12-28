package get_charge_rules_handler

import (
	"context"

	"connectrpc.com/connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Toll interface {
	Steps() []clicks.TollStep
}

type Blast interface {
	Radius() float64
	Reach() float64
}

type Ring interface {
	Radius() float64
}

// New answers the wallet's rules, how much a hand holds and what each charge does, and the knobs of the map the page
// shows: the toll, the reach and the capitals.
func New(
	rules func() charges.Rules, blast Blast, ring Ring, toll Toll, reach func() clicks.Reaching,
	capitals func() clicks.CapitalRules,
) GetChargeRulesHandler {
	return GetChargeRulesHandler{rules: rules, blast: blast, ring: ring, toll: toll, reach: reach, capitals: capitals}
}

type GetChargeRulesHandler struct {
	rules    func() charges.Rules
	blast    Blast
	ring     Ring
	toll     Toll
	reach    func() clicks.Reaching
	capitals func() clicks.CapitalRules
}

func (h GetChargeRulesHandler) GetChargeRules(
	context.Context,
	*connect.Request[planetv1.GetChargeRulesRequest],
) (*connect.Response[planetv1.GetChargeRulesResponse], error) {
	rules, capitals := h.rules(), h.capitals()
	var storage []*planetv1.StorageLimits
	for _, kind := range charges.Kinds {
		if kind.ValidStorageLevel(1) {
			storage = append(storage, &planetv1.StorageLimits{Kind: charges.EncodeKind(kind), Limits: rules.StorageLimits(kind)})
		}
	}

	return connect.NewResponse(&planetv1.GetChargeRulesResponse{
		BlastRadius:       h.blast.Radius(),
		EnclosureMaxTiles: uint32(rules.Enclose.MaxTiles),
		SpreadClicks:      uint32(rules.Spread.Clicks),
		Enclosures:        uint32(rules.Enclose.Held),
		TollSteps:         tollStepsOf(h.toll.Steps()),
		Shields:           uint32(rules.Shield.Held),
		TileShields:       uint32(rules.Shield.PerTile),
		StorageLimits:     storage,

		EnclosuresUnlimited: rules.Enclose.Unlimited,

		Reach:               bool(h.reach()),
		KnockOut:            capitals.KnockOut,
		CapitalShieldsFixed: capitals.FixedShields,
		BombsOff:            rules.Bomb.Off,

		SpreadUnlimited: rules.Spread.Unlimited,
		EnclosuresOff:   rules.Enclose.Off,
		SpreadOff:       rules.Spread.Off,
		RalliesOff:      rules.Rally.Off,
		RefillsOff:      rules.Refill.Off,
		ShieldsOff:      rules.Shield.Off,
		VirusesOff:      rules.Virus.Off,
		MinesOff:        rules.Mine.Off,
		TrapsOff:        rules.Trap.Off,

		VirusInfections: uint32(rules.Virus.Infections),
		VirusEveryMs:    uint32(rules.Virus.Every.Milliseconds()),

		Mines:     uint32(rules.Mine.Held),
		MineRings: uint32(rules.Mine.Rings),

		Traps:      uint32(rules.Trap.Held),
		TrapClicks: uint32(rules.Trap.Clicks),

		Rallies:      uint32(rules.Rally.Held),
		RallyRadius:  h.ring.Radius(),
		RallyLastsMs: uint32(rules.Rally.Lasts.Milliseconds()),
		RallyCost:    rules.Rally.Cost,

		Refills: uint32(rules.Refill.Held),
		Bombs:   uint32(rules.Bomb.Held),
		Viruses: uint32(rules.Virus.Held),

		WavesOff:  rules.Bomb.Tsunami.Off,
		WaveReach: h.blast.Reach(),
		WaveDepth: uint32(rules.Bomb.Tsunami.Depth),
	}), nil
}

func tollStepsOf(steps []clicks.TollStep) []*planetv1.TollStep {
	out := make([]*planetv1.TollStep, len(steps))
	for i, step := range steps {
		out[i] = &planetv1.TollStep{Share: step.Share, Slowdown: step.Slowdown}
	}

	return out
}
