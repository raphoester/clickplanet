package clicks

import (
	"errors"
	"sync/atomic"
)

var ErrNoGround = errors.New("no board plays yet")

// Grounds are the boards this process carries, by planet's row of each, each loaded when first needed.
type Grounds interface {
	GroundOf(board BoardID) (*Ground, error)
}

// Played is the ground of the board the map in play plays. The tile map swaps it with its stage, under the lock a write
// and its record hold, so every rule reads the board its map plays: the world's, or an arena's of its own (arena.board).
type Played struct {
	ground   atomic.Pointer[Ground]
	capitals atomic.Pointer[Capitals]
}

func NewPlayed() *Played {
	return &Played{}
}

// Play makes ground the one in play.
func (p *Played) Play(ground *Ground) {
	p.ground.Store(ground)
	if ground == nil {
		p.capitals.Store(nil)
		return
	}
	p.capitals.Store(ground.Capitals())
}

// Seat plays the seats the map in play gave its flags with no ground as capitals, beside the board's.
func (p *Played) Seat(seats []Capital) {
	p.capitals.Store(p.in().Capitals().With(seats))
}

// Ground is the ground in play: nil before the tile map loads.
func (p *Played) Ground() *Ground {
	return p.ground.Load()
}

func (p *Played) in() *Ground {
	ground := p.ground.Load()
	if ground == nil {
		panic(ErrNoGround)
	}
	return ground
}

func (p *Played) Name() BoardName { return p.in().Name() }

// Tiles is the board's tile count: its last tile id.
func (p *Played) Tiles() uint32 { return p.in().Tiles() }

func (p *Played) Spacing() float64 { return p.in().Spacing() }

func (p *Played) Neighbours(id uint32) []uint32 { return p.in().Geography().Neighbours(id) }

func (p *Played) Position(id uint32) (Vec3, bool) { return p.in().Geography().Position(id) }

func (p *Played) Within(centre Vec3, radius float64) []uint32 {
	return p.in().Geography().Within(centre, radius)
}

func (p *Played) Nearest(point Vec3) (uint32, float64) { return p.in().Geography().Nearest(point) }

// Coast is every tile next to the sea joined to the point within reach of it, with its arc from the point.
func (p *Played) Sea(point Vec3, near uint32, reach float64) Sea {
	return p.in().Shore().Sea(point, near, reach)
}

// CountryOf is the country whose ground the tile is.
func (p *Played) CountryOf(tile uint32) string { return p.in().Borders().CountryOf(tile) }

func (p *Played) CountryOfLandmass(landmass LandmassID) string {
	return p.in().Borders().CountryOfLandmass(landmass)
}

func (p *Played) LandmassOf(tile uint32) LandmassID { return p.in().Borders().LandmassOf(tile) }

func (p *Played) TilesOf(landmass LandmassID) []uint32 { return p.in().Borders().TilesOf(landmass) }

func (p *Played) CountrySizes() []CountrySize { return p.in().Borders().CountrySizes() }

func (p *Played) Landmasses() int { return p.in().Borders().Landmasses() }

func (p *Played) Across(tile uint32) []uint32 { return p.in().Bridges().Across(tile) }

func (p *Played) Capitals() *Capitals {
	capitals := p.capitals.Load()
	if capitals == nil {
		panic(ErrNoGround)
	}
	return capitals
}

func (p *Played) Provinces() *Provinces { return p.in().Provinces() }

// CheckTile is true for a tile of the board in play.
func (p *Played) CheckTile(tile uint32) bool {
	return tile > 0 && tile <= p.Tiles()
}

// MaxIndex is the last tile of the board in play.
func (p *Played) MaxIndex() uint32 {
	return p.Tiles()
}

// OffMap is true for a page load that does not read from tile 1, or clamps its last batch past the board.
func (p *Played) OffMap(start, end uint32) bool {
	return start == 0 || end > p.Tiles()
}
