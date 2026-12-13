package planes

type Event interface{ event() }

type Shot struct {
	Plane  int
	Cmd    uint32
	X, Y   float64
	VX, VY float64
	Target int
	At     float64
}

type Hit struct {
	Plane  int
	By     int
	Bullet int64
	HP     float64
	At     float64
}

type Kill struct {
	Plane     int
	By        int
	At        float64
	ComebackX float64
	ComebackY float64
	RespawnAt float64
}

type Drop struct {
	Plane  int
	Cmd    uint32
	X0, Y0 float64
	X, Y   float64
	At     float64
	Lands  float64
}

type Landing struct {
	Plane   int
	Cmd     uint32
	X, Y    float64
	Faction int
	At      float64
	Tiles   []int
}

type Shell struct {
	X0, Y0  float64
	X, Y    float64
	At      float64
	Bursts  float64
	Faction int
	Target  int
}

func (Shot) event()    {}
func (Hit) event()     {}
func (Kill) event()    {}
func (Drop) event()    {}
func (Landing) event() {}
func (Shell) event()   {}
