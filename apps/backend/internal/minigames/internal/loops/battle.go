package loops

import (
	"math"
	"math/rand/v2"
	"slices"
)

type Pilot struct {
	ID        int
	Team      int
	X         float64
	Y         float64
	Heading   float64
	Want      float64
	Alive     bool
	RespawnAt float64
	Tile      int
	Trail     []int
	Kills     int
	Deaths    int
	Cmd       uint32
	laid      int
	Side      float64
}

type Home struct {
	X, Y   float64
	Radius float64
	Tile   int
}

type Command struct {
	Seq  uint32
	Want float64
}

type Battle struct {
	field   *Field
	rules   Rules
	pilots  []*Pilot
	homes   []Home
	owner   []uint8
	takenBy []uint8
	trailOf []uint8
	held    []int
	time    float64
	events  []Event
	seen    []bool
	queue   []int
	frozen  []bool
	cx, cy  float64
}

func NewBattle(field *Field, teams []int, rules Rules, seed uint64) *Battle {
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) //nolint:gosec // a game's dice, not a secret.
	count := field.Count()
	sizes := make([]int, 0)
	for _, team := range teams {
		for len(sizes) <= team {
			sizes = append(sizes, 0)
		}
		sizes[team]++
	}
	b := &Battle{
		field: field, rules: rules, owner: make([]uint8, count), takenBy: make([]uint8, count),
		trailOf: make([]uint8, count), held: make([]int, len(sizes)+1), seen: make([]bool, count),
		queue: make([]int, count),
	}
	b.cx, b.cy = field.Centroid()
	b.homes = homesOf(field, sizes, rules.HomeRadius, random)
	for team := range sizes {
		b.claimDisk(team, 0)
	}
	for k, team := range teams {
		home := b.homes[team]
		heading := math.Atan2(b.cy-home.Y, b.cx-home.X) + spread(k, teams)
		b.pilots = append(b.pilots, &Pilot{
			ID: k, Team: team, X: field.Xs[home.Tile], Y: field.Ys[home.Tile], Heading: wrap(heading), Want: wrap(heading),
			Alive: true, Tile: home.Tile,
		})
	}
	b.frozen = make([]bool, len(b.pilots))
	return b
}

func spread(pilot int, teams []int) float64 {
	place, size := 0, 0
	for k, team := range teams {
		if team != teams[pilot] {
			continue
		}
		if k < pilot {
			place++
		}
		size++
	}
	return (float64(place) - float64(size-1)/2) * 0.6
}

func (b *Battle) Time() float64 { return b.time }

func (b *Battle) Rules() Rules { return b.rules }

func (b *Battle) Homes() []Home { return slices.Clone(b.homes) }

func (b *Battle) Owners() []uint8 { return slices.Clone(b.owner) }

func (b *Battle) Held(team int) int { return b.held[team+1] }

func (b *Battle) Pilots() []Pilot {
	out := make([]Pilot, len(b.pilots))
	for k, p := range b.pilots {
		out[k] = *p
		out[k].Trail = slices.Clone(p.Trail)
	}
	return out
}

func (b *Battle) Laid() [][]int {
	out := make([][]int, len(b.pilots))
	for k, p := range b.pilots {
		out[k] = slices.Clone(p.Trail[p.laid:])
		p.laid = len(p.Trail)
	}
	return out
}

func (b *Battle) Events() []Event {
	out := b.events
	b.events = nil
	return out
}

func (b *Battle) Command(pilot int, c Command) {
	p := b.pilots[pilot]
	p.Want = wrap(c.Want)
	p.Cmd = c.Seq
}

func (b *Battle) Step(dt float64) {
	b.time += dt
	for _, p := range b.pilots {
		if !p.Alive {
			if b.time >= p.RespawnAt {
				b.respawn(p)
			}
			continue
		}
		if !b.frozen[p.ID] {
			b.fly(p, dt)
		}
	}
}

func (b *Battle) Alive(pilot int) bool { return b.pilots[pilot].Alive }

func (b *Battle) Freeze(pilot int) { b.frozen[pilot] = true }

func (b *Battle) Thaw() { clear(b.frozen) }

func (b *Battle) Advance(pilot int, dt float64) {
	if p := b.pilots[pilot]; p.Alive {
		b.fly(p, dt)
	}
}

func (b *Battle) fly(p *Pilot, dt float64) {
	turn := b.rules.TurnPerSpeed * b.rules.Speed * dt
	pull := wrap(p.Want - p.Heading)
	if math.Abs(pull) <= turn || pull*p.Side > 0 {
		p.Side = 0
	}
	p.Heading = wrap(p.Heading + clamp(pull, -turn, turn))
	b.move(p, b.rules.Speed*dt)
}

func (b *Battle) move(p *Pilot, distance float64) {
	steps := max(1, int(math.Ceil(distance/substep)))
	step := distance / float64(steps)
	for s := 0; s < steps && p.Alive; s++ {
		nx := p.X + math.Cos(p.Heading)*step
		ny := p.Y + math.Sin(p.Heading)*step
		tile := b.field.TileAt(nx, ny)
		if tile < 0 {
			p.Heading = b.slide(p, step)
			nx = p.X + math.Cos(p.Heading)*step
			ny = p.Y + math.Sin(p.Heading)*step
			tile = b.field.TileAt(nx, ny)
			if tile < 0 {
				continue
			}
		}
		p.X, p.Y = nx, ny
		if tile != p.Tile {
			b.visit(p, tile)
		}
	}
}

func (b *Battle) slide(p *Pilot, step float64) float64 {
	best, bestCost, bestSign := math.NaN(), math.Inf(1), 0.0
	signs := []float64{1, -1}
	if p.Side != 0 {
		signs = []float64{p.Side}
	}
	for k := 1; k <= 24; k++ {
		for _, sign := range signs {
			heading := p.Heading + sign*float64(k)*0.13
			cos, sin := math.Cos(heading), math.Sin(heading)
			if b.field.TileAt(p.X+cos*step, p.Y+sin*step) < 0 {
				continue
			}
			if p.Side != 0 {
				p.Side = sign
				return heading
			}
			cost := math.Abs(wrap(heading - p.Want))
			if b.field.TileAt(p.X+cos*1.2, p.Y+sin*1.2) < 0 {
				cost += 2
			}
			if cost < bestCost {
				best, bestCost, bestSign = heading, cost, sign
			}
		}
	}
	if math.IsNaN(best) {
		p.Side = 0
		p.X, p.Y = b.field.Xs[p.Tile], b.field.Ys[p.Tile]
		return p.Heading + math.Pi
	}
	p.Side = bestSign
	return best
}

func (b *Battle) visit(p *Pilot, tile int) {
	if trail := int(b.trailOf[tile]); trail != 0 {
		holder := b.pilots[trail-1]
		switch {
		case holder == p:
			if lastIndex(p.Trail, tile) < len(p.Trail)-b.rules.SelfGrace {
				b.cut(p, p)
				return
			}
		case holder.Team != p.Team:
			b.cut(holder, p)
		}
	}
	p.Tile = tile
	if int(b.owner[tile]) == p.Team+1 {
		if len(p.Trail) > 0 {
			b.capture(p)
		}
		return
	}
	if b.trailOf[tile] != 0 {
		return
	}
	b.trailOf[tile] = uint8(p.ID + 1) //nolint:gosec // a match seats a few pilots.
	p.Trail = append(p.Trail, tile)
}

func lastIndex(tiles []int, tile int) int {
	for k := len(tiles) - 1; k >= 0; k-- {
		if tiles[k] == tile {
			return k
		}
	}
	return -1
}

func (b *Battle) setOwner(tile, team, pilot int) {
	old := int(b.owner[tile])
	b.takenBy[tile] = uint8(pilot) //nolint:gosec // a match seats a few pilots.
	if old == team {
		return
	}
	b.owner[tile] = uint8(team) //nolint:gosec // a match plays a few teams.
	b.held[old]--
	b.held[team]++
}

func (b *Battle) claimDisk(team, pilot int) []int {
	home := b.homes[team]
	var tiles []int
	for c := range b.owner {
		if b.trailOf[c] != 0 || int(b.owner[c]) == team+1 || b.field.Distance(c, home.X, home.Y) > home.Radius {
			continue
		}
		b.setOwner(c, team+1, pilot)
		tiles = append(tiles, c)
	}
	return tiles
}

func (b *Battle) respawn(p *Pilot) {
	tiles := b.claimDisk(p.Team, 0)
	home := b.homes[p.Team]
	p.X, p.Y, p.Tile = b.field.Xs[home.Tile], b.field.Ys[home.Tile], home.Tile
	p.Heading = math.Atan2(b.cy-p.Y, b.cx-p.X)
	p.Want = p.Heading
	p.Alive = true
	b.events = append(b.events, Respawn{Pilot: p.ID, X: p.X, Y: p.Y, Heading: p.Heading, At: b.time, Tiles: tiles})
}

func wrap(angle float64) float64 { return math.Atan2(math.Sin(angle), math.Cos(angle)) }

func clamp(value, low, high float64) float64 { return math.Min(high, math.Max(low, value)) }
