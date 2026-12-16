package flags

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type Battle struct {
	field     *loops.Field
	teams     []int
	rules     Rules
	state     State
	flags     []*Objective
	best      [][]Point
	flights   []flight
	ticks     int
	pending   float64
	random    *rand.Rand
	drops     *rand.Rand
	nextDrop  []int
	supply    *rand.Rand
	nextWave  int
	waveFlag  int
	offerFire bool
	ready     []int
	order     []int
	held      []bool
	collided  []bool
	frozen    []bool
}

func NewBattle(ground *planes.Ground, teams []int, rules Rules, seed uint64) *Battle {
	return newBattle(ground, teams, rules, seed, (len(teams)+7)/8)
}

func newBattle(ground *planes.Ground, teams []int, rules Rules, seed uint64, count int) *Battle {
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) //nolint:gosec // the match's replayable dice.
	n := len(teams)
	countries := slices.Max(teams) + 1
	// Keep drop timing independent from shuffling contested pickups.
	drops := rand.New(rand.NewPCG(seed^0x7f4a7c15, seed))  //nolint:gosec // replayable match events.
	supply := rand.New(rand.NewPCG(seed^0x1b873593, seed)) //nolint:gosec // replayable match events.
	b := &Battle{
		field: loops.NewField(ground), teams: slices.Clone(teams), rules: rules,
		state: State{
			Additional: make([]Objective, count-1),
			Pilots:     make([]Pilot, n), Scores: make([]Score, countries),
		},
		flags: make([]*Objective, count), nextDrop: make([]int, count),
		best: make([][]Point, countries), flights: make([]flight, n),
		random: random, drops: drops, supply: supply, order: random.Perm(n),
		held: make([]bool, n), collided: make([]bool, n*n), ready: make([]int, n), frozen: make([]bool, n),
	}
	b.flags[0] = &b.state.Objective
	for i := range b.state.Additional {
		b.flags[i+1] = &b.state.Additional[i]
	}
	for _, flag := range b.flags {
		flag.Carrier, flag.HalfWidth = -1, ribbonWidth(0)
	}
	b.spawn()
	return b
}

// Cells omits disconnected islands. Pilots, camera and the client-side
// predictor must see the same coast as land().
func (b *Battle) Cells() []int32 {
	cells := make([]int32, 0, len(b.field.Piece))
	for k, inside := range b.field.Piece {
		if inside {
			cells = append(cells, b.field.Ground.Cells[k])
		}
	}
	return cells
}

func (b *Battle) Time() float64 { return float64(b.ticks) * Tick }

func (b *Battle) Rules() Rules { return b.rules }

func (b *Battle) State() State {
	return b.snapshot(false)
}

func (b *Battle) StartState() State {
	return b.snapshot(true)
}

func (b *Battle) snapshot(trails bool) State {
	s := b.state
	s.Objective = s.snapshot(trails)
	s.Additional = slices.Clone(s.Additional)
	for i, flag := range s.Additional {
		s.Additional[i] = flag.snapshot(trails)
	}
	if s.Volley != nil {
		point := *s.Volley
		s.Volley = &point
	}
	s.Shots = slices.Clone(s.Shots)
	s.Pilots = slices.Clone(s.Pilots)
	s.Scores = slices.Clone(s.Scores)
	s.Shields = slices.Clone(s.Shields)
	return s
}

func (o Objective) snapshot(trail bool) Objective {
	if o.Gust != nil {
		point := *o.Gust
		o.Gust = &point
	}
	if trail {
		o.Trail = slices.Clone(o.Trail)
	} else {
		o.Trail = nil
	}
	return o
}

// BestTrail is needed only for the final share card. The winning run
// may still be flying on the last tick.
func (b *Battle) BestTrail(team int) []Point {
	for _, flag := range b.flags {
		if flag.Carrier >= 0 && b.teams[flag.Carrier] == team && flag.Streak == b.state.Scores[team].Best {
			return slices.Clone(flag.Trail)
		}
	}
	return slices.Clone(b.best[team])
}

func (b *Battle) carried(pilot int) *Objective {
	for _, flag := range b.flags {
		if flag.Carrier == pilot {
			return flag
		}
	}
	return nil
}

func (b *Battle) defending(team int) bool {
	for _, flag := range b.flags {
		if flag.Carrier >= 0 && b.teams[flag.Carrier] == team {
			return true
		}
	}
	return false
}

func (b *Battle) Command(pilot int, command Command) {
	p := &b.state.Pilots[pilot]
	want := wrap(command.Want)
	if math.Abs(wrap(want-p.Want)) > b.rules.TurnRate*Tick {
		p.Side = 0
	}
	p.Want = want
	if command.Activate != NoPickup && !b.before(p.SpinUntil) && b.before(b.rules.RoundSeconds) {
		slot := p.slot(command.Activate)
		if slot.charges != nil && *slot.charges > 0 && !b.before(*slot.until) {
			*slot.charges--
			*slot.until = b.Time() + slot.duration
		}
	}
}

// Step uses whole ticks for both movement and possession. Deriving time from
// the tick count keeps the last tick of a round and the grace deadlines exact.
func (b *Battle) Step(dt float64) {
	b.pending += dt / Tick
	for b.pending >= 1 {
		b.pending--
		b.step()
	}
}

func (b *Battle) Freeze(pilot int) { b.frozen[pilot] = true }

func (b *Battle) Thaw() { clear(b.frozen) }

func (b *Battle) Advance(pilot int) { b.fly(pilot) }

// Durations are seconds on the wire. A sum of two tick times can round
// just above the tick on which the grace or spin should end.
func (b *Battle) before(deadline float64) bool { return b.Time()+1e-9 < deadline }

func (b *Battle) step() {
	for i := range b.state.Pilots {
		if !b.frozen[i] {
			b.fly(i)
		}
	}
	b.ticks++
	// One shuffled order breaks simultaneous claims and pairs up a pile-up
	// independently of where the countries sat.
	b.random.Shuffle(len(b.order), func(i, j int) { b.order[i], b.order[j] = b.order[j], b.order[i] })
	// A pilot losing a flag at overlapping rings cannot immediately take
	// the next one just because it is resolved later in this tick.
	clear(b.held)
	for _, flag := range b.flags {
		if flag.Carrier >= 0 {
			b.held[flag.Carrier] = true
		}
	}
	// Give each neutral ring its photo finish before contacts. A flag
	// already in flight can still be defended by an escort on this tick.
	flying := false
	for _, flag := range b.flags {
		if flag.Carrier < 0 {
			b.claim(flag)
		} else {
			flying = true
			flag.move(b.hook(flag.Carrier))
		}
	}
	if flying {
		b.updateSupplies()
		b.advanceShots()
	}
	b.collide()
	for i, flag := range b.flags {
		if flag.Carrier < 0 {
			continue
		}
		if flag.Streak > 0 && !b.before(flag.SafeUntil) {
			b.claim(flag)
		}
		// Only the pilot leaving this tick with this hook scores it.
		flag.extend()
		b.updateGust(i)
		score := &b.state.Scores[b.teams[flag.Carrier]]
		score.Ticks++
		score.Best = max(score.Best, flag.Streak)
	}
	b.launchShots()
	b.boost()
}

func (b *Battle) claim(flag *Objective) {
	winner := b.closest(flag)
	if winner < 0 {
		return
	}
	if flag.Carrier >= 0 {
		carrier := &b.state.Pilots[flag.Carrier]
		if b.before(carrier.ShieldUntil) {
			// One shield protects the whole ring, even against a pile-up.
			carrier.ShieldUntil = 0
			flag.SafeUntil = b.Time() + shieldGrace
			return
		}
		team := b.teams[flag.Carrier]
		if flag.Streak == b.state.Scores[team].Best {
			b.best[team] = slices.Clone(flag.Trail)
		}
		b.state.Pilots[winner].Steals++
	}
	b.held[winner] = true
	flag.Carrier, flag.Streak = winner, 0
	flag.SafeUntil = b.Time() + b.rules.Grace
	flag.Trail = flag.Trail[:0]
	flag.move(b.hook(winner))
}

func (b *Battle) closest(flag *Objective) int {
	winner, best := -1, math.Inf(1)
	for _, i := range b.order {
		p := &b.state.Pilots[i]
		if b.before(p.SpinUntil) || b.held[i] || (flag.Carrier >= 0 && b.teams[i] == b.teams[flag.Carrier]) {
			continue
		}
		// Equidistant starts can differ by a few floating-point ulps.
		d := distance2(p.point(), flag.Hook)
		if d <= b.rules.Reach*b.rules.Reach+1e-9 && d < best-1e-9 {
			winner, best = i, d
		}
	}
	return winner
}

func (p *Pilot) point() Point { return Point{p.X, p.Y} }

func distance2(a, b Point) float64 {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx + dy*dy
}
