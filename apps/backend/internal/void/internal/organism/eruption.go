package organism

import (
	"errors"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	MaxFronts     = 5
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

var (
	ErrFootprint = errors.New("the outbreak needs room for six hearts per colony")
	ErrOverlap   = errors.New("the opening colonies overlap. Choose sites farther apart")
)

// All colonies draw from the same worldwide activity budget.
func OutbreakRules() Rules {
	r := DefaultRules()
	r.Share = .40
	return r
}

// Erupt validates every colony before publishing the first tile. All spores
// fly together. A late protection can block one without rerouting the others.
func Erupt(ground Ground, r Rules, centre, spore uint32, extra ...uint32) (*Invasion, error) {
	if spore == 0 || spore == centre || len(extra) > MaxFronts-2 {
		return nil, ErrFootprint
	}
	v, err := erupt(ground, r, centre, ColonySize)
	if err != nil {
		return nil, err
	}
	occupied := cpcolls.NewSet(v.event.wave.order...)
	for _, tile := range append([]uint32{spore}, extra...) {
		w, err := planWave(ground, tile, ColonySize)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(w.order, occupied.Contains) {
			return nil, ErrOverlap
		}
		occupied.Add(w.order...)
		v.event.landings = append(v.event.landings, landing{tile, w})
		v.event.rememberShields(ground, w)
	}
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
	v.event.rememberShields(ground, wave)
	return v, nil
}

type wave struct {
	roots    []uint32
	order    []uint32
	consumed int
}

type landing struct {
	tile uint32
	plan *wave // released on entry into combat, keeping the map marker
}

// A shield already present at launch stays on the underlying claim. Record
// only planned sites and only until the wave ends. A new layer placed ahead
// of the wave still blocks that tile, including a spore's landing site.
type shieldedGround interface {
	OpeningShields(id uint32) int
}

func (e *event) rememberShields(g Ground, w *wave) {
	shields, ok := g.(shieldedGround)
	if !ok {
		return
	}
	for _, id := range w.order {
		if level := shields.OpeningShields(id); level > 0 {
			if e.openingShields == nil {
				e.openingShields = make(map[uint32]int)
			}
			e.openingShields[id] = level
		}
	}
}

func (v *Invasion) canEruptAt(id uint32) bool {
	if v.ground.Site(id) == Protected {
		return false
	}
	shields, ok := v.ground.(shieldedGround)
	return !ok || shields.OpeningShields(id) <= v.event.openingShields[id]
}

func (e *event) clearPlans() {
	e.wave = nil
	e.openingShields = nil
	for i := range e.landings {
		e.landings[i].plan = nil
	}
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

// Footprint lets the host reject overlapping previews without a second plan.
type Footprint struct {
	Tiles []uint32
	Held  int
}

func PlanColony(g Ground, centre uint32) (Footprint, error) {
	w, err := planWave(g, centre, ColonySize)
	if err != nil {
		return Footprint{}, err
	}
	held := 0
	for _, id := range w.order {
		if g.Site(id) == Settled {
			held++
		}
	}
	return Footprint{Tiles: w.order, Held: held}, nil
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
		if v.Cells[id] != nil || !v.canEruptAt(id) {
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
		if h := v.Hearts[root]; h != nil {
			h.Home = w.roots[0]
			continue
		}
		if v.Cells[root] == nil {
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
			v.addHeart(root, youngCapacity/2).Home = w.roots[0]
		}
	}
}

func (v *Invasion) advanceWave() {
	e := v.event
	v.spread(e.wave, v.Beat, OpeningBeats)
	if v.Beat >= SporeBeat {
		age, duration := v.Beat-SporeBeat, OpeningBeats-SporeBeat
		for _, l := range e.landings {
			if age == 0 && v.canEruptAt(l.tile) {
				v.Cells[l.tile] = &Cell{Born: v.Beat, Hit: -2}
				v.addHeart(l.tile, youngCapacity/2)
			}
			if v.Cells[l.tile] != nil {
				v.spread(l.plan, age, duration)
			} else {
				l.plan.consumed = l.plan.target(age, duration)
			}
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
		e.clearPlans()
		e.startCombat(len(v.Cells), len(v.Hearts))
	}
}
