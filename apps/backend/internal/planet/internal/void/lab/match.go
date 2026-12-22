package lab

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
)

const (
	Tick         = 250 * time.Millisecond
	TicksPerBeat = int(organism.Period / Tick)
	Bank         = 60
	Refill       = .4
)

type Scenario string

const (
	Contact  Scenario = "contact"
	Artery   Scenario = "artery"
	Embryo   Scenario = "embryo"
	Campaign Scenario = "campaign"
	Outbreak Scenario = "outbreak"
	Channel  Scenario = "channel"
)

func (s Scenario) Regulated() bool { return s == Outbreak || s == Channel }

type Tactics string

const (
	Scattered Tactics = "scattered"
	Mixed     Tactics = "mixed"
	Focused   Tactics = "focused"
)

// Pattern changes how the players arrive and spend. All use the same
// Strike, clock and biology as the person playing the standalone build.
type Pattern string

const (
	Steady   Pattern = "steady"
	Sessions Pattern = "sessions"
	Rally    Pattern = "rally"
)

type Options struct {
	Scenario Scenario
	// Opening sets the number of mature hearts for the campaign fixture.
	// A zero value selects three. It never scales with the player count.
	Opening int
	Others  int
	Effort  int
	Tactics Tactics
	Pattern Pattern
	Seed    uint64
}

func (o Options) valid() bool {
	return o.Others >= 0 && o.Others <= 25 && o.Effort >= 0 && o.Effort <= 100 &&
		(o.Tactics == Scattered || o.Tactics == Mixed || o.Tactics == Focused) &&
		(o.Pattern == Steady || o.Pattern == Sessions || o.Pattern == Rally)
}

type Hit struct {
	Tile               uint32
	Freed, Killed, You bool
}

type Counts struct {
	Clicks, Strikes, Saved, Kills int
}

type Match struct {
	Area         *Area
	Void         *organism.Invasion
	Options      Options
	Ticks        int
	Players, You Counts
	Tokens       float64
	Hits         []Hit
	Started      int
	Credits      map[string]int
	lastBeat     int
	bots         []pilot
	rand         *rand.Rand
	aim          *rand.Rand
}

var ErrOptions = errors.New("invalid test scenario or player settings")

func New(a *Area, o Options, r organism.Rules) (*Match, error) {
	if o.Pattern == "" {
		o.Pattern = Steady
	}
	if !o.valid() || a == nil || len(a.index) == 0 {
		return nil, ErrOptions
	}
	center := a.Centre
	left, right := a.nearest(-6, -.4), a.nearest(6, .4)
	seeds := []uint32{center}
	switch o.Scenario {
	case Contact, Outbreak, Channel:
	case Artery:
		seeds = []uint32{left, right}
	case Embryo:
		seeds = []uint32{left}
	case Campaign:
		sites := [...][2]float64{{-11, 1}, {10, -1}, {0, -12}, {1, 15}, {-24, 14}, {25, 13}}
		if o.Opening == 0 {
			o.Opening = 3
		}
		if o.Opening < 3 || o.Opening > len(sites) {
			return nil, ErrOptions
		}
		seeds = make([]uint32, 0, o.Opening)
		for _, place := range sites[:o.Opening] {
			seeds = append(seeds, a.nearest(place[0], place[1]))
		}
	default:
		return nil, ErrOptions
	}
	var v *organism.Invasion
	var err error
	switch o.Scenario {
	case Campaign:
		v, err = organism.StartMature(a, r, seeds...)
	case Outbreak:
		v, err = organism.Erupt(protectedArea{a}, r, a.Epicentre, a.Spore)
	case Channel:
		v, err = channel(a, r)
	default:
		v, err = organism.Start(a, r, seeds...)
	}
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", o.Scenario, err)
	}
	stream := rand.New(rand.NewPCG(o.Seed, 0xdefacedeed)) //nolint:gosec // Reproduce player bursts from a test seed.
	// Searching a larger front must not change who will play next or how
	// many clicks they will spend. Keep targeting off the schedule stream.
	aim := rand.New(rand.NewPCG(o.Seed, 0xac1dcafe)) //nolint:gosec // Replay the same decisions across tuning runs.
	m := &Match{Area: a, Void: v, Options: o, Tokens: Bank, rand: stream, aim: aim, Credits: make(map[string]int)}
	switch o.Scenario {
	case Contact:
		m.cluster(center, 2, false)
		// The teaching encounter starts just above exhaustion.
		v.Hearts[center].Reserve = 1
	case Artery, Embryo:
		m.cluster(left, 3, true)
		v.Hearts[left].Wounded = -1
		v.Hearts[left].Reserve = 14
		m.bridge(left, right)
		if o.Scenario == Artery {
			m.cluster(right, 3, true)
			v.Hearts[right].Reserve = 62
		} else {
			m.grow(right, left, 2)
			v.Hearts[left].Reserve = 53
			v.Cells[right].Investment = 14
		}
	case Campaign, Outbreak, Channel: // The rules own these openings.
	}
	m.Started = len(v.Cells)
	if o.Pattern == Steady {
		// In this fixture an established group is playing at the moment
		// the invasion starts. The two arrival profiles start cold.
		v.Power = float64(o.Others) * Refill
	}
	m.resize()
	return m, nil
}

func (m *Match) grow(center, source uint32, r int) {
	for _, id := range m.Area.disk(center, r) {
		if m.Void.Cells[id] == nil {
			m.Void.Cells[id] = &organism.Cell{HP: organism.Armor, Source: source, Hit: -2}
		}
	}
}

func (m *Match) cluster(id uint32, r int, mature bool) {
	h := m.Void.Hearts[id]
	h.Mature = mature
	m.grow(id, id, r)
	for _, t := range m.Area.disk(id, h.Radius()) {
		m.Void.Cells[t].Core = id
		m.Void.Cells[t].Source = id
	}
}

func (m *Match) bridge(left, right uint32) {
	path := m.Area.line(left, right)
	for i, id := range path {
		owner := left
		if i >= len(path)/2 && m.Void.Hearts[right] != nil {
			owner = right
		}
		m.grow(id, owner, 1)
	}
}

func (m *Match) Configure(others, effort int, tactics Tactics) bool {
	next := m.Options
	next.Others, next.Effort, next.Tactics = others, effort, tactics
	if !next.valid() {
		return false
	}
	if tactics != m.Options.Tactics || effort != m.Options.Effort {
		for i := range m.bots {
			m.bots[i].run = 0
			m.bots[i].until = 0
		}
	}
	m.Options = next
	m.resize()
	return true
}

func (m *Match) Active() bool { return len(m.Void.Cells) > 0 }

func (m *Match) Strike(id uint32) bool {
	if m.Tokens+1e-8 < 1 || !m.hit(id, true) {
		return false
	}
	m.Tokens = max(0, m.Tokens-1)
	return true
}

func (m *Match) hit(id uint32, you bool) bool {
	r := m.Void.Strike(id)
	if !r.Hit {
		return false
	}
	m.Hits = append(m.Hits, Hit{Tile: id, Freed: r.Liberated, Killed: r.Killed, You: you})
	if r.Liberated {
		m.Credits[m.Area.tile(id).Flag]++
	}
	record := func(c *Counts) {
		c.Clicks++
		c.Strikes++
		if r.Liberated {
			c.Saved++
		}
		if r.Killed {
			c.Kills++
		}
	}
	if you {
		record(&m.You)
	}
	record(&m.Players)
	return true
}

// Attack is for the shared rehearsal. Its host supplies each human's bank
// and tracks their own score. Simulated and real hits enter activity once.
func (m *Match) Attack(id uint32) (Hit, bool) {
	if !m.hit(id, false) {
		return Hit{}, false
	}
	return m.Hits[len(m.Hits)-1], true
}

// A visual client drains the hit list after reading it. Counters stay valid
// when the simulator runs an entire campaign without a renderer.
func (m *Match) Advance() {
	if !m.Active() || m.Void.Paused() {
		return
	}
	m.Ticks++
	m.Tokens = math.Min(Bank, m.Tokens+Tick.Seconds()*Refill)
	m.Hits = m.Hits[:0]
	opening := m.Void.Erupting()
	if !opening {
		for i := range m.bots {
			m.act(&m.bots[i])
		}
	}
	if m.Ticks%TicksPerBeat == 0 {
		m.Void.Step(m.Players.Clicks - m.lastBeat)
		if opening && !m.Void.Erupting() {
			m.Started = len(m.Void.Cells)
			if m.Options.Pattern == Steady {
				m.Void.Power = float64(m.Options.Others) * Refill
			}
		}
		m.lastBeat = m.Players.Clicks
	}
}

func (m *Match) Occupied() map[string]int {
	lost := make(map[string]int)
	for id := range m.Void.Cells {
		lost[m.Area.tile(id).Flag]++
	}
	return lost
}
