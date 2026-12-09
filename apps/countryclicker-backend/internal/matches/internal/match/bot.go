package match

import (
	"math/rand/v2"
	"time"
)

// A bot clicks at its difficulty's pace, about once each interval. On its turn its mind picks one move: a click, a
// click that spends a spread or an enclosure, a virus, a bomb or a shield.
type bot struct {
	interval time.Duration
	next     time.Time
	mind     mind
	// It spends a stock it saved: its plan's thrift.
	pushing bool
}

// A bot that found no move worth its clicks looks again after this many turns.
const rest = 4

// A mind picks a bot's move on its turn: none when the bot has nothing to do.
type mind interface {
	move(m *Match, seat int, random *rand.Rand) (move, bool)
}

// A bot's wait is its interval, give or take this share of it.
const jitter = 0.4

func (b *bot) wait(random *rand.Rand) time.Duration {
	return time.Duration(float64(b.interval) * (1 - jitter + 2*jitter*random.Float64()))
}

func (m *Match) playBots(now time.Time, random *rand.Rand) []Change {
	var changes []Change
	for i := range m.seats {
		b := m.seats[i].bot
		if m.phase != Playing {
			break
		}
		if b == nil || now.Before(b.next) || m.out[m.seats[i].Nation] {
			continue
		}
		b.next = now.Add(b.wait(random))
		held := m.seats[i].charges
		if m.stock(i).Tokens < 1 && held.Viruses+held.Bombs+held.Shields+held.Refills == 0 {
			continue
		}
		mv, ok := b.mind.move(m, i, random)
		if !ok {
			b.next = now.Add(rest * b.wait(random))
			continue
		}
		changes = append(changes, m.play(i, mv, now, random)...)
	}
	return changes
}

// play makes the bot's move, as a guest's call would.
func (m *Match) play(seat int, mv move, now time.Time, random *rand.Rand) []Change {
	switch mv.kind {
	case bombMove:
		blast := m.blast(seat, mv.tile)
		return []Change{{Blast: &blast}}
	case virusMove:
		claim := m.infect(seat, mv.tile, now)
		return append([]Change{{Claim: claim}}, m.looted(seat, claim.Takes, random)...)
	case shieldMove:
		if m.shieldable(seat, mv.tile) != nil {
			return nil
		}
		placement := m.shield(seat, mv.tile)
		return []Change{{Placement: &placement}}
	case refillMove:
		if m.refillable(seat) != nil {
			return nil
		}
		refilling := m.refill(seat)
		return []Change{{Refill: &refilling}}
	case clickMove, spreadMove, encloseMove:
	}
	changes, err := m.click(seat, mv.tile, Use{Spread: mv.kind == spreadMove, Enclose: mv.kind == encloseMove}, random)
	if err != nil {
		return nil
	}
	return changes
}
