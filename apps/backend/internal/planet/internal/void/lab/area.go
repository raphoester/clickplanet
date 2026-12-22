// Package lab runs a reproducible local match and simulated players against
// the same organism. It owns the test fixtures, never the rules of the Void.
package lab

import (
	"fmt"
	"math"
	"slices"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Tile struct {
	ID      uint32
	X, Y    float64
	Flag    string
	Links   []uint32
	Capital bool `json:",omitempty"`
}

type Area struct {
	Board     string
	Centre    uint32
	Epicentre uint32
	Spore     uint32
	Tiles     []Tile
	Chart     []organism.Passage
	index     map[uint32]int
}

func (a *Area) Prepare() error {
	a.index = make(map[uint32]int, len(a.Tiles))
	for i, t := range a.Tiles {
		if _, ok := a.index[t.ID]; t.ID == 0 || ok || len(t.Links) > 6 {
			return fmt.Errorf("invalid tile %d", t.ID)
		}
		a.index[t.ID] = i
	}
	for _, t := range a.Tiles {
		for _, n := range t.Links {
			v, ok := a.index[n]
			if !ok || n == t.ID || !slices.Contains(a.Tiles[v].Links, t.ID) {
				return fmt.Errorf("invalid edge %d to %d", t.ID, n)
			}
		}
	}
	for _, strip := range a.Chart {
		if len(strip) == 0 || len(strip) > organism.MaxFilaments {
			return fmt.Errorf("invalid sea crossing width %d", len(strip))
		}
		seen := cpcolls.NewSet[uint32]()
		for _, p := range strip {
			for _, t := range p {
				if _, ok := a.index[t]; !ok || seen.Contains(t) || len(a.Neighbours(t)) >= 6 {
					return fmt.Errorf("invalid sea anchor %d", t)
				}
				seen.Add(t)
			}
		}
	}
	if _, ok := a.index[a.Centre]; !ok {
		return fmt.Errorf("missing centre %d", a.Centre)
	}
	if a.Epicentre == 0 {
		a.Epicentre = a.Centre
	}
	if _, ok := a.index[a.Epicentre]; !ok {
		return fmt.Errorf("missing epicentre %d", a.Epicentre)
	}
	if _, ok := a.index[a.Spore]; !ok && a.Spore != 0 {
		return fmt.Errorf("missing spore destination %d", a.Spore)
	}
	return nil
}

func (a *Area) Passages() []organism.Passage { return a.Chart }

func (a *Area) Neighbours(id uint32) []uint32 {
	i, ok := a.index[id]
	if !ok {
		return nil
	}
	return a.Tiles[i].Links
}

func (a *Area) Site(id uint32) organism.Site {
	i, ok := a.index[id]
	if !ok {
		return organism.Protected
	}
	if a.Tiles[i].Flag == "" {
		return organism.Vacant
	}
	return organism.Settled
}

// Keep the original tutorial and campaign fixtures reproducible. The
// eruption and Channel use the board's capital exclusions, like the world host.
type protectedArea struct{ *Area }

func (a protectedArea) Site(id uint32) organism.Site {
	if i, ok := a.index[id]; !ok || a.Tiles[i].Capital {
		return organism.Protected
	}
	return a.Area.Site(id)
}

func (a *Area) tile(id uint32) Tile { return a.Tiles[a.index[id]] }

func (a *Area) nearest(x, y float64) uint32 {
	best := math.Inf(1)
	var choice uint32
	for _, t := range a.Tiles {
		if len(t.Links) != 6 {
			continue
		}
		dx, dy := t.X-x, t.Y-y
		if d := dx*dx + dy*dy; d < best {
			choice, best = t.ID, d
		}
	}
	return choice
}

func (a *Area) disk(id uint32, radius int) []uint32 {
	found := cpcolls.NewSet(id)
	queue := []uint32{id}
	start := 0
	for n := 0; n < radius; n++ {
		end := len(queue)
		for _, t := range queue[start:end] {
			for _, near := range a.Neighbours(t) {
				if !found.Contains(near) {
					queue = append(queue, near)
					found.Add(near)
				}
			}
		}
		start = end
	}
	return queue
}

func (a *Area) line(from, to uint32) []uint32 {
	seen := map[uint32]uint32{from: 0}
	queue := []uint32{from}
	for at := 0; at < len(queue); at++ {
		id := queue[at]
		if id == to {
			route := []uint32{}
			for id != 0 {
				route = append(route, id)
				id = seen[id]
			}
			slices.Reverse(route)
			return route
		}
		for _, n := range a.Neighbours(id) {
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = id
			queue = append(queue, n)
		}
	}
	return nil
}
