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
	trail     []Point
	best      [][]Point
	flights   []flight
	ticks     int
	pending   float64
	random    *rand.Rand
	drops     *rand.Rand
	nextDrop  int
	supply    *rand.Rand
	nextWave  int
	offerFire bool
	ready     []int
	order     []int
	collided  []bool
}

func NewBattle(ground *planes.Ground, teams []int, rules Rules, seed uint64) *Battle {
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) //nolint:gosec // the match's replayable dice.
	n := len(teams)
	countries := slices.Max(teams) + 1
	// Keep drop timing independent from shuffling contested pickups.
	drops := rand.New(rand.NewPCG(seed^0x7f4a7c15, seed))  //nolint:gosec // replayable match events.
	supply := rand.New(rand.NewPCG(seed^0x1b873593, seed)) //nolint:gosec // replayable match events.
	b := &Battle{
		field: loops.NewField(ground), teams: slices.Clone(teams), rules: rules,
		state: State{
			Carrier: -1, HalfWidth: ribbonWidth(0),
			Pilots: make([]Pilot, n), Scores: make([]Score, countries),
		},
		best: make([][]Point, countries), flights: make([]flight, n),
		random: random, drops: drops, supply: supply, order: random.Perm(n), collided: make([]bool, n*n), ready: make([]int, n),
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
	s := b.state
	if s.Gust != nil {
		point := *s.Gust
		s.Gust = &point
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

func (b *Battle) Trail() []Point { return slices.Clone(b.trail) }

// BestTrail is needed only for the final share card. The winning run
// may still be flying on the last tick.
func (b *Battle) BestTrail(team int) []Point {
	s := &b.state
	if s.Carrier >= 0 && b.teams[s.Carrier] == team && s.Streak == s.Scores[team].Best {
		return b.Trail()
	}
	return slices.Clone(b.best[team])
}

func (b *Battle) Command(pilot int, command Command) {
	p := &b.state.Pilots[pilot]
	want := wrap(command.Want)
	if math.Abs(wrap(want-p.Want)) > b.rules.TurnRate*Tick {
		p.Side = 0
	}
	p.Want = want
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

// Durations are seconds on the wire. A sum of two tick times can round
// just above the tick on which the grace or spin should end.
func (b *Battle) before(deadline float64) bool { return b.Time()+1e-9 < deadline }

func (b *Battle) step() {
	for i := range b.state.Pilots {
		b.fly(i)
	}
	b.ticks++
	// One shuffled order breaks simultaneous claims and pairs up a pile-up
	// independently of where the countries sat.
	b.random.Shuffle(len(b.order), func(i, j int) { b.order[i], b.order[j] = b.order[j], b.order[i] })
	s := &b.state
	// extend appends one point. If the hook changes hands, only the previous
	// tick belongs to the old carrier. Copy its cloth before reusing the slice.
	previous := b.trail
	// Resolve a neutral photo finish before contacts at the ring.
	// In flight an escort can still intercept on the tick of a steal.
	opening := s.Carrier < 0
	if !opening {
		b.extend()
		b.updateSupplies()
		b.advanceShots()
		b.collide()
	}
	if !b.before(s.SafeUntil) {
		winner := b.closest()
		if winner >= 0 && !opening && b.before(s.Pilots[s.Carrier].ShieldUntil) {
			// Spend one shield per contested ring, even if several thieves
			// arrive at once. Allow time to separate before the next steal.
			s.Pilots[s.Carrier].ShieldUntil = 0
			s.SafeUntil = b.Time() + shieldGrace
		} else if winner >= 0 {
			if s.Carrier >= 0 {
				team := b.teams[s.Carrier]
				if s.Streak-1 == s.Scores[team].Best {
					b.best[team] = slices.Clone(previous)
				}
				s.Pilots[winner].Steals++
			}
			s.Carrier, s.Streak = winner, 0
			s.SafeUntil = b.Time() + b.rules.Grace
			b.trail = b.trail[:0]
			b.extend()
		}
	}
	if opening {
		b.collide()
	}
	// Only the pilot leaving this tick with the hook scores it.
	if s.Carrier >= 0 {
		b.updateGust()
		b.launchShots()
		score := &s.Scores[b.teams[s.Carrier]]
		score.Ticks++
		score.Best = max(score.Best, s.Streak)
	}
}

func (b *Battle) closest() int {
	s := &b.state
	winner, best := -1, math.Inf(1)
	for _, i := range b.order {
		p := &s.Pilots[i]
		if b.before(p.SpinUntil) || (s.Carrier >= 0 && b.teams[i] == b.teams[s.Carrier]) {
			continue
		}
		// Equidistant starts can differ by a few floating-point ulps.
		d := distance2(p.point(), s.Hook)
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
