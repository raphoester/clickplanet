package world

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

// Placement is used only for a read. An order carries the resolved tile
// IDs, so a protection arriving after preview can never move a chosen site.
type Placement struct {
	Fronts, Origin, Spore uint32
	OriginPin, SporePin   *cpterrain.Pin
	ExtraSites            []Site
}

type Site struct {
	Tile uint32
	Pin  *cpterrain.Pin
}

type choice struct {
	tile uint32
	organism.Footprint
}

var (
	ErrCoordinates = errors.New("use a tile ID or both latitude (−90 to 90) and longitude (−180 to 180) for each front")
	ErrOrigin      = errors.New("no viable opening at this origin. Choose another tile or pin nearby, away from locked or armed ground")
	ErrLanding     = errors.New("no viable opening at the second site. Choose another tile or pin nearby, away from locked or armed ground")
	ErrCrossing    = errors.New("choose a second site on a separate large landmass, between 4,100 and 15,900 km from the first")
)

func validSite(tile uint32, p *cpterrain.Pin) bool {
	return p == nil || tile == 0 && math.Abs(p.Latitude) <= 90 && math.Abs(p.Longitude) <= 180
}

func (f *Front) pin(id uint32) *cpterrain.Pin {
	point, ok := f.board.Ground.Geography().Position(id)
	if !ok {
		return nil
	}
	p := cpterrain.PinOf(point)
	return &p
}

// Search a small area in geographic order. Never turn an ocean, a protected
// region or an invalid exact tile into a random landing elsewhere. Limit
// the number of full colony plans while the map's read lock is held.
func (f *Front) resolve(tile uint32, pin *cpterrain.Pin) choice {
	g := openingBoard{f.board}
	if pin == nil {
		if plan, err := organism.PlanColony(g, tile); err == nil {
			return choice{tile, plan}
		}
		return choice{}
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
		if !organism.CanRoot(g, id) {
			continue
		}
		if plan, err := organism.PlanColony(g, id); err == nil {
			return choice{id, plan}
		}
		examined++
		if examined == 12 {
			break
		}
	}
	return choice{}
}

// Preview resolves the selected sites before filling any blanks. In
// particular, an automatic origin must respect a manually chosen landing.
func (f *Front) Preview(p Placement) (Status, error) {
	if f.Active() {
		return Status{}, ErrRunning
	}
	if p.Fronts == 0 {
		p.Fronts = 2
	}
	if p.Fronts > organism.MaxFronts || len(p.ExtraSites) > max(0, int(p.Fronts)-2) ||
		p.Fronts == 1 && (p.Spore != 0 || p.SporePin != nil) {
		return Status{}, ErrOrder
	}
	sites := [organism.MaxFronts]Site{{p.Origin, p.OriginPin}, {p.Spore, p.SporePin}}
	copy(sites[2:], p.ExtraSites)
	ids := make([]uint32, p.Fronts)
	auto := siteSearch{occupied: cpcolls.NewSetWithCapacity[uint32](len(ids) * organism.ColonySize)}
	held := 0
	for i, site := range sites[:p.Fronts] {
		if site.Tile == 0 && site.Pin == nil {
			continue
		}
		if !validSite(site.Tile, site.Pin) {
			return Status{}, ErrCoordinates
		}
		pick := f.resolve(site.Tile, site.Pin)
		if pick.tile == 0 {
			switch i {
			case 0:
				return Status{}, ErrOrigin
			case 1:
				return Status{}, ErrLanding
			default:
				return Status{}, fmt.Errorf("front %d: %w", i+1, organism.ErrFootprint)
			}
		}
		if i == 1 && ids[0] != 0 && !f.across(ids[0], pick.tile) {
			return Status{}, ErrCrossing
		}
		if slices.ContainsFunc(pick.Tiles, auto.occupied.Contains) {
			return Status{}, fmt.Errorf("front %d: %w", i+1, organism.ErrOverlap)
		}
		ids[i] = pick.tile
		auto.occupied.Add(pick.Tiles...)
		held += pick.Held
	}
	for i, id := range ids {
		if id != 0 {
			continue
		}
		var across uint32
		if len(ids) >= 2 && i < 2 {
			across = ids[1-i]
		}
		pick := auto.choose(f, across, ids, i)
		if pick.tile == 0 {
			return Status{}, fmt.Errorf("front %d: %w", i+1, organism.ErrFootprint)
		}
		ids[i] = pick.tile
		auto.occupied.Add(pick.Tiles...)
		held += pick.Held
	}
	s := f.Status()
	s.Regulatory.Origin = ids[0]
	if len(ids) > 1 {
		if !f.across(ids[0], ids[1]) {
			return Status{}, ErrCrossing
		}
		s.Regulatory.Spore = ids[1]
		if len(ids) > 2 {
			s.Regulatory.ExtraSpores = ids[2:]
		}
	}
	f.locate(&s)
	s.ProjectedArea, s.ProjectedHeld = len(ids)*organism.ColonySize, held
	auto.occupied.ForEach(func(id uint32) {
		if f.board.Read(id).Shields > 0 {
			s.ProjectedShielded++
		}
	})
	return s, nil
}

func (f *Front) locate(s *Status) {
	s.OriginPin, s.SporePin = f.pin(s.Regulatory.Origin), f.pin(s.Regulatory.Spore)
	for _, id := range s.Regulatory.ExtraSpores {
		s.ExtraPins = append(s.ExtraPins, f.pin(id))
	}
}
