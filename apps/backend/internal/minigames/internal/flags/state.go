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
	Seq  uint32
	Want float64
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

// Carrier is a pilot index, or -1 before the first pickup. The hook is the
// target both on the ground and in flight. All durations except ticks, best,
// streak and pickup tick are in seconds of match time.
type State struct {
	Pilots     []Pilot
	Carrier    int
	Hook       Point
	SafeUntil  float64
	Streak     int
	Scores     []Score
	HalfWidth  float64
	TrailCount int
	Gust       *Point
	Shields    []Point
	Volley     *Point
	Shots      []Shot
}
