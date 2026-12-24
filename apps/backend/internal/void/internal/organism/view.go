package organism

import "slices"

// View is a point-in-time copy of the active tissue. It contains no account
// identifiers. The world adapter stamps it with the event's opening version.
type View struct {
	Regulation Regulation
	Beat       int
	Power      float64
	Hearts     []Organ
	Cells      []Tissue
	Transfers  []Transfer
	Filaments  []Filament
}

// Development is present only at a living heart of a world outbreak.
type Development struct {
	Level, LevelProgress, NextLevelTiles uint8
	NextLevelBeats                       uint16
	LevelHeld                            bool
}

// HP is the number of hits remaining on the map. At a heart it is a
// read-only projection of Reserve. Only hearts have an energy capacity.
type Tissue struct {
	ID uint32
	Development
	HP, Capacity, Gestation, Dying int
	Core, Source                   uint32
	MovedFrom, AidFrom             uint32
	RemoteAid                      bool
	SeedBlock                      SeedBlock
	Born                           int
	Open, Contracting              bool
	Nursery, Budding, Seeding      bool
}

type Organ struct {
	ID          uint32
	Energy, Max int
	Mature      bool
	Development
}

func (v *Invasion) View() View {
	s := View{Beat: v.Beat, Power: v.Power, Hearts: make([]Organ, 0, len(v.Hearts)), Cells: make([]Tissue, 0, len(v.Cells))}
	s.Regulation = v.Regulation()
	s.Filaments = v.Filaments()
	for _, id := range v.Centres() {
		h := v.Hearts[id]
		s.Hearts = append(s.Hearts, Organ{ID: id, Energy: h.Reserve, Max: h.Capacity(), Mature: h.Mature, Development: v.development(h)})
	}
	for _, id := range v.Tiles() {
		s.Cells = append(s.Cells, v.Tissue(id))
	}
	for _, tr := range v.Transfers {
		if slices.ContainsFunc(tr.Path, func(id uint32) bool { return v.Cells[id] == nil }) {
			continue
		}
		tr.Path = slices.Clone(tr.Path)
		s.Transfers = append(s.Transfers, tr)
	}
	return s
}

// Tissue reports the public state of one tile. After a strike only the target,
// its neighbours and adjacent routes may have changed.
func (v *Invasion) Tissue(id uint32) Tissue {
	c := v.Cells[id]
	if c == nil {
		return Tissue{}
	}
	t := Tissue{ID: id, HP: c.HP, Gestation: c.Investment * 100 / Gestation, Core: c.Core, Source: c.Source, Born: c.Born, Open: v.Exposed(id)}
	if c.Core == id {
		if h := v.Hearts[id]; h != nil {
			t.HP, t.Capacity = h.Reserve, h.Capacity()
			t.Development = v.development(h)
			t.Contracting = h.Contracting && v.defending() && !v.Paused()
			t.Budding = h.Nest != 0 && v.Cells[h.Nest] != nil
			t.Seeding = v.motion != nil && v.motion.Charge == id
			if v.motion != nil && h.Level == seedLevel && v.motion.Charge != id {
				t.SeedBlock = v.motion.blocks[id]
			}
			if h.Moved == v.Beat {
				t.MovedFrom = h.From
			}
			if !v.Paused() && v.Hearts[h.AidFrom] != nil {
				t.AidFrom, t.RemoteAid = h.AidFrom, h.RemoteAid
			}
		}
	} else if v.motion != nil && c.Core == 0 {
		h := v.Hearts[c.Source]
		t.Nursery = h != nil && h.Nest == id
	}
	if c.Isolated > 0 {
		t.Dying = max(1, Necrosis-(v.Beat-c.Isolated))
	}
	return t
}
