package match

import (
	"math/rand/v2"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

// A bot clicks at a human's pace, about once each interval, and grows its nation's land: a neutral tile next to it
// four times in five, an enemy's otherwise.
type bot struct {
	interval time.Duration
	next     time.Time
}

const (
	// A bot's wait is its interval, give or take this share of it.
	jitter = 0.4
	// The share of clicks that go to neutral ground while there is some in reach.
	neutralShare = 0.8
)

func newBot(interval time.Duration, now time.Time, random *rand.Rand) *bot {
	b := &bot{interval: interval}
	b.next = now.Add(b.wait(random))
	return b
}

func (b *bot) wait(random *rand.Rand) time.Duration {
	return time.Duration(float64(b.interval) * (1 - jitter + 2*jitter*random.Float64()))
}

func (m *Match) playBots(now time.Time, random *rand.Rand) []Take {
	var takes []Take
	for i := range m.seats {
		b := m.seats[i].bot
		if b == nil || now.Before(b.next) {
			continue
		}
		b.next = now.Add(b.wait(random))
		tile, ok := m.botTarget(m.seats[i].Nation, random)
		if !ok {
			continue
		}
		take, err := m.take(i, tile)
		if err != nil {
			continue
		}
		takes = append(takes, take)
	}
	return takes
}

func (m *Match) botTarget(nation int, random *rand.Rand) (ground.Tile, bool) {
	neutral, enemy := m.frontier(m.nations[nation].Owner())
	if len(neutral) > 0 && (len(enemy) == 0 || random.Float64() < neutralShare) {
		return neutral[random.IntN(len(neutral))], true
	}
	if len(enemy) > 0 {
		return enemy[random.IntN(len(enemy))], true
	}
	return 0, false
}

// frontier is every tile the nation's land reaches that is not its own: the neutral ones, and the enemies'.
func (m *Match) frontier(owner Owner) (neutral, enemy []ground.Tile) {
	seen := make([]bool, len(m.owners))
	for i, held := range m.owners {
		if held != owner {
			continue
		}
		for _, tile := range m.ground.Touching(ground.Tile(i + 1)) {
			at := tile - 1
			if seen[at] || m.owners[at] == owner {
				continue
			}
			seen[at] = true
			if m.owners[at] == 0 {
				neutral = append(neutral, tile)
			} else {
				enemy = append(enemy, tile)
			}
		}
	}
	return neutral, enemy
}
