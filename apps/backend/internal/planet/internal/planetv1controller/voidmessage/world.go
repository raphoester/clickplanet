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

func WorldStatus(s world.Status) *planetv1.WorldVoidStatus {
	r := s.Regulatory
	return &planetv1.WorldVoidStatus{
		Revision: s.Revision, Board: string(s.Board), Phase: s.Phase, Paused: r.Paused, Origin: r.Origin,
		Spore: r.Spore, SporeInBeats: uint32(r.SporeIn), CounterattackBeats: uint32(r.Counter),
		Area: uint32(s.Area), Hearts: uint32(s.Hearts), RemainingBeats: uint32(r.Remaining), GrowthLeft: uint32(r.GrowthLeft),
		Effective: uint32(r.Effective), Response: string(r.Response), ResponseBeats: uint32(r.Hold), Power: s.Power,
		Strikes: s.Strikes, Liberated: s.Liberated, LiveFilaments: uint32(s.Live), PendingFilaments: uint32(s.Pending),
		Controls:      &planetv1.VoidControls{Strength: uint32(r.Strength), Automatic: r.Automatic, Contain: r.Contain},
		ProjectedArea: uint32(s.ProjectedArea), ProjectedHeld: uint32(s.ProjectedHeld), Reference: uint32(r.Reference),
	}
}

func WorldError(err error) error {
	switch {
	case errors.Is(err, world.ErrStale):
		return connect.NewError(connect.CodeAborted, world.ErrStale)
	case errors.Is(err, world.ErrOrder), errors.Is(err, organism.ErrSettings):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, world.ErrBoard), errors.Is(err, world.ErrInactive), errors.Is(err, world.ErrRunning), errors.Is(err, clicks.ErrFrozen):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, organism.ErrFootprint), errors.Is(err, organism.ErrSeed):
		return connect.NewError(connect.CodeFailedPrecondition, organism.ErrFootprint)
	default:
		return fmt.Errorf("world Void: %w", err)
	}
}
