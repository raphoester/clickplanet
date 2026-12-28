// Package organism simulates an invasion on a land graph. Its host supplies site
// facts and serializes accepted hits, controls and beats for one organism.
package organism

import (
	"errors"
	"math"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	Period         = 1500 * time.Millisecond
	Armor          = 3 // two shields and the final strike
	Gestation      = 30
	Necrosis       = 12
	MaxBridge      = 8
	youngCapacity  = 36
	matureCapacity = 144
	matureReserve  = 36 // held back from ordinary growth
)

type Ground interface {
	Passages() []Passage
	Neighbours(tile uint32) []uint32
	// Site is consulted when taking a new tile, never to change the flag underneath.
	Site(tile uint32) Site
}

type Site uint8

const (
	Vacant Site = iota
	Settled
	Protected
)

// Typical is the long-run rate of accepted clicks per second, frozen at launch.
type Rules struct {
	Typical float64
	Share   float64
}

func DefaultRules() Rules {
	// Some energy goes to gestation or dies with a heart. At the reference
	// pace, .41 put the half-hour territorial equilibrium near 40% of clicks.
	return Rules{Typical: 12 * .4, Share: .41}
}

func (r Rules) Income(power float64) float64 {
	if power <= 0 {
		return 0
	}
	return r.Share * r.Typical * math.Pow(power/r.Typical, .90) * Period.Seconds()
}

type Cell struct {
	HP   int // ordinary tissue only. A heart lives on its reserve.
	Core uint32
	Thin bool // one-hit tissue has no missing armour to repair
	// A positive investment is an embryo, including when gestation is paused.
	Investment int
	Hit        int // last strike on this tile, including a heart's lobes
	Born       int
	Source     uint32
	Sponsor    uint32 // read only to repair pre-local-territory checkpoints
	Isolated   int
	Sap        int
}

type Heart struct {
	Tile uint32
	// Founding site shared with descendants, including after the founder dies.
	Home              uint32
	Reserve           int
	Mature            bool
	Level, Experience int
	Wounded           int
	Credit            float64
	// Local birth site. A reservation is not an embryo and carries no energy.
	Nest        uint32
	Moved       int    // last relocation, carried over a restart
	From        uint32 // previous centre, only in the relocation patch
	AidFrom     uint32 // the donor on the latest beat
	Aid         uint8
	RemoteAid   bool
	Contracting bool // drew energy from outer tissue on the latest beat
}

// Repairs and rescues can draw on the emergency reserve, but never
// deliberately spend the last point of life. Attacks and traps can.
func (h *Heart) spendable() int { return max(0, h.Reserve-1) }

func (h *Heart) Capacity() int {
	if h.Mature {
		return matureCapacity
	}
	return youngCapacity
}

// Mature hearts keep a deeper emergency reserve. Only the surplus may
// be spent on expansion, an embryo or a rescue of another heart.
func (h *Heart) emergency() int {
	if h.Mature {
		return matureReserve
	}
	return h.Capacity() / 3
}

func (h *Heart) Radius() int {
	if h.Mature {
		return 2
	}
	return 1
}

type Transfer struct {
	Path   []uint32
	Energy int
}

// The state contains no player identity or country. Removing a cell reveals
// the underlying tile; neither destruction nor decay awards a PvP capture.
type Invasion struct {
	Activity
	Rules     Rules
	Beat      int
	Cells     map[uint32]*Cell
	Hearts    map[uint32]*Heart
	Freed     map[uint32]int
	fallen    []uint32 // dead centres pending the next public pulse
	Transfers []Transfer
	ground    Ground
	blocked   *cpcolls.Set[uint32] // a shield, mine or trap resisted this beat
	sea       sea
	event     *event
	supply    supplyGraph
	motion    *migration
}

var (
	ErrLaunch = errors.New("invalid invasion settings")
	ErrSeed   = errors.New("the heart needs a free site with six neighbours")
)

func Start(ground Ground, r Rules, seeds ...uint32) (*Invasion, error) {
	if ground == nil || len(seeds) == 0 || !(r.Typical > 0) || math.IsInf(r.Typical, 0) || !(r.Share > 0 && r.Share <= 1) {
		return nil, ErrLaunch
	}
	v := &Invasion{
		ground: ground, sea: newSea(ground.Passages()), Rules: r, Activity: Activity{Average: r.Typical},
		Cells: make(map[uint32]*Cell), Hearts: make(map[uint32]*Heart), Freed: make(map[uint32]int),
	}
	for _, id := range seeds {
		if id == 0 || ground.Site(id) == Protected || len(ground.Neighbours(id)) != 6 {
			return nil, ErrSeed
		}
		for _, t := range append([]uint32{id}, ground.Neighbours(id)...) {
			if t == 0 || v.Cells[t] != nil || ground.Site(t) == Protected {
				return nil, ErrSeed
			}
			v.Cells[t] = &Cell{HP: Armor, Core: id, Source: id, Hit: -2}
		}
		v.addHeart(id, youngCapacity/2)
	}
	return v, nil
}

// A newly formed heart replaces the tissue at its centre completely.
func (v *Invasion) addHeart(id uint32, energy int) *Heart {
	h := &Heart{Tile: id, Reserve: energy, Wounded: -4, Level: firstLevel}
	if parent := v.Hearts[v.Cells[id].Source]; parent != nil {
		h.Home = parent.Home
	}
	v.Hearts[id] = h
	c := v.Cells[id]
	c.HP, c.Core, c.Source, c.Isolated = 0, id, id, 0
	return h
}

func sorted[T any](items map[uint32]T) []uint32 {
	ids := make([]uint32, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func (v *Invasion) edge(id uint32) bool {
	if len(v.ground.Neighbours(id)) < 6 {
		return true
	}
	for _, t := range v.ground.Neighbours(id) {
		if v.Cells[t] == nil {
			return true
		}
	}
	return false
}

// A player may attack from any country. Only the exposed tissue is vulnerable.
// The pumping centre is covered until the last attached lobe is gone.
// A strand regrown across the breach covers it on contact, too.
func (v *Invasion) Exposed(id uint32) bool {
	if v.Erupting() || v.Paused() {
		return false
	}
	c := v.Cells[id]
	if c == nil || !v.edge(id) {
		return false
	}
	if id == c.Core {
		for _, t := range v.ground.Neighbours(id) {
			if v.Cells[t] != nil {
				return false
			}
		}
	}
	return true
}

type Impact struct{ Hit, Liberated, Killed bool }

func (v *Invasion) Strike(id uint32) Impact {
	if !v.Exposed(id) {
		return Impact{}
	}
	return v.hit(id)
}

// Enclose applies pressure throughout a pocket whose entire wall the
// caller holds. A sealed lobe or heart takes the same hit as an exposed one.
func (v *Invasion) Enclose(id uint32) Impact {
	if v.Erupting() || v.Paused() || v.Cells[id] == nil {
		return Impact{}
	}
	return v.hit(id)
}

func (v *Invasion) hit(id uint32) Impact {
	v.interrupt(id)
	c := v.Cells[id]
	h := v.Hearts[id]
	if h != nil {
		v.drain(h, 1)
		if h.Reserve > 0 {
			return Impact{Hit: true}
		}
	} else {
		c.Hit = v.Beat
		c.HP--
		if source := v.Hearts[c.Source]; source != nil && (c.Core != 0 || c.HP == 0) {
			source.Wounded = v.Beat
			if c.Core != 0 {
				v.Cells[source.Tile].Hit = v.Beat
			}
		}
		if c.HP > 0 {
			return Impact{Hit: true}
		}
		v.release(id)
	}
	if v.event != nil {
		v.respond(len(v.Cells), false)
	}
	return Impact{Hit: true, Liberated: true, Killed: h != nil}
}

// A hit or an intercepted advance can spend the final unit. Remove
// the heart immediately, before any income, transfer or repair.
func (v *Invasion) drain(h *Heart, loss int) {
	v.recall(h)
	h.Wounded = v.Beat
	v.Cells[h.Tile].Hit = v.Beat
	h.Reserve = max(0, h.Reserve-loss)
	if h.Reserve == 0 {
		v.release(h.Tile)
	}
}

func (v *Invasion) discardSpentHearts() {
	for id, h := range v.Hearts {
		if h.Reserve <= 0 {
			v.release(id)
		}
	}
}

func (v *Invasion) release(id uint32) {
	if v.event != nil && v.Hearts[id] != nil {
		v.event.trend.Deaths++
	}
	if v.motion != nil && v.Hearts[id] != nil {
		v.fallen = append(v.fallen, id)
		// Record the family before deleting the heart. The next supply flood
		// has no way to tell who held a tile that was completely stripped.
		if c := v.motion.colonies[v.Hearts[id].Home]; c != nil && c.Arrived > 0 && c.Established && c.underAttack(v.Beat) {
			if c.Fallen == 0 || id < c.Fallen {
				c.Fallen = id
			}
		}
		if v.motion.Charge == id {
			v.motion.abort()
		}
	}
	delete(v.Hearts, id)
	v.sever(id)
	delete(v.Cells, id)
	v.Freed[id] = v.Beat
}

// A lethal hit is journalled one tile at a time. On the next pulse
// the network gives up an extra ring while settling a distant colony.
// The old territory may already have changed hands during isolation.
// Never take a living neighbour's core or a paid embryo with it.
func (v *Invasion) retract() {
	if len(v.fallen) == 0 {
		return
	}
	loss := slices.Min(v.fallen)
	recovered := 0
	rings := 3
	if v.settling() {
		rings++
	}
	sites, _ := routes(v.ground, v.fallen, rings)
	v.fallen = nil
	for _, id := range sites {
		c := v.Cells[id]
		if c == nil || c.Investment > 0 || c.Core != 0 && v.Hearts[c.Core] != nil {
			continue
		}
		recovered += c.HP
		v.release(id)
	}
	if v.motion != nil {
		d := &v.motion.dispersal
		d.Loss, d.At, d.Pending, d.Outpost = loss, v.Beat, recovered >= reclaimed, 0
		// Give an outpost the shared response even if a lower-numbered
		// heart on the mainland also fell during this pulse.
		for _, c := range v.motion.colonies {
			if c.Fallen != 0 && (d.Outpost == 0 || c.Fallen < d.Loss) {
				d.Loss, d.Outpost = c.Fallen, c.Site
			}
			c.Fallen = 0
		}
	}
}

// End removes the overlay at once. There is no strike, liberation credit
// or automatic relaunch, even if the opening was still in progress.
func (v *Invasion) End() {
	clear(v.Cells)
	clear(v.Hearts)
	clear(v.Freed)
	v.fallen = nil
	v.sea = sea{}
	v.supply = supplyGraph{}
	v.motion = nil
	v.Transfers = nil
	if e := v.event; e != nil {
		e.clearPlans()
		e.settings.Paused = false
		e.windowLimit, e.cooldown = 0, 0
		v.clearResponse()
	}
}

// Step receives accepted human clicks everywhere, including strikes. No
// population counter, idle tab or simulated action by the Void feeds it.
func (v *Invasion) Step(clicks int) {
	// Clear any depleted heart before sap, income or a donor can revive it.
	v.discardSpentHearts()
	if len(v.Cells) == 0 {
		return
	}
	v.Observe(clicks)
	if v.Paused() {
		return
	}
	v.Beat++
	if v.blocked != nil {
		v.blocked.Clear()
	}
	v.Transfers = nil
	if v.Erupting() {
		v.advanceWave()
		return
	}
	v.retract()
	if e := v.event; e != nil {
		before := len(v.Cells)
		v.beginBeat(before)
		defer func() {
			// Growth and necrosis can themselves cross a threshold on the
			// last beat of a window. Check before rotating the reference.
			v.respond(len(v.Cells), true)
			e.endBeat(before, len(v.Cells))
		}()
	}
	// Give players half a minute to build on a victory. Emergency
	// repairs still have their own smaller budget and reaction time.
	rest := 8
	if v.motion != nil {
		rest = WindowBeats
	}
	for t, at := range v.Freed {
		if v.Beat-at > rest {
			delete(v.Freed, t)
		}
	}
	v.advanceMigration()
	groups, fragments := v.partition()
	if v.advanceSea() || len(v.Hearts) != len(groups) {
		// A landing can save an orphan, or a trap can kill the paying
		// heart. Reassign tissue before feeding, transfers or necrosis.
		groups, fragments = v.partition()
	}
	if v.roam(groups) {
		groups, fragments = v.partition()
	}
	v.advanceLevels(groups)
	v.prepareColonies(groups)
	// Plan new flights and their energy pledges against the actual
	// donors remaining after relief. A confirmed flight keeps priority.
	if v.reinforce(groups) {
		groups, fragments = v.partition()
		v.prepareColonies(groups)
	}
	if v.seed(groups) {
		// Only a successful landing changes the partition. No new heart
		// collects or spends energy on its first beat.
		groups, fragments = v.partition()
		v.prepareColonies(groups)
	}
	source := v.balanceTerritory(groups)
	v.planNurseries(groups)
	v.feed(groups)
	v.contract(groups)
	v.support(groups)
	// With no surviving heart or viable embryo, nothing can reattach.
	// Collapse on the next beat instead of waiting out the rescue window.
	extinct := len(v.Hearts) == 0
	for _, f := range fragments {
		if f.bud != 0 && v.Cells[f.bud].Investment+f.sap >= Gestation {
			extinct = false
		}
	}
	if extinct {
		for id := range v.Cells {
			v.release(id)
		}
		return
	}
	previousHearts := len(v.Hearts)
	for _, f := range fragments {
		v.survive(f)
	}
	if v.Power > 0 && v.canOccupy() {
		v.secure(groups)
	} else {
		v.supply.unsupported = nil
	}
	parent := v.disperse(groups)
	for _, g := range groups {
		if g != parent && g.heart.Reserve > 0 && !v.inTransit(g.heart) {
			v.tend(g)
		}
	}
	if source != nil {
		v.withdraw(groups, source)
	}
	v.dispatch()
	// New tissue touching a chamber is one of its lobes immediately,
	// including when the strand grew from the severed side.
	for _, root := range v.Centres() {
		h := v.Hearts[root]
		for _, near := range v.ground.Neighbours(h.Tile) {
			c := v.Cells[near]
			if c != nil && c.Born == v.Beat && c.Core == 0 && c.Investment == 0 {
				c.Core, c.Source, c.Isolated = h.Tile, h.Tile, 0
			}
		}
	}
	if len(v.Hearts) != previousHearts {
		// A new heart changes the entire border with its neighbours, not
		// just its lobes. Publish the new territories before the next tap.
		v.partition()
	}
}

func (v *Invasion) feed(groups []*basin) {
	for _, g := range groups {
		g.lastDonor = g.heart.AidFrom
		g.heart.AidFrom, g.heart.Aid, g.heart.RemoteAid = 0, 0, false
	}
	if len(groups) == 0 || v.Power == 0 {
		return
	}
	share := v.Rules.Income(v.Power) / float64(len(groups))
	factor, recovery := 1.0, 0.0
	focus := false
	if v.event != nil {
		factor = incomeMultiplier(v.event.strength())
		recovery = incomeMultiplier(v.event.recoveryPoints())
		// Once the world has a network, it has a single donor system.
		focus = v.motion == nil && v.event.outbreak() && v.event.settings.Automatic && factor > 1 && len(groups) > 1
	}
	var available, needed float64
	for _, g := range groups {
		g.income, g.shift = 0, 0
		// A heart and its lobes live off stored energy. Only the body
		// can collect fresh income. Never redistribute a severed share.
		if g.body == 0 {
			continue
		}
		h := g.heart
		limit := 4.0
		if h.Mature {
			limit = 9
		}
		// Limit what can reach the heart, not its share of a quiet
		// world's income. Each attached neighbour carries one sixth of
		// the maximum rate. Each outer tile collects at most one unit.
		g.links = 0
		for _, id := range v.ground.Neighbours(h.Tile) {
			if c := v.Cells[id]; c != nil && c.Source == h.Tile {
				g.links++
			}
		}
		rate := factor
		if recovery > 0 && !g.freshHit && !g.guarding && len(g.injured) == 0 && v.Beat-h.Wounded > quietBeats {
			rate += recovery
		}
		capacity := min(float64(g.body), rate*limit*float64(g.links)/6)
		g.income = min(capacity, rate*share)
		// During the repair delay, damage interrupts a quarter of this
		// heart's collection. Multiple hits never stack or feed an ally.
		if v.motion != nil && g.freshHit {
			g.income *= .75
		}
		if !focus {
			continue
		}
		// Divert only fresh bonus income. Never drain a distant heart's
		// reserve, and do not send more than a wounded core can use.
		if v.defendingCore(h) {
			room := float64(h.Capacity()-h.Reserve) - h.Credit
			g.shift = max(0, min(room, capacity)-g.income)
			needed += g.shift
		} else {
			surplus := min(g.income/2, max(0, g.income-share))
			g.shift = -surplus
			available += surplus
		}
	}
	// Allocate proportionally on both sides. Unused power stays with its
	// original recipients and total income cannot exceed the world budget.
	var give, take float64
	if pool := min(available, needed); pool > 0 {
		give, take = pool/available, pool/needed
	}
	for _, g := range groups {
		if g.body == 0 {
			continue
		}
		ratio := give
		if g.shift > 0 {
			ratio = take
		}
		g.income += g.shift * ratio
	}
	for _, g := range groups {
		if g.body == 0 {
			continue
		}
		h := g.heart
		h.Credit += g.income
		grant := int(h.Credit)
		h.Credit -= float64(grant)
		h.Reserve = min(h.Capacity(), h.Reserve+grant)
	}
}
