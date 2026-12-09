package match

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// botPlay is how the match's bots play: the pace the rules give their difficulty, and the plan they follow.
type botPlay struct {
	interval time.Duration
	plan     *plan
}

func botPlayOf(d rules.Difficulty) (botPlay, error) {
	pace, err := d.Play()
	if err != nil {
		return botPlay{}, err //nolint:wrapcheck // the rules name the difficulty.
	}
	plan, err := planOf(d)
	if err != nil {
		return botPlay{}, err
	}
	return botPlay{interval: pace.Interval, plan: plan}, nil
}

func (p botPlay) bot(now time.Time, random *rand.Rand) *bot {
	b := &bot{interval: p.interval, mind: p.plan}
	b.next = now.Add(b.wait(random))
	return b
}

// plan is a difficulty's way to play: it scores every move a bot may make by its rules and makes the best, a tie
// drawn at random.
type plan struct {
	aim   aim
	rules []rule
}

// rule is one reason a move is worth making, in points: ten for a tile of no flag taken.
type rule interface {
	worth(s *sight, mv *move) int
}

func planOf(d rules.Difficulty) (*plan, error) {
	switch d {
	case rules.Easy:
		return &plan{rules: []rule{
			gain{}, spend{}, defence{radius: 1, weight: 10}, ward{capital: 100}, compact{weight: 2}, loot{box: 40},
		}}, nil
	case rules.Normal:
		return &plan{rules: []rule{
			gain{},
			spend{spread: 15, enclose: 10, bomb: 30},
			defence{radius: 3, weight: 5},
			siege{weight: 3},
			capture{value: 200},
			ward{capital: 300, joint: 5},
			compact{weight: 4},
			loot{box: 40, reach: 3},
		}}, nil
	case rules.Hard:
		return &plan{aim: aim{pressure: 2, stick: 5}, rules: []rule{
			gain{},
			spend{spread: 20, enclose: 10, bomb: 50},
			defence{radius: 1, weight: 5, lift: 40},
			siege{weight: 8},
			capture{value: 500},
			sever{weight: 20},
			ward{capital: 500, joint: 5, front: 40},
			compact{weight: 1},
			loot{box: 40, reach: 4},
		}}, nil
	}
	return nil, fmt.Errorf("no plan for bot difficulty %q", d)
}

// move is the best move's kind and tile, a tie drawn so that each of the moves tied is as likely.
func (p *plan) move(m *Match, seat int, random *rand.Rand) (move, bool) {
	s := m.sightOf(m.seats[seat].Nation, p.aim)
	var best move
	bestWorth, ties := 0, 0
	s.moves(m.seats[seat].charges, func(mv *move) {
		worth := 0
		for _, r := range p.rules {
			worth += r.worth(s, mv)
		}
		switch {
		case ties == 0 || worth > bestWorth:
			bestWorth, ties = worth, 1
		case worth == bestWorth:
			ties++
			if random.IntN(ties) != 0 {
				return
			}
		default:
			return
		}
		best = move{kind: mv.kind, tile: mv.tile}
	})
	return best, ties > 0
}

// gain is what a move takes: a tile of no flag, an enemy's a little more, a shield struck its share of the take; what
// a blast leaves blank, its own land counted twice against it; and the ground a virus finds.
type gain struct{}

func (gain) worth(s *sight, mv *move) int {
	worth := 4 * mv.infects
	for _, tile := range mv.takes {
		worth += 10
		if s.enemy(tile) {
			worth += 2
		}
	}
	for _, tile := range mv.strikes {
		if s.enemy(tile) {
			worth += 12 / s.clicksFor(tile)
		}
	}
	for _, tile := range mv.cleared {
		if s.m.owners[tile-1] == s.own {
			worth -= 20
		} else {
			worth += 10
		}
	}
	return worth
}

// spend is what each charge costs to use: a move that spends one must gain more than its price.
type spend struct {
	spread, enclose, virus, bomb, shield int
}

func (c spend) worth(_ *sight, mv *move) int {
	switch mv.kind {
	case clickMove:
		return 0
	case spreadMove:
		return -c.spread
	case encloseMove:
		return -c.enclose
	case virusMove:
		return -c.virus
	case bombMove:
		return -c.bomb
	case shieldMove:
		return -c.shield
	}
	return 0
}

// defence holds the ground around the capital: an enemy tile within radius steps of it, taken back or blasted, worth
// twice as much a step nearer, and more the fewer shields the capital has left, a shield struck on it its share; a tile
// of no flag there that an enemy touches, half, taken before the enemy does.
type defence struct {
	radius, weight int
	// What a move that takes back every enemy tile touching the capital is worth more: no enemy can strike it then.
	lift int
}

func (d defence) worth(s *sight, mv *move) int {
	urgency := (s.m.rules.CapitalShields + 1) / (int(s.m.shields[s.nation.Capital-1]) + 1)
	near := func(tile ground.Tile) int {
		steps := int(s.home[tile-1])
		if steps > d.radius {
			return 0
		}
		return d.weight * urgency << (d.radius - steps)
	}
	worth, lifted := 0, 0
	for _, tile := range mv.takes {
		switch {
		case s.enemy(tile):
			worth += near(tile)
			if s.home[tile-1] == 1 {
				lifted++
			}
		case s.around(tile, s.enemy) > 0:
			worth += near(tile) / 2
		}
	}
	for _, tile := range mv.cleared {
		if s.enemy(tile) {
			worth += near(tile)
		}
	}
	for _, tile := range mv.strikes {
		if s.enemy(tile) {
			worth += near(tile) / s.clicksFor(tile)
		}
	}
	if d.lift > 0 && lifted > 0 && lifted == s.threats {
		worth += d.lift * urgency
	}
	return worth
}

// siege pushes a path of takes to the target's capital: a tile in reach on the fewest steps to it, and less a step
// or two off.
type siege struct {
	weight int
}

func (g siege) worth(s *sight, mv *move) int {
	if s.target < 0 || !mv.clicked() {
		return 0
	}
	off := int(s.rivals[s.target].walk[mv.tile-1]) - int(s.front)
	return g.weight * max(0, 3-off)
}

// capture goes for the rivals' capitals: a capital taken knocks its nation out, worth value and its land, each tile as
// a blast on it when the knock-out blanks the land and as a take of it when the taker gets it; a capital a blast
// leaves blank wipes its nation out, its land blanked by the cut; a strike on a shield is worth its share of the
// knock-out, more the fewer are left.
type capture struct {
	value int
}

func (c capture) worth(s *sight, mv *move) int {
	worth := 0
	for _, tile := range mv.strikes {
		if r, ok := s.rivalAt(tile); ok {
			worth += c.knockOut(s, r, s.m.rules.KnockOut) / (r.shields + 1)
		}
	}
	for _, tile := range mv.takes {
		if r, ok := s.rivalAt(tile); ok {
			worth += c.knockOut(s, r, s.m.rules.KnockOut)
		}
	}
	for _, tile := range mv.cleared {
		if r, ok := s.rivalAt(tile); ok {
			worth += c.knockOut(s, r, rules.Blank)
		}
	}
	return worth
}

func (c capture) knockOut(_ *sight, r rival, land rules.KnockOut) int {
	switch land {
	case rules.Blank:
		return c.value + 10*r.land
	case rules.ToTaker:
		return c.value + 12*r.land
	}
	return c.value
}

// sever cuts enemy land off its capital: the most a tile the move takes or blasts would cut, each tile weight, a
// shield struck on it its share. A rival's capital is capture's.
type sever struct {
	weight int
}

func (c sever) worth(s *sight, mv *move) int {
	most := 0
	for _, tiles := range [][]ground.Tile{mv.takes, mv.cleared, mv.strikes} {
		for _, tile := range tiles {
			if _, capital := s.rivalAt(tile); s.enemy(tile) && !capital {
				most = max(most, c.weight*s.cut(tile)/s.clicksFor(tile))
			}
		}
	}
	return most
}

// compact grows the land in one piece: a tile touching more of it.
type compact struct {
	weight int
}

func (c compact) worth(s *sight, mv *move) int {
	if !mv.clicked() {
		return 0
	}
	return c.weight * s.around(mv.tile, func(tile ground.Tile) bool { return s.m.owners[tile-1] == s.own })
}

// loot goes for the boxes: a box its move takes, and a tile in reach within reach steps of one, the nearer the more.
type loot struct {
	box, reach int
}

func (l loot) worth(s *sight, mv *move) int {
	worth := 0
	for _, tile := range mv.takes {
		if s.m.boxes[tile-1] {
			worth += l.box
		}
	}
	if steps, ok := s.boxSteps(mv.tile); ok && mv.clicked() && steps > 0 && steps <= l.reach {
		worth += l.box * (l.reach + 1 - steps) / (l.reach + 2)
	}
	return worth
}

// ward puts the shields where a loss hurts most: the capital first, once enemies brought it under ShieldPerTile and
// while one touches it; then a joint of the land an enemy touches, each tile it would cut joint; then a tile facing
// the target's land, front. A tile is worth less the more shields it has.
type ward struct {
	capital, joint, front int
}

func (w ward) worth(s *sight, mv *move) int {
	if mv.kind != shieldMove {
		return 0
	}
	if mv.tile == s.nation.Capital {
		if s.threats == 0 {
			return 0
		}
		return w.capital / s.clicksFor(mv.tile)
	}
	worth := w.joint * s.cut(mv.tile)
	if s.target >= 0 && s.around(mv.tile, s.of(s.rivals[s.target])) > 0 {
		worth += w.front
	}
	return worth / s.clicksFor(mv.tile)
}
