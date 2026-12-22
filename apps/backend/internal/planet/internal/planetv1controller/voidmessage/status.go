// Package voidmessage maps the shared read model for an order and a poll.
package voidmessage

import (
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
)

func Status(s rehearsal.Status) *planetv1.VoidRehearsal {
	r, p := s.Rules, s.Players
	ms := func(d time.Duration) uint32 { return uint32(d.Milliseconds()) }
	remaining := func(beats int) uint32 {
		return ms(max(0, time.Duration(beats)*organism.Period-s.Elapsed%organism.Period))
	}
	out := &planetv1.VoidRehearsal{
		Invitation: s.Invitation, Joined: uint32(s.Joined), HumanStrikes: uint32(s.HumanStrikes),
		LiveFilaments: uint32(s.LiveFilaments), PendingFilaments: uint32(s.PendingFilaments),
		Revision: s.Revision, Phase: s.Phase, Paused: r.Paused, ElapsedMs: ms(s.Elapsed), EruptionLeftMs: remaining(r.Remaining),
		SporeInMs: remaining(r.SporeIn), CounterattackLeftMs: remaining(r.Counter),
		Area: uint32(s.Area), Hearts: uint32(s.Hearts), Peak: uint32(s.Peak), Opening: uint32(r.Opening),
		GrowthLeft: uint32(r.GrowthLeft), Reference: uint32(r.Reference), Effective: uint32(s.Effective),
		Response: string(r.Response), ResponseLeftMs: remaining(r.Hold), ReadyInMs: remaining(r.Cooldown), Defences: uint32(r.Defences), Brakes: uint32(r.Brakes),
		Power: s.Power, Clicks: uint32(s.Counts.Clicks), Strikes: uint32(s.Counts.Strikes), Liberated: uint32(s.Counts.Saved), Killed: uint32(s.Counts.Kills),
	}
	if s.Phase != "idle" {
		out.Controls = &planetv1.VoidControls{Strength: uint32(r.Strength), Automatic: r.Automatic, Contain: r.Contain}
		out.Players = &planetv1.VoidPlayers{Count: uint32(p.Others), Effort: uint32(p.Effort), Tactics: string(p.Tactics), Pattern: string(p.Pattern), Seed: uint32(p.Seed), Scenario: string(p.Scenario)}
	}
	for _, pt := range s.Samples {
		out.Samples = append(out.Samples, &planetv1.VoidSample{ElapsedMs: ms(pt.Elapsed), Area: uint32(pt.Area), Hearts: uint32(pt.Hearts), Effective: uint32(pt.Effective)})
	}
	for _, change := range s.Changes {
		out.Changes = append(out.Changes, &planetv1.VoidChange{ElapsedMs: ms(change.Elapsed), Action: change.Action, Area: uint32(change.Area), Effective: uint32(change.Effective)})
	}
	return out
}
