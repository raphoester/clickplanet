package world

import (
	"errors"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	ErrOrder    = errors.New("invalid world Void order")
	ErrStale    = errors.New("the world Void has changed")
	ErrInactive = errors.New("there is no active world Void")
	ErrTarget   = errors.New("the Void target is gone or protected")
)

// State contains game data only. Neither player identities nor practice
// wallets are part of the world invasion.
type State struct {
	Format             int
	History            organism.Activity
	Live               *organism.Checkpoint
	Pending            int
	Strikes, Liberated uint64
}

func (f *Front) Save() State {
	return State{Format: 1, History: f.history, Live: f.invasion.Checkpoint(), Pending: f.hits, Strikes: f.strikes, Liberated: f.liberated}
}

// A restored invasion belongs to a fresh map epoch. A strike from before
// the restart must fail even when the target's growth beat matches.
func (f *Front) Restore(s State, opening clicks.MapVersion) error {
	if s.Format != 1 || s.History.Average <= 0 || s.Pending < 0 {
		return organism.ErrCheckpoint
	}
	if s.Live != nil {
		restored, err := organism.Restore(f.board, f.board.Ground.Tiles(), s.Live)
		if err != nil {
			return fmt.Errorf("restore invasion: %w", err)
		}
		f.invasion, f.opening = restored, opening
	}
	f.history, f.hits, f.strikes, f.liberated = s.History, s.Pending, s.Strikes, s.Liberated
	return nil
}

func (f *Front) Epoch(epoch uint32) {
	f.board.Epoch = epoch
	if f.Active() {
		f.opening = clicks.MapVersion{Epoch: epoch}
	}
}

type Status struct {
	Revision                     string
	Board                        clicks.BoardName
	Phase                        string
	Area, Hearts, Live, Pending  int
	Regulatory                   organism.Regulation
	Power                        float64
	Strikes, Liberated           uint64
	ProjectedArea, ProjectedHeld int
}

type Order struct {
	Revision      string
	Board         clicks.BoardName
	Action        string
	Origin, Spore uint32
	Controls      *organism.Settings
}

func (f *Front) Status() Status {
	s := Status{Phase: "idle", Board: f.board.Ground.Name(), Power: f.history.Power, Strikes: f.strikes, Liberated: f.liberated}
	s.Regulatory.Settings = organism.DefaultSettings()
	if f.Active() {
		v := f.invasion
		s.Phase = "combat"
		if v.Erupting() {
			s.Phase = "eruption"
		}
		s.Area, s.Hearts, s.Regulatory = len(v.Cells), len(v.Hearts), v.Regulation()
		for _, l := range v.Filaments() {
			if l.Remaining == 0 {
				s.Live++
			} else {
				s.Pending++
			}
		}
	} else if f.opening.Epoch != 0 {
		if f.invasion == nil {
			s.Phase = "stopped"
		} else {
			s.Phase = "defeated"
		}
	}
	return s
}

// Preview uses the same two route plans as launch. No tile is reserved.
func (f *Front) Preview(origin uint32) (Status, error) {
	if f.Active() {
		return Status{}, ErrRunning
	}
	last := f.board.Ground.Tiles()
	if last < organism.OpeningSize {
		return Status{}, organism.ErrFootprint
	}
	var held int
	if origin == 0 {
		origin, held = f.chooseSite(0)
	} else {
		var err error
		held, err = organism.ColonyClaims(f.board, origin)
		if err != nil {
			return Status{}, fmt.Errorf("preview: %w", err)
		}
	}
	if origin == 0 {
		return Status{}, organism.ErrFootprint
	}
	spore, other := f.chooseSite(origin)
	if spore == 0 {
		return Status{}, organism.ErrFootprint
	}
	s := f.Status()
	s.Regulatory.Origin, s.Regulatory.Spore = origin, spore
	s.ProjectedArea, s.ProjectedHeld = organism.OpeningSize, held+other
	return s, nil
}

func (f *Front) Control(at clicks.MapVersion, o Order) error {
	switch o.Action {
	case "start":
		if o.Origin == 0 || o.Controls == nil || o.Controls.Strength < 50 || o.Controls.Strength > 200 || o.Controls.Paused {
			return ErrOrder
		}
		if err := f.erupt(at, o.Origin, o.Spore); err != nil {
			return err
		}
		f.strikes, f.liberated = 0, 0
		return f.Tune(at, *o.Controls)
	case "stop", "pause", "resume", "tune":
		if !f.Active() {
			return ErrInactive
		}
		if o.Origin != 0 || o.Spore != 0 || (o.Action == "tune") != (o.Controls != nil) {
			return ErrOrder
		}
		if o.Action == "stop" {
			f.Stop(f.opening)
			return nil
		}
		current := f.invasion.Regulation().Settings
		if o.Controls != nil {
			pause := current.Paused
			current = *o.Controls
			current.Paused = pause
		} else {
			current.Paused = o.Action == "pause"
		}
		return f.Tune(f.opening, current)
	default:
		return ErrOrder
	}
}

func (f *Front) Header() clicks.VoidChange {
	d := clicks.VoidChange{Opening: f.opening}
	if f.Active() {
		r := f.invasion.Regulation()
		d.Origin, d.Remaining, d.Paused = r.Origin, r.Remaining, r.Paused
		d.Spore, d.SporeIn, d.Counter = r.Spore, r.SporeIn, r.Counter
		d.Area, d.Hearts = len(f.invasion.Cells), len(f.invasion.Hearts)
	}
	return d
}

// Changes compares with the map's last published cells. Only a beat or
// operator intervention scans the tissue. A burst of hits stays local.
func (f *Front) Changes(previous map[uint32]organism.Tissue, routes []organism.Filament, hit uint32, more ...uint32) clicks.VoidChange {
	d := f.Header()
	if !f.Active() {
		return d
	}
	v := f.invasion
	add := func(id uint32) {
		c := v.Tissue(id)
		if c == previous[id] {
			return
		}
		if c.ID == 0 {
			d.Freed = append(d.Freed, id)
		} else {
			d.Cells = append(d.Cells, c)
		}
	}
	switch {
	case hit == 0:
		for id := range v.Cells {
			add(id)
		}
		for id := range previous {
			if v.Cells[id] == nil {
				d.Freed = append(d.Freed, id)
			}
		}
	case len(more) > 0:
		// Restrict work to the targets and any newly exposed tissue.
		touched := cpcolls.NewSetWithCapacity[uint32](len(more) + 1)
		touch := func(id uint32) {
			touched.Add(id)
			if v.Cells[id] == nil {
				touched.Add(f.board.Neighbours(id)...)
			}
		}
		touch(hit)
		for _, id := range more {
			touch(id)
		}
		touched.ForEach(add)
		if !slices.ContainsFunc(routes, func(l organism.Filament) bool { return touched.Contains(l.From) || touched.Contains(l.To) }) {
			return d
		}
	default:
		add(hit)
		if v.Cells[hit] != nil {
			return d
		}
		neighbours := f.board.Neighbours(hit)
		for _, id := range neighbours {
			add(id)
		}
		if !slices.ContainsFunc(routes, func(l organism.Filament) bool { return l.From == hit || l.To == hit }) {
			return d
		}
	}
	if next := v.Filaments(); !slices.Equal(routes, next) {
		d.RoutesChanged, d.Filaments = true, next
	}
	return d
}
