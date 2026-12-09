package match

import (
	"strconv"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

// Budget is ClickPlanet's: the clicks a seat holds, the most it holds, how fast they come back, and what the click it
// answers spent.
type Budget struct {
	cpratelimit.State
	Spent float64
}

type watch struct {
	at time.Time
}

func (w *watch) Now() time.Time {
	return w.at
}

func (m *Match) policy() cpratelimit.Policy {
	return cpratelimit.Policy{PerSecond: m.rules.ClicksPerSec, Burst: m.rules.ClickBurst, Tempo: 1}
}

// bank opens the clicks of every seat at now, each holding what held says: a nation's refill is one policy's, split
// evenly between its seats by ClickPlanet's pace.
func (m *Match) bank(now time.Time, held func(seat Seat, share float64) float64) {
	m.watch = &watch{at: now}
	m.clicks = cpratelimit.NewRuled("clicks", m.policy, 0, m.watch)
	for i := range m.seats {
		share := 1 / float64(m.seated(m.seats[i].Nation))
		m.seats[i].payer = cpratelimit.Key{
			Name: strconv.Itoa(i), Pace: share, Since: now, Start: held(m.seats[i], share),
		}
		m.clicks.TakeAll(0, m.seats[i].payer)
	}
}

func (m *Match) opening(_ Seat, share float64) float64 {
	return float64(m.rules.ClickBurst) * share
}

func (m *Match) priceOf(seat int, tile ground.Tile) float64 {
	owner := m.owners[tile-1]
	if owner == 0 || owner == m.nations[m.seats[seat].Nation].Owner() {
		return 1
	}
	return m.rules.EnemyClickCost
}

func (m *Match) pay(seat int, cost float64) bool {
	allowed, _ := m.clicks.TakeAll(cost, m.seats[seat].payer)
	return allowed
}

func (m *Match) stock(seat int) cpratelimit.State {
	if m.phase != Playing {
		return cpratelimit.State{}
	}
	return m.clicks.Peek(m.seats[seat].payer)
}

// BudgetOf is what the guest's seat holds at now: none for a guest with no seat, or while the match does not play.
func (m *Match) BudgetOf(guest string, now time.Time) Budget {
	seat := m.SeatOf(guest)
	if seat < 0 || m.phase != Playing {
		return Budget{}
	}
	if now.After(m.watch.at) {
		m.watch.at = now
	}
	return Budget{State: m.stock(seat)}
}
