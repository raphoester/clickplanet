package charges

import (
	"errors"
	"math"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules"
)

// Rules is what the wallet reads (planet.v1.ChargeRules): how many of each charge a hand holds, and what each does when
// it is spent. What a box or a quiz grants is not planet's: whoever grants draws blind, and the wallet keeps what fits.
type Rules struct {
	Refill  RefillRules
	Spread  SpreadRules
	Bomb    BombRules
	Enclose EncloseRules
	Shield  ShieldRules
	Virus   VirusRules
	Mine    MineRules
	Rally   RallyRules
	Trap    TrapRules
}

// Size is the common stack limit before any extra space owned by a holder.
func (r Rules) Size(kind Kind) int {
	switch kind {
	case KindRefill:
		return r.Refill.Held
	case KindBomb:
		return r.Bomb.Held
	case KindEncloseClicks:
		return r.Enclose.Held
	case KindSpreadClicks:
		return r.Spread.Clicks
	case KindShields:
		return r.Shield.Held
	case KindVirus:
		return r.Virus.Held
	case KindMine:
		return r.Mine.Held
	case KindRally:
		return r.Rally.Held
	case KindTrap:
		return r.Trap.Held
	}

	return 0
}

// Off is a kind the rules turn off: a grant keeps none of it, and the ones held are kept.
func (r Rules) Off(kind Kind) bool {
	switch kind {
	case KindBomb:
		return r.Bomb.Off
	case KindEncloseClicks:
		return r.Enclose.Off
	case KindSpreadClicks:
		return r.Spread.Off
	case KindRally:
		return r.Rally.Off
	case KindRefill:
		return r.Refill.Off
	case KindShields:
		return r.Shield.Off
	case KindVirus:
		return r.Virus.Off
	case KindMine:
		return r.Mine.Off
	case KindTrap:
		return r.Trap.Off
	}

	return false
}

// A tile keeps its shields in a byte.
const mostShieldsOnATile = 255

const MostSpreadRings = 3

const MostMineRings = 3

const (
	widestWave   = 40
	deepestWave  = 10
	mostWaveWork = 10
)

const (
	widestRally   = 50
	shortestRally = 10 * time.Second
	longestRally  = 30 * time.Minute
	// A click inside a ring costs at least a tenth of one: ten times the clicks at most.
	cheapestRallyClick = 0.1
)

const (
	mostVirusInfections = 1024
	quickestVirus       = time.Second
	slowestVirus        = 10 * time.Minute
)

func (r Rules) Validate() error {
	return errors.Join(
		rules.Positive("refill.held", r.Refill.Held),
		r.Refill.Storage.validate("refill.storage", r.Refill.Held),
		rules.Positive("bomb.held", r.Bomb.Held),
		r.Bomb.Storage.validate("bomb.storage", r.Bomb.Held),
		rules.Positive("virus.held", r.Virus.Held),
		r.Virus.Storage.validate("virus.storage", r.Virus.Held),
		rules.Positive("spread.clicks", r.Spread.Clicks),
		r.Spread.Storage.validate("spread.storage", r.Spread.Clicks),
		rules.Positive("spread.rings", r.Spread.Rings),
		rules.AtMost("spread.rings", r.Spread.Rings, "the widest spread", MostSpreadRings),
		rules.Positive("bomb.rings", r.Bomb.Rings), rules.Finite("bomb.rings", r.Bomb.Rings),
		r.Bomb.Tsunami.validate(),
		rules.Positive("enclose.maxTiles", r.Enclose.MaxTiles),
		rules.Positive("enclose.held", r.Enclose.Held),
		r.Enclose.Storage.validate("enclose.storage", r.Enclose.Held),
		rules.Positive("shield.held", r.Shield.Held),
		r.Shield.Storage.validate("shield.storage", r.Shield.Held),
		rules.Positive("shield.perTile", r.Shield.PerTile),
		rules.AtMost("shield.perTile", r.Shield.PerTile, "what a tile keeps", mostShieldsOnATile),
		r.Enclose.validate(),
		r.Spread.validate(),
		rules.Positive("virus.infections", r.Virus.Infections),
		rules.AtMost("virus.infections", r.Virus.Infections, "the most a virus makes", mostVirusInfections),
		rules.AtLeast("virus.every", r.Virus.Every, "a second", quickestVirus),
		rules.AtMost("virus.every", r.Virus.Every, "ten minutes", slowestVirus),
		rules.Positive("mine.held", r.Mine.Held),
		r.Mine.Storage.validate("mine.storage", r.Mine.Held),
		rules.Positive("mine.rings", r.Mine.Rings),
		rules.AtMost("mine.rings", r.Mine.Rings, "the widest blast", MostMineRings),
		rules.Positive("rally.held", r.Rally.Held),
		r.Rally.Storage.validate("rally.storage", r.Rally.Held),
		rules.Positive("rally.rings", r.Rally.Rings), rules.Finite("rally.rings", r.Rally.Rings),
		rules.AtMost("rally.rings", r.Rally.Rings, "the widest ring", widestRally),
		rules.AtLeast("rally.lasts", r.Rally.Lasts, "ten seconds", shortestRally),
		rules.AtMost("rally.lasts", r.Rally.Lasts, "thirty minutes", longestRally),
		rules.AtLeast("rally.cost", r.Rally.Cost, "a tenth of a click", cheapestRallyClick),
		rules.AtMost("rally.cost", r.Rally.Cost, "a whole click", 1),
		rules.Positive("trap.held", r.Trap.Held),
		r.Trap.Storage.validate("trap.storage", r.Trap.Held),
		rules.AtLeast("trap.clicks", r.Trap.Clicks, "one click", 1),
	)
}

// RefillRules: a hand holds Held refills at most.
type RefillRules struct {
	Storage StorageRules
	Off     bool
	Held    int
}

type SpreadRules struct {
	Storage   StorageRules
	Clicks    int
	Rings     int
	Unlimited bool
	Off       bool
}

func (r SpreadRules) validate() error {
	if r.Off && r.Unlimited {
		return errors.New("spread.off is on with spread.unlimited: a spread cannot be off and free")
	}
	return nil
}

// BombRules: a hand holds Held bombs at most. Off, a bomb held is not dropped, and a grant keeps none.
type BombRules struct {
	Storage StorageRules
	Rings   float64
	Off     bool
	Held    int
	Tsunami TsunamiRules
}

// Tiles is what a bomb clears inland: a tile each √3/2 square spacing.
func (r BombRules) Tiles() float64 {
	return math.Pi * r.Rings * r.Rings * 2 / math.Sqrt(3)
}

// TsunamiRules: a bomb at sea's wave, Rings spacings wide, Depth tiles deep, of Bombs bombs' work. Off, it splashes.
type TsunamiRules struct {
	Rings float64
	Depth int
	Bombs float64
	Off   bool
}

func (r TsunamiRules) validate() error {
	return errors.Join(
		rules.Positive("bomb.tsunami.rings", r.Rings), rules.Finite("bomb.tsunami.rings", r.Rings),
		rules.AtMost("bomb.tsunami.rings", r.Rings, "the widest wave", widestWave),
		rules.Positive("bomb.tsunami.depth", r.Depth),
		rules.AtMost("bomb.tsunami.depth", r.Depth, "the deepest wave", deepestWave),
		rules.Positive("bomb.tsunami.bombs", r.Bombs), rules.Finite("bomb.tsunami.bombs", r.Bombs),
		rules.AtMost("bomb.tsunami.bombs", r.Bombs, "ten bombs", mostWaveWork),
	)
}

// EncloseRules: Off, a click with enclose on closes nothing and spends nothing, and a grant keeps none. The enclosures
// held are kept.
type EncloseRules struct {
	Storage   StorageRules
	MaxTiles  int
	Held      int
	Unlimited bool
	Off       bool
}

func (r EncloseRules) validate() error {
	if r.Off && r.Unlimited {
		return errors.New("enclose.off is on with enclose.unlimited: an enclosure cannot be off and free")
	}
	return nil
}

// VirusRules: a hand holds Held viruses at most. A virus makes Infections at most, a tile taken or a shield struck each,
// its first included, one spread every Every.
type VirusRules struct {
	Storage    StorageRules
	Off        bool
	Infections int
	Every      time.Duration
	Held       int
}

// MineRules: a hand holds Held mines at most, and a mine's blast takes Rings rings of tiles around its own.
type MineRules struct {
	Storage StorageRules
	Off     bool
	Held    int
	Rings   int
}

// TrapRules: a hand holds Held traps at most, and a trap sprung takes Clicks from the bank of the player whose take
// sprang it, to nobody, down to minus one bank.
type TrapRules struct {
	Storage StorageRules
	Off     bool
	Held    int
	Clicks  int
}

// RallyRules: a rally's ring is Rings tile spacings wide and lasts Lasts, and a click
// of its flag inside it takes Cost from the bank.
type RallyRules struct {
	Storage StorageRules
	Held    int
	Rings   float64
	Lasts   time.Duration
	Cost    float64
	Off     bool
}

type ShieldRules struct {
	Storage StorageRules
	Off     bool
	Held    int
	PerTile int
}
