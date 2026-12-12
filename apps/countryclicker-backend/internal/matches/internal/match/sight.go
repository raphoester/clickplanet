package match

import (
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

// sight is what a nation's bots see of the map on a turn, read once for every rule that scores a move.
type sight struct {
	m      *Match
	seat   int
	nation Nation
	own    Owner
	// Every tile its land reaches that is not its own.
	reach []ground.Tile
	// The steps a take walks from its capital.
	home []uint16
	// Every rival still in, and the index of the one its bots go for: -1 for none.
	rivals []rival
	target int
	// The fewest steps from a tile in reach to the target's capital.
	front uint16
	// How many enemy tiles touch its capital.
	threats int
	// By tile-1, the steps from the nearest box, one more: 0 for a tile further than lootSight steps from every box.
	boxes []uint8
	// Each nation whose joints the turn read, on the first rule that asked.
	read []bool
}

// rival is a nation still in, as another sees it.
type rival struct {
	nation  int
	capital ground.Tile
	shields int
	// The steps a take walks from its capital.
	walk []uint16
	// The fewest takes from the nation's land to its capital: 1 when its land touches it.
	steps int
	land  int
	// How many other nations hold land within two rings of its capital.
	pressure int
}

func (m *Match) sightOf(seat int, a aim) *sight {
	nation := m.seats[seat].Nation
	n := m.nations[nation]
	s := &sight{
		m: m, seat: seat, nation: n, own: n.Owner(), home: m.ground.StepsFrom(n.Capital), target: -1,
		boxes: m.boxes.distances(m.ground),
	}
	s.reach = m.frontier(s.own).reach
	m.joints.Clear(m.ground.Tiles())
	s.read = make([]bool, len(m.nations))
	for _, other := range m.nations {
		if other.Index == nation || m.out[other.Index] {
			continue
		}
		s.rivals = append(s.rivals, s.rivalOf(other))
	}
	s.target = a.pick(m, nation, s.rivals)
	if s.target >= 0 {
		s.front = ground.Unwalked
		for _, tile := range s.reach {
			s.front = min(s.front, s.rivals[s.target].walk[tile-1])
		}
	}
	s.threats = s.around(n.Capital, s.enemy)
	return s
}

func (s *sight) rivalOf(other Nation) rival {
	r := rival{
		nation: other.Index, capital: other.Capital, shields: int(s.m.shields[other.Capital-1]),
		walk: s.m.ground.StepsFrom(other.Capital), steps: ground.Unwalked, land: s.m.tiles[other.Index],
	}
	for _, tile := range s.reach {
		r.steps = min(r.steps, int(r.walk[tile-1])+1)
	}
	pressing := cpcolls.NewSet[Owner]()
	for _, tile := range s.m.ground.Disc(other.Capital, 2) {
		if owner := s.m.owners[tile-1]; owner != 0 && owner != other.Owner() && owner != s.own {
			pressing.Add(owner)
		}
	}
	r.pressure = pressing.Len()
	return r
}

// boxSteps is the steps from tile to the nearest box: false further than lootSight steps.
func (s *sight) boxSteps(tile ground.Tile) (int, bool) {
	steps := int(s.boxes[tile-1])
	return steps - 1, steps > 0
}

// affords is whether the clicks the nation's bots hold pay for the target's capital: the takes to it and its shields,
// each at the price of enemy land. A capital no full stock pays for is worth a push all the same: its shields stay
// struck.
func (s *sight) affords() bool {
	if s.target < 0 {
		return false
	}
	held, most := 0.0, 0.0
	for i, seat := range s.m.seats {
		if seat.bot != nil && seat.Nation == s.nation.Index {
			stock := s.m.stock(i)
			held += stock.Tokens
			most += float64(stock.Capacity) - 1
		}
	}
	target := s.rivals[s.target]
	need := s.m.rules.EnemyClickCost * float64(target.steps+target.shields)
	return held >= min(need, most)
}

// rivalAt is the rival whose capital tile is: none for another tile.
func (s *sight) rivalAt(tile ground.Tile) (rival, bool) {
	for _, r := range s.rivals {
		if r.capital == tile {
			return r, true
		}
	}
	return rival{}, false
}

// cut is how much of its land the loss of tile cuts off its nation's capital: 0 for a tile of no flag.
func (s *sight) cut(tile ground.Tile) int {
	owner := s.m.owners[tile-1]
	if owner == 0 {
		return 0
	}
	if nation := s.m.nations[owner-1]; !s.read[nation.Index] {
		s.read[nation.Index] = true
		s.m.joints.Read(s.m.ground, nation.Capital, func(other ground.Tile) bool { return s.m.owners[other-1] == owner })
	}
	return s.m.joints.Cut(tile)
}

// clicksFor is how many clicks take tile: one, and one more for each shield on it.
func (s *sight) clicksFor(tile ground.Tile) int {
	return int(s.m.shields[tile-1]) + 1
}

// of is whether the rival holds a tile.
func (s *sight) of(r rival) func(ground.Tile) bool {
	owner := s.m.nations[r.nation].Owner()
	return func(tile ground.Tile) bool { return s.m.owners[tile-1] == owner }
}

// enemy is whether another nation holds tile.
func (s *sight) enemy(tile ground.Tile) bool {
	owner := s.m.owners[tile-1]
	return owner != 0 && owner != s.own
}

// around is how many tiles touching tile pass the test.
func (s *sight) around(tile ground.Tile, test func(ground.Tile) bool) int {
	count := 0
	for _, other := range s.m.ground.Touching(tile) {
		if test(other) {
			count++
		}
	}
	return count
}

// aim is how a nation's bots pick the rival they all go for: the fewest takes and shields to its capital, less what
// the other nations already press on it. A target is held while no other costs stick less.
type aim struct {
	pressure, stick int
}

func (a aim) cost(r rival) int {
	return r.steps + r.shields - a.pressure*r.pressure
}

// pick is the index of the target among the rivals, and keeps the nation's aim: -1 for none in reach.
func (a aim) pick(m *Match, nation int, rivals []rival) int {
	if len(m.aims) != len(m.nations) {
		m.aims = make([]int, len(m.nations))
		for i := range m.aims {
			m.aims[i] = -1
		}
	}
	best, held := -1, -1
	for i, r := range rivals {
		if r.steps >= ground.Unwalked {
			continue
		}
		if best < 0 || a.cost(r) < a.cost(rivals[best]) {
			best = i
		}
		if r.nation == m.aims[nation] {
			held = i
		}
	}
	if held >= 0 && a.cost(rivals[held]) <= a.cost(rivals[best])+a.stick {
		best = held
	}
	m.aims[nation] = -1
	if best >= 0 {
		m.aims[nation] = rivals[best].nation
	}
	return best
}

// The room plays one bot at a time. Its turn borrows these buffers until
// the next turn. Keep board order for land and discovery order within
// neutral and enemy tiles: the order of tied moves affects the draw.
type frontier struct {
	seen               []bool
	land, reach, enemy []ground.Tile
}

func (m *Match) frontier(owner Owner) *frontier {
	f := &m.border
	if len(f.seen) != len(m.owners) {
		f.seen = make([]bool, len(m.owners))
	} else {
		clear(f.seen)
	}
	f.land, f.reach, f.enemy = f.land[:0], f.reach[:0], f.enemy[:0]
	for i, held := range m.owners {
		if held != owner {
			continue
		}
		tile := ground.Tile(i + 1)
		f.land = append(f.land, tile)
		for _, other := range m.ground.Touching(tile) {
			at := other - 1
			if f.seen[at] || m.owners[at] == owner {
				continue
			}
			f.seen[at] = true
			if m.owners[at] == 0 {
				f.reach = append(f.reach, other)
			} else {
				f.enemy = append(f.enemy, other)
			}
		}
		if len(f.land) == m.tiles[owner-1] {
			break
		}
	}
	f.reach = append(f.reach, f.enemy...)
	return f
}

// within walks out from the land in rings, using the space after the
// starting tiles for its queue. The land itself stays in board order.
func (f *frontier) within(g *ground.Ground, steps int, visit func(ground.Tile)) {
	clear(f.seen)
	for _, tile := range f.land {
		f.seen[tile-1] = true
	}
	queue := f.land
	start := 0
	for range steps {
		end := len(queue)
		if start == end {
			break
		}
		for _, tile := range queue[start:end] {
			for _, other := range g.Touching(tile) {
				if !f.seen[other-1] {
					f.seen[other-1] = true
					queue = append(queue, other)
					visit(other)
				}
			}
		}
		start = end
	}
	f.land = queue[:len(f.land)]
}
