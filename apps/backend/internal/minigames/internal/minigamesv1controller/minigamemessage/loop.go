package minigamemessage

import (
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
)

func loopStarted(e live.LoopStarted) *minigamesv1.LoopMatch {
	out := &minigamesv1.LoopMatch{
		MatchId: e.Match.String(), Board: e.Province.Board, ProvinceId: uint32(e.Province.ID),
		Ground: &minigamesv1.PlaneGround{
			CentreX: e.Grid.Centre.X, CentreY: e.Grid.Centre.Y, CentreZ: e.Grid.Centre.Z, Unit: e.Grid.Unit,
			Cols: uint32(e.Grid.Cols), Rows: uint32(e.Grid.Rows), X0: e.Grid.X0, Y0: e.Grid.Y0, //nolint:gosec // a grid's size.
			Cells: make([]uint32, len(e.Cells)),
		},
		Pilot: uint32(max(0, e.Pilot)), //nolint:gosec // a seat's index.
		Rules: &minigamesv1.LoopRules{
			Speed: e.Rules.Speed, TurnPerSpeed: e.Rules.TurnPerSpeed, RoundSeconds: e.Rules.RoundSeconds,
			RespawnSeconds: e.Rules.RespawnSeconds, SelfGrace: uint32(max(0, e.Rules.SelfGrace)), //nolint:gosec // a few tiles.
		},
		Owners:   make([]uint32, len(e.Owners)),
		Time:     e.Time,
		Heard:    e.Heard,
		Watching: e.Watching,
	}
	for k, cell := range e.Cells {
		out.Ground.Cells[k] = uint32(cell) //nolint:gosec // a cell index is never below 0.
	}
	for _, team := range e.Teams {
		out.Teams = append(out.Teams, &minigamesv1.PlaneTeam{CountryId: string(team)})
	}
	for _, pilot := range e.Pilots {
		out.Pilots = append(out.Pilots, &minigamesv1.PlanePilot{AccountId: pilot.Account.String(), Team: uint32(pilot.Team)}) //nolint:gosec // a team's index.
	}
	for k, owner := range e.Owners {
		out.Owners[k] = uint32(owner)
	}
	for _, home := range e.Homes {
		out.Homes = append(out.Homes, &minigamesv1.LoopHome{X: home.X, Y: home.Y, Radius: home.Radius, Tile: uint32(home.Tile)}) //nolint:gosec // a tile's index.
	}
	for _, trail := range e.Trails {
		out.Trails = append(out.Trails, &minigamesv1.LoopTrail{Tiles: tiles(trail)})
	}
	return out
}

func loopTick(e live.LoopTick) *minigamesv1.LoopTick {
	out := &minigamesv1.LoopTick{
		Time: e.Time, Ack: e.Ack, Pilots: make([]*minigamesv1.LoopPilotState, len(e.Pilots)),
		Watchers: uint32(max(0, e.Watchers)), //nolint:gosec // a count capped by the module's config.
	}
	for k, p := range e.Pilots {
		out.Pilots[k] = &minigamesv1.LoopPilotState{
			X: p.X, Y: p.Y, Heading: p.Heading, Want: p.Want, Alive: p.Alive, RespawnAt: p.RespawnAt,
			Tile: uint32(max(0, p.Tile)), Kills: uint32(p.Kills), Deaths: uint32(p.Deaths), Cmd: p.Cmd, Side: int32(p.Side), //nolint:gosec // counts and indices.
		}
		if k < len(e.Laid) {
			out.Pilots[k].Trail = tiles(e.Laid[k])
		}
	}
	for _, event := range e.Events {
		out.Events = append(out.Events, loopEvent(event))
	}
	return out
}

func loopEvent(event loops.Event) *minigamesv1.LoopEvent {
	switch e := event.(type) {
	case loops.Capture:
		return &minigamesv1.LoopEvent{Event: &minigamesv1.LoopEvent_Capture{Capture: &minigamesv1.LoopCapture{
			Pilot: uint32(e.Pilot), Team: uint32(e.Team), X: e.X, Y: e.Y, At: e.At, Tiles: tiles(e.Tiles), //nolint:gosec // indices.
			Stolen: uint32(e.Stolen), //nolint:gosec // a count.
		}}}
	case loops.Cut:
		return &minigamesv1.LoopEvent{Event: &minigamesv1.LoopEvent_Cut{Cut: &minigamesv1.LoopCut{
			Pilot: uint32(e.Pilot), By: uint32(e.By), X: e.X, Y: e.Y, At: e.At, RespawnAt: e.RespawnAt, //nolint:gosec // indices.
			Lost: tiles(e.Lost),
		}}}
	case loops.Respawn:
		return &minigamesv1.LoopEvent{Event: &minigamesv1.LoopEvent_Respawn{Respawn: &minigamesv1.LoopRespawn{
			Pilot: uint32(e.Pilot), X: e.X, Y: e.Y, Heading: e.Heading, At: e.At, Tiles: tiles(e.Tiles), //nolint:gosec // an index.
		}}}
	}
	return nil
}

func tiles(of []int) []uint32 {
	out := make([]uint32, len(of))
	for k, tile := range of {
		out[k] = uint32(tile) //nolint:gosec // a tile's index.
	}
	return out
}
