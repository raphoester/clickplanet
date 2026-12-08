package missions

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
)

type Holding struct {
	Country string
	Tiles   uint32
}

type Territory struct {
	Flag    string
	Tiles   uint32
	Grounds []Holding
	Shields uint32
}

// World is the map the day is drawn on, and its board's scale: a floor of tiles is as much ground on any board.
type World struct {
	Territories  []Territory
	CountrySizes []Holding
	Scale        cpboards.Scale
}

// atLeast is a floor of earth-1's tiles, on the world's board.
func (w World) atLeast(tiles uint32) uint32 {
	return uint32(w.Scale.Tiles(int(tiles))) //nolint:gosec // a floor of a few thousand tiles.
}

// A span is what a goal may be, drawn in its steps.
type span struct {
	least, most, step uint32
}

var (
	bankGoal    = span{least: 120, most: 240, step: 10}
	rivalGoal   = span{least: 80, most: 160, step: 10}
	groundGoal  = span{least: 300, most: 600, step: 10}
	raidGoal    = span{least: 40, most: 80, step: 10}
	boxGoal     = span{least: 3, most: 6, step: 1}
	answerGoal  = span{least: 2, most: 4, step: 1}
	bombGoal    = span{least: 1, most: 2, step: 1}
	wallGoal    = span{least: 1, most: 3, step: 1}
	fortifyGoal = span{least: 20, most: 60, step: 10}
)

// The floors, in earth-1's tiles: each is as much ground on the world's board (World.atLeast).
const (
	rivalAtLeast  = 1_000
	groundAtLeast = 3_000
	openAtLeast   = 1_000
	raidAtLeast   = 300

	// planet's charges.shield.perTile: a full tile.
	wallShields = 10

	// Of three missions drawn, two take tiles, as a day of four or five had three that did.
	takesOutOf  = 3
	takesWeight = 2
)

// Draw is the account's mission of this number, for the flag it plays: a mission of a kind none open is, its goal
// drawn from its span, seeded by the account and the number, so the same draw names it the same.
func Draw(account AccountID, number int, flag string, world World, open []Kind) Mission {
	seed := fnv.New64a()
	_, _ = seed.Write(fmt.Appendf(nil, "%s/%d", account, number))
	d := draw{flag: flag, random: rand.New(rand.NewPCG(seed.Sum64(), 0))} //nolint:gosec // a draw every player can see, not a secret.

	grounds := world.GroundsOf(flag)
	takes := d.takes(d.ranked(world.RivalsOf(flag)), grounds)
	feats := d.feats(grounds, raidsOf(flag, world))
	return Mission{id: drawnID(account, number), order: d.pick(apart(takes, open), apart(feats, open), takes)}
}

var drawnSpace = uuid.MustParse("4d697373-696f-4e73-8000-6d697373696f")

func drawnID(account AccountID, number int) MissionID {
	return MissionID(uuid.NewSHA1(drawnSpace, fmt.Appendf(nil, "%s/%d", account, number)))
}

// The orders of a kind none open is.
func apart(orders []Order, open []Kind) []Order {
	var kept []Order
	for _, order := range orders {
		if !slices.Contains(open, order.kind()) {
			kept = append(kept, order)
		}
	}
	return kept
}

// A take two times in three, a feat the third, each drawn evenly; with every kind open already, any take.
func (d draw) pick(takes, feats, anyTake []Order) Order {
	switch {
	case len(takes) > 0 && (len(feats) == 0 || d.random.IntN(takesOutOf) < takesWeight):
		return takes[d.random.IntN(len(takes))]
	case len(feats) > 0:
		return feats[d.random.IntN(len(feats))]
	}
	return anyTake[d.random.IntN(len(anyTake))]
}

// The flags holding rivalAtLeast tiles but the flag, the biggest first.
func (w World) RivalsOf(flag string) []Holding {
	var rivals []Holding
	for _, held := range w.Territories {
		if held.Flag != flag && held.Tiles >= w.atLeast(rivalAtLeast) {
			rivals = append(rivals, Holding{Country: held.Flag, Tiles: held.Tiles})
		}
	}
	slices.SortFunc(rivals, func(a, b Holding) int {
		return cmp.Or(cmp.Compare(b.Tiles, a.Tiles), cmp.Compare(a.Country, b.Country))
	})
	return rivals
}

// The shields standing on the flag's tiles.
func (w World) ShieldsOf(flag string) uint32 {
	for _, held := range w.Territories {
		if held.Flag == flag {
			return held.Shields
		}
	}
	return 0
}

// A country's land, and how many of its tiles a flag does not hold.
type Ground struct {
	Country string
	Open    uint32
}

// The countries of groundAtLeast tiles or more but the flag, with openAtLeast tiles the flag does not hold, by code.
func (w World) GroundsOf(flag string) []Ground {
	held := make(map[string]uint32)
	for _, territory := range w.Territories {
		if territory.Flag != flag {
			continue
		}
		for _, ground := range territory.Grounds {
			held[ground.Country] = ground.Tiles
		}
	}

	var grounds []Ground
	for _, size := range w.CountrySizes {
		if size.Country != flag && size.Tiles >= w.atLeast(groundAtLeast) && size.Tiles >= held[size.Country]+w.atLeast(openAtLeast) {
			grounds = append(grounds, Ground{Country: size.Country, Open: size.Tiles - held[size.Country]})
		}
	}
	slices.SortFunc(grounds, func(a, b Ground) int { return cmp.Compare(a.Country, b.Country) })
	return grounds
}

type raid struct {
	flag, ground string
}

// Every ground on which a rival holds raidAtLeast tiles, by rival and ground.
func raidsOf(flag string, world World) []raid {
	var raids []raid
	for _, held := range world.Territories {
		if held.Flag == flag || held.Tiles < world.atLeast(rivalAtLeast) {
			continue
		}
		for _, ground := range held.Grounds {
			if ground.Tiles >= world.atLeast(raidAtLeast) {
				raids = append(raids, raid{flag: held.Flag, ground: ground.Country})
			}
		}
	}
	slices.SortFunc(raids, func(a, b raid) int {
		return cmp.Or(cmp.Compare(a.flag, b.flag), cmp.Compare(a.ground, b.ground))
	})
	return raids
}

type draw struct {
	flag   string
	random *rand.Rand
}

func (d draw) goal(of span) uint32 {
	return of.least + of.step*d.random.Uint32N((of.most-of.least)/of.step+1)
}

// Every rival once, each drawn by the ground it holds, so the leader is the likeliest first and never the only one.
func (d draw) ranked(rivals []Holding) []string {
	left := slices.Clone(rivals)
	ranked := make([]string, 0, len(left))
	for len(left) > 0 {
		var total uint64
		for _, rival := range left {
			total += uint64(rival.Tiles)
		}
		drawn := d.random.Uint64N(total)
		n := 0
		for drawn >= uint64(left[n].Tiles) {
			drawn -= uint64(left[n].Tiles)
			n++
		}
		ranked = append(ranked, left[n].Country)
		left = slices.Delete(left, n, n+1)
	}
	return ranked
}

// The bank, a rival and a ground: each with no rival or no ground is more tiles for the flag.
func (d draw) takes(rivals []string, grounds []Ground) []Order {
	orders := []Order{TakeFor{Flag: d.flag, Goal: d.goal(bankGoal)}}
	if len(rivals) == 0 {
		orders = append(orders, TakeFor{Flag: d.flag, Goal: 2 * d.goal(rivalGoal)})
	} else {
		orders = append(orders, TakeFrom{Flag: rivals[0], Goal: d.goal(rivalGoal)})
	}
	if len(grounds) == 0 {
		return append(orders, TakeFor{Flag: d.flag, Goal: d.goal(groundGoal)})
	}
	return append(orders, TakeIn{Ground: grounds[d.random.IntN(len(grounds))].Country, Goal: d.goal(groundGoal)})
}

// The other kinds the map allows, each once.
func (d draw) feats(grounds []Ground, raids []raid) []Order {
	feats := []Order{
		CatchBoxes{Goal: d.goal(boxGoal)},
		AnswerQuizzes{Goal: d.goal(answerGoal)},
		ShieldTiles{Shields: wallShields, Goal: d.goal(wallGoal)},
		FortifyTiles{Goal: d.goal(fortifyGoal)},
	}
	if len(grounds) > 0 {
		feats = append(feats, BombIn{Ground: grounds[d.random.IntN(len(grounds))].Country, Goal: d.goal(bombGoal)})
	}
	if len(raids) > 0 {
		drawn := raids[d.random.IntN(len(raids))]
		feats = append(feats, TakeFromIn{Flag: drawn.flag, Ground: drawn.ground, Goal: d.goal(raidGoal)})
	}
	return feats
}
