package charges

import (
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// Part is the wallet's rules in a set (charges).
var Part = cprules.PartOf[*planetv1.Rules, Rules]{Key: "charges", Read: func(m *planetv1.Rules) Rules {
	return RulesOf(m.GetCharges())
}}

func storageOf(m *planetv1.StorageRules) StorageRules {
	return StorageRules{int(m.GetLevelOneBps()), int(m.GetLevelTwoBps()), int(m.GetLevelThreeBps())}
}

func RulesOf(m *planetv1.ChargeRules) Rules {
	return Rules{
		Refill: RefillRules{
			Storage: storageOf(m.GetRefill().GetStorage()),
			Off:     m.GetRefill().GetOff(),
			Held:    int(m.GetRefill().GetHeld()),
		},
		Spread: SpreadRules{
			Storage:   storageOf(m.GetSpread().GetStorage()),
			Clicks:    int(m.GetSpread().GetClicks()),
			Rings:     int(m.GetSpread().GetRings()),
			Unlimited: m.GetSpread().GetUnlimited(),
			Off:       m.GetSpread().GetOff(),
		},
		Bomb: BombRules{
			Storage: storageOf(m.GetBomb().GetStorage()),
			Rings:   m.GetBomb().GetRings(),
			Off:     m.GetBomb().GetOff(),
			Held:    int(m.GetBomb().GetHeld()),
			Tsunami: TsunamiRules{
				Rings: m.GetBomb().GetTsunami().GetRings(),
				Depth: int(m.GetBomb().GetTsunami().GetDepth()),
				Bombs: m.GetBomb().GetTsunami().GetBombs(),
				Off:   m.GetBomb().GetTsunami().GetOff(),
			},
		},
		Enclose: EncloseRules{
			Storage:   storageOf(m.GetEnclose().GetStorage()),
			MaxTiles:  int(m.GetEnclose().GetMaxTiles()),
			Held:      int(m.GetEnclose().GetHeld()),
			Unlimited: m.GetEnclose().GetUnlimited(),
			Off:       m.GetEnclose().GetOff(),
		},
		Shield: ShieldRules{
			Storage: storageOf(m.GetShield().GetStorage()),
			Off:     m.GetShield().GetOff(),
			Held:    int(m.GetShield().GetHeld()),
			PerTile: int(m.GetShield().GetPerTile()),
		},
		Virus: VirusRules{
			Storage:    storageOf(m.GetVirus().GetStorage()),
			Off:        m.GetVirus().GetOff(),
			Infections: int(m.GetVirus().GetInfections()),
			Every:      m.GetVirus().GetEvery().AsDuration(),
			Held:       int(m.GetVirus().GetHeld()),
		},
		Mine: MineRules{
			Storage: storageOf(m.GetMine().GetStorage()),
			Off:     m.GetMine().GetOff(),
			Held:    int(m.GetMine().GetHeld()),
			Rings:   int(m.GetMine().GetRings()),
		},
		Rally: RallyRules{
			Storage: storageOf(m.GetRally().GetStorage()),
			Held:    int(m.GetRally().GetHeld()),
			Rings:   m.GetRally().GetRings(),
			Lasts:   m.GetRally().GetLasts().AsDuration(),
			Cost:    m.GetRally().GetCost(),
			Off:     m.GetRally().GetOff(),
		},
		Trap: TrapRules{
			Storage: storageOf(m.GetTrap().GetStorage()),
			Off:     m.GetTrap().GetOff(),
			Held:    int(m.GetTrap().GetHeld()),
			Clicks:  int(m.GetTrap().GetClicks()),
		},
	}
}

var ErrUnknownKind = errors.New("not a kind of charge")

var kinds = map[Kind]planetv1.BonusKind{
	KindRefill:        planetv1.BonusKind_BONUS_KIND_REFILL,
	KindSpreadClicks:  planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS,
	KindBomb:          planetv1.BonusKind_BONUS_KIND_BOMB,
	KindEncloseClicks: planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS,
	KindShields:       planetv1.BonusKind_BONUS_KIND_SHIELDS,
	KindVirus:         planetv1.BonusKind_BONUS_KIND_VIRUS,
	KindMine:          planetv1.BonusKind_BONUS_KIND_MINE,
	KindRally:         planetv1.BonusKind_BONUS_KIND_RALLY,
	KindTrap:          planetv1.BonusKind_BONUS_KIND_TRAP,
}

// KindOf is the wallet's kind for planet.v1's word for it.
func KindOf(kind planetv1.BonusKind) (Kind, error) {
	for ours, theirs := range kinds {
		if theirs == kind {
			return ours, nil
		}
	}
	return "", fmt.Errorf("%w: %v", ErrUnknownKind, kind)
}

// EncodeKind is planet.v1's word for a kind.
func EncodeKind(kind Kind) planetv1.BonusKind {
	return kinds[kind]
}
