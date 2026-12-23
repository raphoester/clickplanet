package lab

import (
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Every pilot has a separate bank. Bursts and the gaps between them are
// staggered. A pilot attacking elsewhere also feeds the global activity rate.
type pilot struct {
	bank, refill  float64
	target        uint32
	wait, run     int
	until         int
	defends, aims bool
}

func (m *Match) resize() {
	n := m.Options.Others
	if n < len(m.bots) {
		m.bots = m.bots[:n]
	}
	for len(m.bots) < n {
		p := pilot{refill: Refill}
		switch m.Options.Pattern {
		case Steady:
			p.bank, p.wait = m.rand.Float64()*5, m.rand.IntN(35)
		case Sessions:
			p.bank, p.wait = m.rand.Float64()*Bank, m.rand.IntN(90)
			if m.rand.IntN(4) == 0 {
				p.refill /= 2 // a guest past the fast start
			}
		case Rally:
			// Spread the chosen fraction over whole people. At 12 players
			// and 20%, two or three arrive dedicated to the attack.
			p.bank, p.wait, p.run = Bank, m.rand.IntN(5), Bank
			p.defends = len(m.bots)*100+m.rand.IntN(100) < n*m.Options.Effort
			p.aims = m.aimed()
		}
		m.bots = append(m.bots, p)
	}
}

func (m *Match) aimed() bool {
	pick := m.rand.IntN(3)
	return m.Options.Tactics == Focused || (m.Options.Tactics == Mixed && pick == 0)
}

func (m *Match) act(p *pilot) {
	p.bank = min(Bank, p.bank+Tick.Seconds()*p.refill)
	if p.wait > 0 {
		p.wait--
		return
	}
	if p.run == 0 {
		// Keep the same goal throughout a visit. Waiting away from the map
		// refills only this player's bank and creates no activity.
		if m.Options.Pattern == Sessions && p.until > 0 && m.Ticks >= p.until {
			p.until = 0
			p.wait = 40 + m.rand.IntN(241)
			return
		}
		p.run = 3 + m.rand.IntN(9)
		if p.until == 0 {
			p.defends = m.rand.IntN(100) < m.Options.Effort
			p.aims = m.aimed()
			if m.Options.Pattern == Sessions {
				p.until = m.Ticks + 100 + m.rand.IntN(381)
			}
		}
		p.target = 0
	}
	if p.bank+1e-8 < 1 {
		// Wait to fund the rest of the burst. No server tick gives a free click.
		p.wait = max(1, int((float64(p.run)-p.bank)/(p.refill*Tick.Seconds()))-1)
		return
	}
	if p.defends {
		if !m.Void.Exposed(p.target) {
			p.target = m.pick(p)
		}
		if p.target == 0 || !m.hit(p.target, false) {
			p.run = 0
			return
		}
	} else {
		m.Players.Clicks++
	}
	p.bank = max(0, p.bank-1)
	p.run--
	if p.run == 0 {
		p.wait = 5 + m.rand.IntN(32)
	} else if m.rand.IntN(4) == 0 {
		p.wait = 1
	}
}

func (m *Match) pick(p *pilot) uint32 {
	front := m.Void.Front()
	if len(front) == 0 {
		return 0
	}
	if p.target == 0 && !p.aims {
		return front[m.aim.IntN(len(front))]
	}
	// In the Channel drill, coordinated players know the objective and
	// attack the same marked anchors that are visible on the player map.
	// Keep the other scenarios' targeting and random streams unchanged.
	var anchors *cpcolls.Set[uint32]
	if p.aims && m.Options.Scenario == Channel {
		anchors = cpcolls.NewSet[uint32]()
		for _, l := range m.Void.Filaments() {
			anchors.Add(l.From, l.To)
		}
	}
	best := math.Inf(1)
	var chosen uint32
	for _, id := range front {
		t := m.Area.tile(id)
		c := m.Void.Cells[id]
		score := m.aim.Float64()
		if p.target != 0 {
			last := m.Area.tile(p.target)
			score += math.Hypot(last.X-t.X, last.Y-t.Y)
		}
		if p.aims {
			if anchors.Contains(id) {
				score -= 60
			}
			// Prefer finishing damaged cells, then cut towards the core of one front.
			if c.Investment > 0 {
				score -= 40
			}
			if c.Core > 0 {
				score -= 10
			}
			// Finish exposed hearts first. Only ordinary tissue has
			// armour, and the supplier's energy is scored below.
			score += float64(c.HP) * 2
			if h := m.Void.Hearts[c.Source]; h != nil {
				heart := m.Area.tile(h.Tile)
				score += math.Hypot(heart.X-t.X, heart.Y-t.Y)
				score += float64(h.Reserve) / float64(h.Capacity()) * 4
			} else {
				score += 20
			}
		}
		if score < best {
			best, chosen = score, id
		}
	}
	return chosen
}
