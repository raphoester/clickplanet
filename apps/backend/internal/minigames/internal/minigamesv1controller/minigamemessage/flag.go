package minigamemessage

import (
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
)

func flagStarted(e live.FlagStarted) *minigamesv1.FlagMatch {
	state := flagState(e.State)
	for i, flag := range e.State.Additional {
		state.Additional[i].Trail = flagPoints(flag.Trail)
	}
	return &minigamesv1.FlagMatch{
		MatchId: e.Match.String(), Board: e.Province.Board, ProvinceId: uint32(e.Province.ID),
		Ground: ground(e.Grid, e.Cells), Teams: teams(e.Teams), Pilots: pilots(e.Pilots),
		Pilot: uint32(max(0, e.Pilot)), Time: e.Time, Heard: e.Heard, Watching: e.Watching,
		Rules: &minigamesv1.FlagRules{
			Speed: e.Rules.Speed, TurnRate: e.Rules.TurnRate, RoundSeconds: e.Rules.RoundSeconds,
			Boost: e.Rules.Boost, Grace: e.Rules.Grace, Spin: e.Rules.Spin, Reach: e.Rules.Reach,
		},
		State: state, Trail: flagPoints(e.State.Trail),
	}
}

func flagTick(e live.FlagTick) *minigamesv1.FlagTick {
	return &minigamesv1.FlagTick{
		Time: e.Time, Ack: e.Ack, State: flagState(e.State), Watchers: uint32(max(0, e.Watchers)),
	}
}

func flagPoint(p flags.Point) *minigamesv1.FlagPoint {
	return &minigamesv1.FlagPoint{X: p.X, Y: p.Y}
}

func flagPoints(points []flags.Point) []*minigamesv1.FlagPoint {
	out := make([]*minigamesv1.FlagPoint, len(points))
	for i, p := range points {
		out[i] = flagPoint(p)
	}
	return out
}

func flagPickup(kind flags.PickupKind) minigamesv1.FlagPickupKind {
	switch kind {
	case flags.GustPickup:
		return minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_GUST
	case flags.ShieldPickup:
		return minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_SHIELD
	case flags.FirePickup:
		return minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_FIRE
	}
	return minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_UNSPECIFIED
}

func flagState(state flags.State) *minigamesv1.FlagState {
	out := &minigamesv1.FlagState{
		Pilots:  make([]*minigamesv1.FlagPilot, len(state.Pilots)),
		Carrier: int32(state.Carrier), Hook: flagPoint(state.Hook), SafeUntil: state.SafeUntil,
		Streak: uint32(state.Streak), Scores: make([]*minigamesv1.FlagScore, len(state.Scores)),
		HalfWidth: state.HalfWidth, TrailCount: uint32(state.TrailCount),
		Shields: flagPoints(state.Shields), Shots: make([]*minigamesv1.FlagShot, len(state.Shots)),
	}
	if state.Gust != nil {
		out.Gust = flagPoint(*state.Gust)
	}
	for _, flag := range state.Additional {
		objective := &minigamesv1.FlagObjective{
			Carrier: int32(flag.Carrier), Hook: flagPoint(flag.Hook), SafeUntil: flag.SafeUntil,
			Streak: uint32(flag.Streak), HalfWidth: flag.HalfWidth, TrailCount: uint32(flag.TrailCount),
		}
		if flag.Gust != nil {
			objective.Gust = flagPoint(*flag.Gust)
		}
		out.Additional = append(out.Additional, objective)
	}
	if state.Volley != nil {
		out.Volley = flagPoint(*state.Volley)
	}
	for i, shot := range state.Shots {
		out.Shots[i] = &minigamesv1.FlagShot{
			X: shot.X, Y: shot.Y, Heading: shot.Heading, Owner: uint32(shot.Owner), Until: shot.Until,
		}
	}
	for i, p := range state.Pilots {
		out.Pilots[i] = &minigamesv1.FlagPilot{
			X: p.X, Y: p.Y, Heading: p.Heading, Want: p.Want, Boosted: p.Boosted, SpinUntil: p.SpinUntil,
			Interceptions: uint32(p.Interceptions), Steals: uint32(p.Steals), Side: int32(p.Side),
			ShieldUntil: p.ShieldUntil, FireUntil: p.FireUntil, GustUntil: p.GustUntil,
			GustCharges: p.GustCharges, ShieldCharges: p.ShieldCharges, FireCharges: p.FireCharges,
			PickupTick: uint32(p.PickupTick), PickupKind: flagPickup(p.PickupKind),
		}
		if i == state.Carrier {
			out.GustUntil = p.GustUntil
		}
	}
	for i, s := range state.Scores {
		out.Scores[i] = &minigamesv1.FlagScore{
			Ticks: uint32(s.Ticks), Best: uint32(s.Best), Interceptions: uint32(s.Interceptions),
		}
	}
	return out
}
