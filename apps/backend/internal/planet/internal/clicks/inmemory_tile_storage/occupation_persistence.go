package inmemory_tile_storage

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcheckpoint"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// The map, paid hit totals and outbox must commit together, even if a
// controller hasn't seen the most recent strikes. Only the controller
// interprets Checkpoint. The surface and journal belong to Planet.
type occupationSave struct {
	legacy            bool
	Checkpoint        []byte
	Surface           clicks.OccupationChange
	Impacts           []uint32
	Paid, PaidStrikes uint64
	Sides             map[string]side
	Cleared           []uint32
}

func (s *Storage) drainOccupationLocked() *occupationSave {
	a := &s.occupation
	if !a.enabled || !a.dirty || a.recovering {
		return nil
	}
	a.dirty = false
	d := a.header
	d.Cells = make([]clicks.OccupiedTile, 0, len(s.board.occupied))
	for _, cell := range s.board.occupied {
		d.Cells = append(d.Cells, cell)
	}
	d.RoutesChanged, d.Links = true, a.routes
	cleared := make([]uint32, 0, a.cleared.Len())
	a.cleared.ForEach(func(id uint32) { cleared = append(cleared, id) })
	return &occupationSave{
		Checkpoint: a.checkpoint, Surface: d, Impacts: slices.Clone(a.impacts), Paid: a.paid, PaidStrikes: a.paidStrikes,
		Sides: maps.Clone(a.sides), Cleared: cleared,
	}
}

const occupationMagic = "CPOC1"

// With no surface or impacts the private checkpoint is the only large
// field. Leave it intact after a fixed prefix, so an offline downgrade can
// unwrap a stopped world without decoding any private gameplay data.
// The prefix holds the signature, whether an opening existed, and paid
// activity since the last pulse. Active saves never use this signature.
const (
	idleMagic  = "CPIDLE1"
	idleHeader = len(idleMagic) + 1 + 8
)

func encodeOccupation(save *occupationSave) ([]byte, error) {
	if save.Surface.Area == 0 && len(save.Impacts) == 0 {
		data := make([]byte, idleHeader, idleHeader+len(save.Checkpoint))
		copy(data, idleMagic)
		if save.Surface.Opening.Epoch != 0 {
			data[len(idleMagic)] = 1
		}
		binary.BigEndian.PutUint64(data[idleHeader-8:], save.Paid)
		return append(data, save.Checkpoint...), nil
	}
	data, err := cpcheckpoint.Encode(occupationMagic, save)
	if err != nil {
		return nil, fmt.Errorf("encode occupation: %w", err)
	}
	return data, nil
}

func decodeOccupation(data []byte) (occupationSave, error) {
	var saved occupationSave
	if bytes.HasPrefix(data, []byte(idleMagic)) {
		if len(data) <= idleHeader || data[len(idleMagic)] > 1 {
			return saved, errors.New("invalid idle checkpoint")
		}
		saved.Surface.Opening.Epoch = uint32(data[len(idleMagic)])
		saved.Paid = binary.BigEndian.Uint64(data[idleHeader-8 : idleHeader])
		saved.Checkpoint = data[idleHeader:]
		return saved, nil
	}
	if body, ok := bytes.CutPrefix(data, []byte(occupationMagic)); ok {
		if err := cpcheckpoint.Decode(body, &saved); err != nil {
			return saved, fmt.Errorf("read occupied surface: %w", err)
		}
		return saved, nil
	}
	return legacyFootprint(data)
}

// The pre-split row stored only a private checkpoint. Read just its
// footprint so those claims remain hidden and locked from the first map
// read. The controller must re-project that same footprint before play.
func legacyFootprint(data []byte) (occupationSave, error) {
	var old struct {
		Format int
		Live   *struct{ Cells []struct{ ID uint32 } }
	}
	if err := cpcheckpoint.Decode(data, &old); err != nil {
		return occupationSave{}, fmt.Errorf("decode legacy footprint: %w", err)
	}
	if old.Format != 1 {
		return occupationSave{}, errors.New("unknown occupation format")
	}
	save := occupationSave{legacy: old.Live != nil, Checkpoint: data}
	if old.Live != nil {
		for _, c := range old.Live.Cells {
			save.Surface.Cells = append(save.Surface.Cells, clicks.OccupiedTile{ID: c.ID})
		}
		save.Surface.Area = len(old.Live.Cells)
		save.Surface.Protected = true
	}
	return save, nil
}

func (s *Storage) loadOccupationLocked(ctx context.Context) error {
	a := &s.occupation
	if !a.enabled {
		return nil
	}
	data, err := s.persistence.LoadOccupation(ctx, s.stage.Map)
	if err != nil {
		return fmt.Errorf("load occupation: %w", err)
	}
	if len(data) == 0 {
		return nil
	}
	save, err := decodeOccupation(data)
	if err != nil {
		return fmt.Errorf("read saved occupation: %w", err)
	}
	a.recovering = save.legacy
	d := save.Surface
	if len(save.Checkpoint) == 0 || len(d.Cells) != d.Area || len(d.Freed) != 0 || save.PaidStrikes > save.Paid {
		return errors.New("invalid saved occupation")
	}
	seen := cpcolls.NewSetWithCapacity[uint32](len(d.Cells))
	anchors := 0
	for _, c := range d.Cells {
		if c.ID == 0 || c.ID > s.board.last() || seen.Contains(c.ID) || s.board.locked(c.ID) || s.played.Capitals().Is(c.ID) || (!a.recovering && c.HP <= 0) {
			return fmt.Errorf("invalid occupied tile %d", c.ID)
		}
		if c.Anchor {
			anchors++
		}
		seen.Add(c.ID)
	}
	if anchors != d.Anchors {
		return errors.New("invalid saved anchor count")
	}
	if d.Area > 0 || d.Opening.Epoch != 0 {
		d.Opening = s.version
	}
	a.checkpoint, a.paid, a.impacts = save.Checkpoint, save.Paid, save.Impacts
	a.paidStrikes = save.PaidStrikes
	a.lastAnchor = len(a.impacts)
	s.applyOccupationLocked(d)
	if d.Area > 0 {
		a.sides = save.Sides
		if len(a.sides) > 0 && s.SupportRestored != nil {
			s.SupportRestored()
		}
		if len(save.Cleared) > 0 {
			a.cleared = cpcolls.NewSet(save.Cleared...)
		}
	}
	return nil
}
