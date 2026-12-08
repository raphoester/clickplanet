package match

import (
	"math/rand/v2"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// A bot clicks at a human's pace, about once each interval, and grows its nation's land: a neutral tile next to it at
// its difficulty's share, an enemy's otherwise. Holding a bomb, its turn drops it instead, on enemy land.
type bot struct {
	interval time.Duration
	next     time.Time
}

// A bot's wait is its interval, give or take this share of it.
const jitter = 0.4

func newBot(play rules.BotPlay, now time.Time, random *rand.Rand) *bot {
	b := &bot{interval: play.Interval}
	b.next = now.Add(b.wait(random))
	return b
}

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
		if m.seats[i].bombs > 0 {
			if tile, ok := m.botBomb(m.seats[i].Nation, random); ok {
				blast := m.drop(i, tile)
				changes = append(changes, Change{Blast: &blast})
				continue
			}
		}
		tile, ok := m.botTarget(m.seats[i].Nation, random)
		if !ok {
			continue
		}
		take, err := m.take(i, tile)
		if err != nil {
			continue
		}
		changes = append(changes, Change{Take: &take})
	}
	return changes
}

func (m *Match) botTarget(nation int, random *rand.Rand) (ground.Tile, bool) {
	neutral, enemy := m.frontier(m.nations[nation].Owner())
	if len(neutral) > 0 && (len(enemy) == 0 || random.Float64() < m.botPlay.NeutralShare) {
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
