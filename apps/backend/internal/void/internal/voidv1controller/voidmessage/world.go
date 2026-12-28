package voidmessage

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
)

// A cached admin tab can still read new revisions. Do not silently turn
// its old "Max power" command into a much stronger order after a deploy.
func Settings(c *voidv1.VoidControls) (*organism.Settings, error) {
	if c.GetMaxStrength() != organism.MaxStrength {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the Void power scale changed. Reload the back office before changing power"))
	}
	return &organism.Settings{Strength: int(c.GetStrength()), Automatic: c.GetAutomatic(), Contain: c.GetContain()}, nil
}

func controls(r organism.Regulation) *voidv1.VoidControls {
	return &voidv1.VoidControls{
		Strength: uint32(r.Strength), MaxStrength: organism.MaxStrength,
		Automatic: r.Automatic, Contain: r.Contain,
	}
}

func coordinates(p *cpterrain.Pin) *voidv1.VoidCoordinates {
	if p == nil {
		return nil
	}
	return &voidv1.VoidCoordinates{Latitude: &p.Latitude, Longitude: &p.Longitude}
}

func Migration(f organism.Flight) *voidv1.Migration {
	if f.From == 0 {
		return nil
	}
	return &voidv1.Migration{FromTile: f.From, ToTile: f.To, RemainingBeats: uint32(f.Remaining), FlightBeats: organism.FlightBeats, Held: f.Held}
}

func SeedWindow(w organism.SeedWindow) *voidv1.SeedWindow {
	if w.MinimumTiles == 0 {
		return nil
	}
	return &voidv1.SeedWindow{
		MinimumTiles: uint32(w.MinimumTiles), WaitBeats: uint32(w.Wait),
		Suspended: w.Suspended, ChargingTile: w.Charging,
		ColonyTiles: uint32(w.ColonyTiles), JourneyBeats: uint32(w.JourneyBeats), LandedFrom: w.LandedFrom,
		MovingHearts: uint32(w.MovingHearts),
	}
}

func WorldStatus(s world.Status) *voidv1.WorldVoidStatus {
	r := s.Regulatory
	var fronts uint32
	if r.Origin != 0 {
		fronts = 1
		if r.Spore != 0 {
			fronts++
		}
	}
	extra := make([]*voidv1.VoidSite, 0, len(r.ExtraSpores))
	for i, tile := range r.ExtraSpores {
		site := &voidv1.VoidSite{Tile: tile}
		if i < len(s.ExtraPins) {
			site.Coordinates = coordinates(s.ExtraPins[i])
		}
		extra = append(extra, site)
		fronts++
	}
	colonies := make([]*voidv1.WorldColony, 0, len(s.Colonies))
	for _, c := range s.Colonies {
		colonies = append(colonies, &voidv1.WorldColony{
			Site:   &voidv1.VoidSite{Tile: c.Site, Coordinates: coordinates(c.Pin)},
			Hearts: uint32(c.Hearts), Phase: c.Phase,
		})
	}
	var trend *voidv1.WorldVoidTrend
	if t := s.Trend; t.Beats > 0 {
		trend = &voidv1.WorldVoidTrend{
			Beats: uint32(t.Beats), Births: uint32(t.Births), Deaths: uint32(t.Deaths),
			InitialArea: uint32(t.InitialArea), FinalArea: uint32(t.FinalArea),
			InitialFronts: uint32(t.InitialFronts), FinalFronts: uint32(t.FinalFronts),
			Paid: uint64(t.Paid), PaidStrikes: uint64(t.PaidStrikes), Declining: t.Declining,
			RecoveryPoints: uint32(t.RecoveryPoints), RecoveryBeats: uint32(t.RecoveryBeats), CooldownBeats: uint32(t.CooldownBeats),
		}
	}
	return &voidv1.WorldVoidStatus{
		Trend:     trend,
		Migration: Migration(s.Migration), Destination: coordinates(s.Destination), Colonies: colonies,
		SeedWindow: SeedWindow(s.SeedWindow), GroupRestBeats: uint32(s.GroupRest),
		ExtraSites: extra, HeartsByLevel: s.HeartsByLevel,
		Fronts: fronts, OriginCoordinates: coordinates(s.OriginPin), SporeCoordinates: coordinates(s.SporePin),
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
	case errors.Is(err, world.ErrBoard), errors.Is(err, world.ErrInactive), errors.Is(err, world.ErrRunning), errors.Is(err, world.ErrFrozen):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, organism.ErrSeed):
		return connect.NewError(connect.CodeFailedPrecondition, organism.ErrFootprint)
	default:
		return fmt.Errorf("world Void: %w", err)
	}
}
