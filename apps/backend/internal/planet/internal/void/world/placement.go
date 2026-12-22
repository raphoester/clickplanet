package world

import (
	"cmp"
	"errors"
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
)

// Placement is used only for a read. An order carries the resolved tile
// IDs, so a protection arriving after preview can never move a chosen site.
type Placement struct {
	Fronts, Origin, Spore uint32
	OriginPin, SporePin   *clicks.Pin
}

var (
	ErrCoordinates = errors.New("use a tile ID or both latitude (−90 to 90) and longitude (−180 to 180) for each front")
	ErrOrigin      = errors.New("no room for the first colony at this tile or near these coordinates. Try a point further inland")
	ErrLanding     = errors.New("no room for the second colony at this tile or near these coordinates. Try a point further inland")
	ErrCrossing    = errors.New("choose a second site on a separate large landmass, between 4,100 and 15,900 km from the first")
)

func validSite(tile uint32, p *clicks.Pin) bool {
	return p == nil || tile == 0 && math.Abs(p.Latitude) <= 90 && math.Abs(p.Longitude) <= 180
}

func (f *Front) pin(id uint32) *clicks.Pin {
	point, ok := f.board.Ground.Geography().Position(id)
	if !ok {
		return nil
	}
	p := clicks.PinOf(point)
	return &p
}

// Search a small area in geographic order. Never turn an ocean, a protected
// region or an invalid exact tile into a random landing elsewhere. Limit
// the number of full colony plans while the map's read lock is held.
func (f *Front) resolve(tile uint32, pin *clicks.Pin) (uint32, int) {
	if pin == nil {
		if tile != 0 {
			if held, err := organism.ColonyClaims(f.board, tile); err == nil {
				return tile, held
			}
		}
		return 0, 0
	}
	const radius = 75.0 / 6371 // 75 km on Earth, in radians
	geo := f.board.Ground.Geography()
	point := pin.Point()
	near := geo.Within(point, radius)
	along := func(id uint32) float64 {
		p, _ := geo.Position(id)
		p = p.Unit()
		return point.X*p.X + point.Y*p.Y + point.Z*p.Z
	}
	slices.SortStableFunc(near, func(a, b uint32) int {
		return cmp.Compare(along(b), along(a))
	})
	examined := 0
	for _, id := range near {
		if !organism.CanRoot(f.board, id) {
			continue
		}
		if held, err := organism.ColonyClaims(f.board, id); err == nil {
			return id, held
		}
		examined++
		if examined == 12 {
			break
		}
	}
	return 0, 0
}

// Preview resolves the selected sites before filling any blanks. In
// particular, an automatic origin must respect a manually chosen landing.
func (f *Front) Preview(p Placement) (Status, error) {
	if f.Active() {
		return Status{}, ErrRunning
	}
	if p.Fronts > 2 || p.Fronts == 1 && (p.Spore != 0 || p.SporePin != nil) {
		return Status{}, ErrOrder
	}
	if !validSite(p.Origin, p.OriginPin) || !validSite(p.Spore, p.SporePin) {
		return Status{}, ErrCoordinates
	}
	origin, held := f.resolve(p.Origin, p.OriginPin)
	if origin == 0 && (p.Origin != 0 || p.OriginPin != nil) {
		return Status{}, ErrOrigin
	}
	spore, other := f.resolve(p.Spore, p.SporePin)
	if spore == 0 && (p.Spore != 0 || p.SporePin != nil) {
		return Status{}, ErrLanding
	}
	if origin == 0 {
		origin, held = f.chooseSite(spore)
		if origin == 0 {
			return Status{}, organism.ErrFootprint
		}
	}
	area := organism.ColonySize
	if p.Fronts != 1 {
		if spore == 0 {
			spore, other = f.chooseSite(origin)
			if spore == 0 {
				return Status{}, organism.ErrFootprint
			}
		}
		if !f.across(origin, spore) {
			return Status{}, ErrCrossing
		}
		area = organism.OpeningSize
	}
	s := f.Status()
	s.Regulatory.Origin, s.Regulatory.Spore = origin, spore
	s.OriginPin, s.SporePin = f.pin(origin), f.pin(spore)
	s.ProjectedArea, s.ProjectedHeld = area, held+other
	return s, nil
}
