package match

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// A bot clicks at a human's pace, about once each interval, and grows its nation's land: a neutral tile next to it at
// its difficulty's share, an enemy's otherwise, a box in reach at its loot share. It uses every charge it loots: a bomb
// or a virus on its turn when it finds a target, an enclosure on a click that closes a pocket, spread on every click.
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
		changes = append(changes, m.botTurn(i, now, random)...)
	}
	return changes
}

func (m *Match) botTurn(seat int, now time.Time, random *rand.Rand) []Change {
	nation, held := m.seats[seat].Nation, m.seats[seat].charges
	if held.Bombs > 0 {
		if tile, ok := m.botBomb(nation, random); ok {
			blast := m.blast(seat, tile)
			return []Change{{Blast: &blast}}
		}
	}
	neutral, enemy := m.frontier(m.nations[nation].Owner())
	if held.Viruses > 0 {
		if tile, ok := m.botVirus(nation, append(slices.Clone(neutral), enemy...), random); ok {
			claim := m.infect(seat, tile, now)
			return append([]Change{{Claim: claim}}, m.looted(seat, claim.Takes, random)...)
		}
	}
	tile, ok := m.botLoot(neutral, enemy, random)
	if !ok {
		tile, ok = m.botTarget(neutral, enemy, random)
	}
	if !ok {
		return nil
	}
	use := Use{Spread: held.Spreads > 0}
	if held.Enclosures > 0 {
		if closing, closes := m.botEnclose(nation, append(slices.Clone(neutral), enemy...), random); closes {
			tile, use = closing, Use{Enclose: true}
		}
	}
	changes, err := m.click(seat, tile, use, random)
	if err != nil {
		return nil
	}
	return changes
}

// botLoot is a box in the bot's reach, at its loot share.
func (m *Match) botLoot(neutral, enemy []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	if random.Float64() >= m.botPlay.LootShare {
		return 0, false
	}
	var boxed []ground.Tile
	for _, tile := range append(slices.Clone(neutral), enemy...) {
		if m.boxes[tile-1] {
			boxed = append(boxed, tile)
		}
	}
	if len(boxed) == 0 {
		return 0, false
	}
	return boxed[random.IntN(len(boxed))], true
}

// botVirus is where a bot holding a virus uses it: of Aim tiles in reach with no shield, the one with the most ground
// around it that is not its nation's.
func (m *Match) botVirus(nation int, reach []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	own := m.nations[nation].Owner()
	best, bestScore := ground.Tile(0), 0
	for range m.botPlay.Aim {
		if len(reach) == 0 {
			break
		}
		candidate := reach[random.IntN(len(reach))]
		if m.shields[candidate-1] > 0 {
			continue
		}
		score := 0
		for _, neighbour := range m.ground.Neighbours(candidate) {
			if m.owners[neighbour-1] != own {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = candidate, score
		}
	}
	return best, bestScore > 0
}

// botEnclose is a tile in reach whose take would close a pocket: the bot weighs Aim of them.
func (m *Match) botEnclose(nation int, reach []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	own := m.nations[nation].Owner()
	for range m.botPlay.Aim {
		if len(reach) == 0 {
			break
		}
		candidate := reach[random.IntN(len(reach))]
		if m.shields[candidate-1] > 0 {
			continue
		}
		before := m.owners[candidate-1]
		m.owners[candidate-1] = own
		closes := len(m.pocketsClosedBy(candidate, own, m.rules.Loot.EncloseMaxTiles)) > 0
		m.owners[candidate-1] = before
		if closes {
			return candidate, true
		}
	}
	return 0, false
}

func (m *Match) botTarget(neutral, enemy []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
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
