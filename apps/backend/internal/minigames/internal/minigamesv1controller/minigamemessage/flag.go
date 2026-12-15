package minigamemessage

import (
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
)

func flagStarted(e live.FlagStarted) *minigamesv1.FlagMatch {
	out := &minigamesv1.FlagMatch{
		MatchId: e.Match.String(), Board: e.Province.Board, ProvinceId: uint32(e.Province.ID),
		Ground: ground(e.Grid, e.Cells), Teams: teams(e.Teams), Pilots: pilots(e.Pilots),
		Pilot: uint32(max(0, e.Pilot)), Time: e.Time, Heard: e.Heard, Watching: e.Watching,
		Rules: &minigamesv1.FlagRules{
			Speed: e.Rules.Speed, TurnRate: e.Rules.TurnRate, RoundSeconds: e.Rules.RoundSeconds,
			Boost: e.Rules.Boost, Grace: e.Rules.Grace, Spin: e.Rules.Spin, Reach: e.Rules.Reach,
		},
		State: flagState(e.State), Trail: make([]*minigamesv1.FlagPoint, len(e.Trail)),
	}
	for i, point := range e.Trail {
		out.Trail[i] = flagPoint(point)
	}
	return out
}

func flagTick(e live.FlagTick) *minigamesv1.FlagTick {
	return &minigamesv1.FlagTick{
		Time: e.Time, Ack: e.Ack, State: flagState(e.State), Watchers: uint32(max(0, e.Watchers)),
	}
}

func flagPoint(p flags.Point) *minigamesv1.FlagPoint {
	return &minigamesv1.FlagPoint{X: p.X, Y: p.Y}
}

func flagState(state flags.State) *minigamesv1.FlagState {
	out := &minigamesv1.FlagState{
		Pilots:  make([]*minigamesv1.FlagPilot, len(state.Pilots)),
		Carrier: int32(state.Carrier), Hook: flagPoint(state.Hook), SafeUntil: state.SafeUntil,
		Streak: uint32(state.Streak), Scores: make([]*minigamesv1.FlagScore, len(state.Scores)),
		HalfWidth: state.HalfWidth, TrailCount: uint32(state.TrailCount),
	}
	for i, p := range state.Pilots {
		out.Pilots[i] = &minigamesv1.FlagPilot{
			X: p.X, Y: p.Y, Heading: p.Heading, Want: p.Want, Boosted: p.Boosted, SpinUntil: p.SpinUntil,
			Interceptions: uint32(p.Interceptions), Steals: uint32(p.Steals), Side: int32(p.Side),
		}
	}
	for i, s := range state.Scores {
		out.Scores[i] = &minigamesv1.FlagScore{
			Ticks: uint32(s.Ticks), Best: uint32(s.Best), Interceptions: uint32(s.Interceptions),
		}
	}
	return out
}
