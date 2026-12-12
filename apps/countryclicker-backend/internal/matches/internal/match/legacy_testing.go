//go:build testing

package match

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// legacy is the bots' mind before their plans, kept for the arena to measure the plans against: a box in reach at a
// share, else a neutral tile at a share, an enemy's otherwise, all at random, and a few targets drawn for a charge.
type legacy struct {
	neutralShare, lootShare float64
	aim                     int
}

// Legacy is a normal bot's mind before the plans.
func Legacy() Mind {
	return legacy{neutralShare: 0.8, lootShare: 0.6, aim: 4}
}

func (l legacy) move(m *Match, seat int, random *rand.Rand) (move, bool) {
	nation, held := m.seats[seat].Nation, m.seats[seat].charges
	if held.Bombs > 0 {
		if tile, ok := l.bomb(m, nation, random); ok {
			return move{kind: bombMove, tile: tile}, true
		}
	}
	front := m.frontier(m.nations[nation].Owner())
	neutral, enemy := front.reach[:len(front.reach)-len(front.enemy)], front.enemy
	if held.Viruses > 0 {
		if tile, ok := l.virus(m, nation, append(slices.Clone(neutral), enemy...), random); ok {
			return move{kind: virusMove, tile: tile}, true
		}
	}
	tile, ok := l.loot(m, neutral, enemy, random)
	if !ok {
		tile, ok = l.target(neutral, enemy, random)
	}
	if !ok {
		return move{}, false
	}
	kind := clickMove
	if held.Spreads > 0 {
		kind = spreadMove
	}
	if held.Enclosures > 0 {
		if closing, closes := l.enclose(m, nation, append(slices.Clone(neutral), enemy...), random); closes {
			tile, kind = closing, encloseMove
		}
	}
	return move{kind: kind, tile: tile}, true
}

func (l legacy) loot(m *Match, neutral, enemy []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	if random.Float64() >= l.lootShare {
		return 0, false
	}
	var boxed []ground.Tile
	for _, tile := range append(slices.Clone(neutral), enemy...) {
		if m.boxes.at(tile) {
			boxed = append(boxed, tile)
		}
	}
	if len(boxed) == 0 {
		return 0, false
	}
	return boxed[random.IntN(len(boxed))], true
}

func (l legacy) virus(m *Match, nation int, reach []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	own := m.nations[nation].Owner()
	best, bestScore := ground.Tile(0), 0
	for range l.aim {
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

func (l legacy) enclose(m *Match, nation int, reach []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	own := m.nations[nation].Owner()
	for range l.aim {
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

func (l legacy) target(neutral, enemy []ground.Tile, random *rand.Rand) (ground.Tile, bool) {
	if len(neutral) > 0 && (len(enemy) == 0 || random.Float64() < l.neutralShare) {
		return neutral[random.IntN(len(neutral))], true
	}
	if len(enemy) > 0 {
		return enemy[random.IntN(len(enemy))], true
	}
	return 0, false
}

func (l legacy) bomb(m *Match, nation int, random *rand.Rand) (ground.Tile, bool) {
	own := m.nations[nation].Owner()
	var land []ground.Tile
	for i, held := range m.owners {
		if held == own {
			land = append(land, ground.Tile(i+1))
		}
	}
	away := m.ground.Spread(land, m.rules.Loot.BombRange)
	var enemy []ground.Tile
	for i, owner := range m.owners {
		if owner != 0 && owner != own && away[i] >= 0 {
			enemy = append(enemy, ground.Tile(i+1))
		}
	}
	if len(enemy) == 0 {
		return 0, false
	}
	best, bestScore := ground.Tile(0), 0
	for range l.aim {
		candidate := enemy[random.IntN(len(enemy))]
		score := 0
		for _, hit := range m.blastOf(candidate) {
			switch m.owners[hit-1] {
			case 0:
			case own:
				score -= 2
			default:
				score++
			}
		}
		if score > bestScore {
			best, bestScore = candidate, score
		}
	}
	return best, bestScore > 0
}

// Coach gives every bot of the nation the mind, at the pace: the arena pits minds at one pace.
func (m *Match) Coach(nation int, coached mind, pace time.Duration) {
	for i := range m.seats {
		if b := m.seats[i].bot; b != nil && m.seats[i].Nation == nation {
			b.mind, b.interval = coached, pace
		}
	}
}

// Mind is a bot's, for the arena to coach.
type Mind = mind

// PlanOf is the mind of the difficulty's bots.
func PlanOf(d rules.Difficulty) (Mind, error) {
	play, err := botPlayOf(d)
	return play.plan, err
}
