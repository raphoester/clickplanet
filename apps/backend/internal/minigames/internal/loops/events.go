package loops

type Event interface{ event() }

type Capture struct {
	Pilot  int
	Team   int
	X, Y   float64
	At     float64
	Tiles  []int
	Stolen int
}

type Cut struct {
	Pilot     int
	By        int
	X, Y      float64
	At        float64
	RespawnAt float64
	Lost      []int
}

type Respawn struct {
	Pilot   int
	X, Y    float64
	Heading float64
	At      float64
	Tiles   []int
}

func (Capture) event() {}
func (Cut) event()     {}
func (Respawn) event() {}
