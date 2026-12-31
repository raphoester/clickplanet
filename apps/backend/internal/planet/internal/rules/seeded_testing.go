//go:build testing

package rules

import (
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// Seeded is the set the migrations keep as default: production's rules on 26 October 2026, the sign-in refill and the
// fast start.
func Seeded() cprules.Snapshot[*planetv1.Rules] {
	d := durationpb.New
	f, n, on := proto.Float64, proto.Uint32, proto.Bool
	storage := func(one, two, three uint32) *planetv1.StorageRules {
		return &planetv1.StorageRules{LevelOneBps: n(one), LevelTwoBps: n(two), LevelThreeBps: n(three)}
	}
	return cprules.Snapshot[*planetv1.Rules]{
		Name: cprules.Default,
		Rules: &planetv1.Rules{
			Clicks: &planetv1.ClickRules{
				Tempo: f(1), PerSecond: f(0.2), Burst: n(60),
				ScopeMultiplier: f(10), V6ScopeMultiplier: f(4), GuestScopeMultiplier: f(1), LinkedMultiplier: f(2),
				NewAccountClicks: f(10), FastStart: d(30 * time.Minute),
			},
			Toll: &planetv1.TollRules{Steps: []*planetv1.TollStep{
				{Share: 0.1, Slowdown: 1.5}, {Share: 0.2, Slowdown: 2.5}, {Share: 0.3, Slowdown: 4},
			}},
			Charges: &planetv1.ChargeRules{
				Refill: &planetv1.RefillRules{Storage: storage(10000, 10000, 10000), Held: n(1), Off: on(false)},
				Spread: &planetv1.SpreadRules{
					Clicks: n(16), Rings: n(1), Unlimited: on(false), Off: on(false),
					Storage: &planetv1.StorageRules{LevelOneBps: n(1250), LevelTwoBps: n(2500), LevelThreeBps: n(3750)},
				},
				Bomb: &planetv1.BombRules{
					Storage: storage(10000, 10000, 10000),
					Rings:   f(4), Off: on(false), Held: n(1),
					Tsunami: &planetv1.TsunamiRules{Rings: f(16), Depth: n(4), Bombs: f(2), Off: on(true)},
				},
				Enclose: &planetv1.EncloseRules{Storage: storage(3334, 6667, 10000), MaxTiles: n(25), Held: n(3), Unlimited: on(false), Off: on(false)},
				Shield: &planetv1.ShieldRules{
					Held: n(30), PerTile: n(10), Off: on(false),
					Storage: &planetv1.StorageRules{LevelOneBps: n(500), LevelTwoBps: n(1000), LevelThreeBps: n(1500)},
				},
				Virus: &planetv1.VirusRules{Storage: storage(10000, 10000, 10000), Infections: n(32), Every: d(20 * time.Second), Held: n(1), Off: on(false)},
				Mine:  &planetv1.MineRules{Storage: storage(3334, 6667, 10000), Held: n(3), Rings: n(2), Off: on(false)},
				Rally: &planetv1.RallyRules{Storage: storage(3334, 6667, 10000), Held: n(3), Rings: f(18), Lasts: d(3 * time.Minute), Cost: f(0.5), Off: on(false)},
				Trap:  &planetv1.TrapRules{Storage: storage(3334, 6667, 10000), Held: n(3), Clicks: n(10), Off: on(false)},
			},
			Frozen:           on(false),
			AllegianceLocked: on(false),
			Arena: &planetv1.ArenaRules{
				On: on(false), Freeze: d(8 * time.Second), EndsWhen: planetv1.ArenaEnd_ARENA_END_TIME.Enum(),
			},
			Seed:     &planetv1.Seed{Pattern: &planetv1.Seed_Capitals{Capitals: &planetv1.CapitalSeed{Shields: n(100)}}},
			Reach:    on(false),
			Capitals: &planetv1.CapitalRules{KnockOut: on(false), FixedShields: on(false), CutOff: on(false)},
		},
	}
}

func Named(name cprules.SetName, change func(*planetv1.Rules)) cprules.Snapshot[*planetv1.Rules] {
	kept := Seeded()
	kept.Name = name
	change(kept.Rules)
	return kept
}

func AsIs(*planetv1.Rules) {}
