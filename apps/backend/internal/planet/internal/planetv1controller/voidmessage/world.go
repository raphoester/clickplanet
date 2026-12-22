package voidmessage

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
)

// A cached admin tab can still read new revisions. Do not silently turn
// its old "Max power" command into a much stronger order after a deploy.
func Settings(c *planetv1.VoidControls) (*organism.Settings, error) {
	if c.GetMaxStrength() != organism.MaxStrength {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Void power scale changed. Reload the back office before changing power"))
	}
	return &organism.Settings{Strength: int(c.GetStrength()), Automatic: c.GetAutomatic(), Contain: c.GetContain()}, nil
}

func controls(r organism.Regulation) *planetv1.VoidControls {
	return &planetv1.VoidControls{
		Strength: uint32(r.Strength), MaxStrength: organism.MaxStrength,
		Automatic: r.Automatic, Contain: r.Contain,
	}
}

func coordinates(p *clicks.Pin) *planetv1.VoidCoordinates {
	if p == nil {
		return nil
	}
	return &planetv1.VoidCoordinates{Latitude: &p.Latitude, Longitude: &p.Longitude}
}

func WorldStatus(s world.Status) *planetv1.WorldVoidStatus {
	r := s.Regulatory
	var fronts uint32
	if r.Origin != 0 {
		fronts = 1
		if r.Spore != 0 {
			fronts++
		}
	}
	extra := make([]*planetv1.VoidSite, 0, len(r.ExtraSpores))
	for i, tile := range r.ExtraSpores {
		site := &planetv1.VoidSite{Tile: tile}
		if i < len(s.ExtraPins) {
			site.Coordinates = coordinates(s.ExtraPins[i])
		}
		extra = append(extra, site)
		fronts++
	}
	return &planetv1.WorldVoidStatus{
		ExtraSites: extra,
		Fronts:     fronts, OriginCoordinates: coordinates(s.OriginPin), SporeCoordinates: coordinates(s.SporePin),
		Revision: s.Revision, Board: string(s.Board), Phase: s.Phase, Paused: r.Paused, Origin: r.Origin,
		Spore: r.Spore, SporeInBeats: uint32(r.SporeIn), CounterattackBeats: uint32(r.Counter),
		Area: uint32(s.Area), Hearts: uint32(s.Hearts), RemainingBeats: uint32(r.Remaining), GrowthLeft: uint32(r.GrowthLeft),
		Effective: uint32(r.Effective), Response: string(r.Response), ResponseBeats: uint32(r.Hold), Power: s.Power,
		Strikes: s.Strikes, Liberated: s.Liberated, LiveFilaments: uint32(s.Live), PendingFilaments: uint32(s.Pending),
		Controls:      controls(r),
		ProjectedArea: uint32(s.ProjectedArea), ProjectedHeld: uint32(s.ProjectedHeld), Reference: uint32(r.Reference),
		ProjectedShielded: uint32(s.ProjectedShielded),
	}
}

func WorldError(err error) error {
	switch {
	case errors.Is(err, world.ErrStale):
		return connect.NewError(connect.CodeAborted, world.ErrStale)
	case errors.Is(err, world.ErrCoordinates):
		return connect.NewError(connect.CodeInvalidArgument, world.ErrCoordinates)
	case errors.Is(err, world.ErrOrigin):
		return connect.NewError(connect.CodeFailedPrecondition, world.ErrOrigin)
	case errors.Is(err, world.ErrLanding):
		return connect.NewError(connect.CodeFailedPrecondition, world.ErrLanding)
	case errors.Is(err, world.ErrCrossing):
		return connect.NewError(connect.CodeFailedPrecondition, world.ErrCrossing)
	case errors.Is(err, organism.ErrOverlap), errors.Is(err, organism.ErrFootprint):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, world.ErrOrder), errors.Is(err, organism.ErrSettings):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, world.ErrBoard), errors.Is(err, world.ErrInactive), errors.Is(err, world.ErrRunning), errors.Is(err, clicks.ErrFrozen):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, organism.ErrSeed):
		return connect.NewError(connect.CodeFailedPrecondition, organism.ErrFootprint)
	default:
		return fmt.Errorf("world Void: %w", err)
	}
}
