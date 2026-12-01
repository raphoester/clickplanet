package charges

import (
	"errors"
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

// ErrBombsOff is a drop while the rules in force hold no bomb: the bomb stays held.
var ErrBombsOff = errors.New("bombs are off: the bomb stays held")

// Spaced is the board a bomb lands on: its tiles' spacing.
type Spaced interface {
	Spacing() float64
}

// NewBombing measures a blast in the spacings of the board in play.
func NewBombing(rules func() Rules, board Spaced, ocean Ocean) Bombing {
	return Bombing{rules: rules, board: board, ocean: ocean}
}

type Ocean interface {
	Fish(sea []clicks.Vec3, spacing float64) uint64
}

type Bombing struct {
	rules func() Rules
	board Spaced
	ocean Ocean
}

// Refuses is ErrBombsOff while the rules in force hold bombs off.
func (b Bombing) Refuses() error {
	if b.rules().Bomb.Off {
		return ErrBombsOff
	}
	return nil
}

func (b Bombing) Radius() float64 {
	return b.rules().Bomb.Rings * b.board.Spacing()
}

// Reach is how far a wave's water fills the sea from the point.
func (b Bombing) Reach() float64 {
	return b.rules().Bomb.Tsunami.Rings * b.board.Spacing()
}

type Ground interface {
	Position(id uint32) (clicks.Vec3, bool)
	Within(centre clicks.Vec3, radius float64) []uint32
	Sea(point clicks.Vec3, near uint32, reach float64) clicks.Sea
}

// Blast is at sea past one spacing from the nearest tile: a wave, or a splash with no wave or no coast in its reach.
func (b Bombing) Blast(country string, target clicks.Vec3, nearest uint32, arc float64, ground Ground) clicks.Blast {
	blast := clicks.Blast{CountryID: country, Radius: b.Radius(), Point: target.Unit()}
	if arc > b.board.Spacing() {
		wave, sea := b.wave(blast.Point, nearest, arc, ground)
		fish := b.ocean.Fish(sea.Within(blast.Point, blast.Radius).Points, b.board.Spacing())
		blast.Wave, blast.Fish = wave, &fish
		return blast
	}

	blast.Tile = nearest
	blast.Point, _ = ground.Position(nearest)
	blast.Cleared = ground.Within(blast.Point, blast.Radius)

	return blast
}

func (b Bombing) wave(point clicks.Vec3, nearest uint32, arc float64, ground Ground) (*clicks.Wave, clicks.Sea) {
	bomb := b.rules().Bomb
	tsunami := bomb.Tsunami
	reach := tsunami.Rings * b.board.Spacing()
	if tsunami.Off || arc >= reach {
		return nil, ground.Sea(point, nearest, b.Radius())
	}
	sea := ground.Sea(point, nearest, reach)
	if len(sea.Coast) == 0 {
		return nil, sea
	}
	return &clicks.Wave{
		Reach: reach, Rings: tsunami.Rings, Depth: tsunami.Depth, Cap: int(math.Round(tsunami.Bombs * bomb.Tiles())),
		Coast: sea.Coast,
	}, sea
}
