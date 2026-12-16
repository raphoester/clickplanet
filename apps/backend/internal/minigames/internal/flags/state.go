package flags

const Tick = 1.0 / 30

type Rules struct {
	Speed          float64
	TurnRate       float64
	RoundSeconds   float64
	TilesPerPlayer float64
	Boost          float64
	Grace          float64
	Spin           float64
	Reach          float64
}

func DefaultRules() Rules {
	return Rules{
		Speed: 10.5, TurnRate: 5.2, RoundSeconds: 120, TilesPerPlayer: 800,
		Boost: 1.35, Grace: 1.5, Spin: 0.6, Reach: 1.45,
	}
}

type Point struct{ X, Y float64 }

type Command struct {
	Seq      uint32
	Want     float64
	Activate PickupKind
}

type PickupKind int

const (
	NoPickup PickupKind = iota
	GustPickup
	ShieldPickup
	FirePickup
)

type Pilot struct {
	X, Y, Heading, Want, Side float64
	Boosted                   bool
	SpinUntil                 float64
	ShieldUntil               float64
	FireUntil                 float64
	GustUntil                 float64
	GustCharges               uint32
	ShieldCharges             uint32
	FireCharges               uint32
	PickupTick                int
	PickupKind                PickupKind
	Interceptions             int
	Steals                    int
}

type Shot struct {
	X, Y, Heading float64
	Owner         int
	Until         float64
}

type Score struct {
	Ticks         int
	Best          int
	Interceptions int
}

// Carrier is a pilot index, or -1 while the hook is on the ground.
// Only a join snapshot includes Trail. Ticks carry the hook and new length.
type Objective struct {
	Carrier    int
	Hook       Point
	SafeUntil  float64
	Streak     int
	HalfWidth  float64
	TrailCount int
	Trail      []Point
	Gust       *Point
}

// The first flag stays at the top level, followed by Additional in spawn order.
// Durations except ticks, best, streak and pickup tick are in match seconds.
type State struct {
	Objective
	Additional []Objective
	Pilots     []Pilot
	Scores     []Score
	Shields    []Point
	Volley     *Point
	Shots      []Shot
}
