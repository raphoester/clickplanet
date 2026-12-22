package void

import (
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	ColonySize    = 400
	OpeningSize   = 2 * ColonySize
	OpeningBeats  = 10
	SporeBeat     = 4
	CounterBeats  = 20
	OpeningEnergy = 48
	openingHearts = 6
	openingRadius = 18
	// The Channel drill and saved single-front eruptions keep their original curve.
	localSize = 507
)

var ErrFootprint = errors.New("the outbreak needs room for six hearts per colony")

// Both colonies draw from the same worldwide activity budget.
func OutbreakRules() Rules {
	r := DefaultRules()
	r.Share = .40
	return r
}

// Erupt starts on one tile. The only jump is a single airborne spore.
// Neither plan reserves territory. A late protection can strand a branch
// or stop the spore entirely, but can never divert it to another player.
func Erupt(ground Ground, r Rules, centre, spore uint32) (*Invasion, error) {
	if spore == 0 || spore == centre {
		return nil, ErrFootprint
	}
	v, err := erupt(ground, r, centre, ColonySize)
	if err != nil {
		return nil, err
	}
	second, err := planWave(ground, spore, ColonySize)
	if err != nil {
		return nil, err
	}
	occupied := cpcolls.NewSet(v.event.wave.order...)
	for _, id := range second.order {
		if occupied.Contains(id) {
			return nil, ErrFootprint
		}
	}
	v.event.spore, v.event.second = spore, second
	return v, nil
}

// EruptSingle opens just the first colony with the same energy and
// counterattack window as the two-front world event.
func EruptSingle(ground Ground, r Rules, centre uint32) (*Invasion, error) {
	v, err := erupt(ground, r, centre, ColonySize)
	if err != nil {
		return nil, err
	}
	v.event.single = true
	return v, nil
}

// EruptLocal reproduces the original single-front Channel exercise.
func EruptLocal(ground Ground, r Rules, centre uint32) (*Invasion, error) {
	return erupt(ground, r, centre, localSize)
}

func erupt(ground Ground, r Rules, centre uint32, size int) (*Invasion, error) {
	v, err := Start(ground, r, centre)
	if err != nil {
		return nil, err
	}
	wave, err := planWave(ground, centre, size)
	if err != nil {
		return nil, err
	}
	for id := range v.Cells {
		if id != centre {
			delete(v.Cells, id)
		}
	}
	v.event = &event{
		origin: centre, wave: wave,
		settings: DefaultSettings(),
	}
	return v, nil
}

type wave struct {
	roots    []uint32
	order    []uint32
	consumed int
}

// The breadth-first tree stays local even on a world with millions of tiles.
type route struct {
	parent uint32
	depth  int
}

func routes(g Ground, from []uint32, radius int) ([]uint32, map[uint32]route) {
	queue := make([]uint32, 0, len(from))
	reached := make(map[uint32]route)
	for _, id := range from {
		if _, seen := reached[id]; !seen {
			queue = append(queue, id)
			reached[id] = route{}
		}
	}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		d := reached[id].depth + 1
		if d > radius {
			break
		}
		for _, next := range g.Neighbours(id) {
			if _, seen := reached[next]; next == 0 || seen || g.Site(next) == Protected {
				continue
			}
			reached[next] = route{parent: id, depth: d}
			queue = append(queue, next)
		}
	}
	return queue, reached
}

// CanRoot cheaply rejects coastlines and holes in a founding heart's
// three rings before a geographic search spends a full colony plan.
func CanRoot(g Ground, centre uint32) bool {
	if centre == 0 || g.Site(centre) == Protected || len(g.Neighbours(centre)) != 6 {
		return false
	}
	ring, _ := routes(g, []uint32{centre}, 3)
	return len(ring) >= matureSize
}

// Secondary chambers grow along five veins, not as independent spawns.
// Spread their tips around the eighth ring, away from each other and from
// holes in the board. The order follows the veins before filling in lobes.
func planWave(g Ground, centre uint32, size int) (*wave, error) {
	if !CanRoot(g, centre) {
		return nil, ErrFootprint
	}
	area, tree := routes(g, []uint32{centre}, openingRadius)
	if len(area) < size {
		return nil, ErrFootprint
	}
	tips := make([]uint32, 0)
	for _, id := range area {
		if tree[id].depth == 8 && CanRoot(g, id) {
			tips = append(tips, id)
		}
	}
	w := &wave{roots: []uint32{centre}, consumed: 1}
	veins := []uint32{centre}
	for len(w.roots) < openingHearts {
		_, near := routes(g, w.roots, 8)
		var choice uint32
		best := -1
		for _, id := range tips {
			d := near[id].depth
			if d < 7 {
				continue
			}
			score := d*256 + int((id*2654435761)>>24)
			if score > best {
				best, choice = score, id
			}
		}
		if choice == 0 {
			return nil, ErrFootprint
		}
		w.roots = append(w.roots, choice)
		for id := choice; id != centre; id = tree[id].parent {
			veins = append(veins, id)
		}
	}
	_, along := routes(g, veins, openingRadius)
	// A bounded frontier, with a reproducible tie break independent of map
	// iteration. Even a high-priority tip must be reached from its parent.
	scores := make(map[uint32]int, len(area))
	for _, id := range area {
		scores[id] = tree[id].depth*8 + along[id].depth*13 + int(id*2246822519>>27)
		if tree[id].depth == 1 {
			scores[id] = 0
		}
	}
	type candidate struct {
		id   uint32
		cost int
	}
	delete(scores, centre)
	edge := []candidate{{id: centre}}
	for len(w.order) < size {
		best := 0
		for i, site := range edge {
			if site.cost < edge[best].cost {
				best = i
			}
		}
		id := edge[best].id
		w.order = append(w.order, id)
		edge[best] = edge[len(edge)-1]
		edge = edge[:len(edge)-1]
		for _, n := range g.Neighbours(id) {
			if cost, ok := scores[n]; ok {
				edge = append(edge, candidate{n, cost})
				delete(scores, n)
			}
		}
	}
	if size == ColonySize && !w.viable(g) {
		return nil, ErrFootprint
	}
	return w, nil
}

// Forecast against the actual partition, including holes and supply ties.
// In particular, six centres on a narrow coast needn't mean six mature hearts.
func (w *wave) viable(g Ground) bool {
	v := &Invasion{ground: g, Cells: make(map[uint32]*Cell, len(w.order)), Hearts: make(map[uint32]*Heart)}
	for _, id := range w.order {
		v.Cells[id] = &Cell{HP: Armor}
	}
	for _, id := range w.roots {
		if v.Cells[id] == nil {
			return false
		}
		v.addHeart(id, 1)
	}
	groups, _ := v.partition()
	for _, group := range groups {
		if len(group.cells) < matureSize || !v.fullRing(group.heart.Tile) {
			return false
		}
	}
	return true
}

// ColonyClaims lets a host compare candidate sites without launching an
// event, constructing sea routes, or modifying any of the underlying claims.
func ColonyClaims(g Ground, centre uint32) (int, error) {
	w, err := planWave(g, centre, ColonySize)
	if err != nil {
		return 0, err
	}
	held := 0
	for _, id := range w.order {
		if g.Site(id) == Settled {
			held++
		}
	}
	return held, nil
}

func (v *Invasion) Erupting() bool { return v.event != nil && v.event.wave != nil }

func (w *wave) target(age, duration int) int {
	if age == 1 {
		return 7
	}
	return 1 + (len(w.order)-1)*age*age/(duration*duration)
}

func (v *Invasion) spread(w *wave, age, duration int) {
	// A quadratic area curve. This is a fixed budget with a hard deadline,
	// independent of activity, admin strength or attempted attacks.
	target := w.target(age, duration)
	for _, id := range w.order[w.consumed:target] {
		if v.Cells[id] != nil || v.ground.Site(id) == Protected {
			continue
		}
		for _, n := range v.ground.Neighbours(id) {
			if c := v.Cells[n]; c != nil {
				v.Cells[id] = &Cell{HP: Armor, Source: c.Source, Born: v.Beat, Hit: -2}
				break
			}
		}
	}
	w.consumed = target
	for _, root := range w.roots {
		if v.Hearts[root] != nil || v.Cells[root] == nil {
			continue
		}
		ready := true
		for _, n := range v.ground.Neighbours(root) {
			if v.Cells[n] == nil {
				ready = false
				break
			}
		}
		if ready {
			v.addHeart(root, youngCapacity/2)
		}
	}
}

func (v *Invasion) advanceWave() {
	e := v.event
	v.spread(e.wave, v.Beat, OpeningBeats)
	if e.second != nil && v.Beat >= SporeBeat {
		if v.Beat == SporeBeat && v.ground.Site(e.spore) != Protected {
			v.Cells[e.spore] = &Cell{Born: v.Beat, Hit: -2}
			v.addHeart(e.spore, youngCapacity/2)
		}
		if v.Cells[e.spore] != nil {
			v.spread(e.second, v.Beat-SporeBeat, OpeningBeats-SporeBeat)
		} else {
			e.second.consumed = e.second.target(v.Beat-SporeBeat, OpeningBeats-SporeBeat)
		}
	}
	groups, _ := v.partition()
	for _, g := range groups {
		h := g.heart
		if !h.Mature && len(g.cells) >= matureSize && v.fullRing(h.Tile) {
			h.Mature = true
			h.Reserve = h.emergency()
			if e.outbreak() {
				h.Reserve = OpeningEnergy
			}
		}
		v.markCore(h)
	}
	if v.Beat == OpeningBeats {
		e.wave, e.second = nil, nil
		e.startCombat(len(v.Cells), len(v.Hearts))
	}
}
