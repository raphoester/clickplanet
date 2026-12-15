package minigamemessage

import (
	"google.golang.org/protobuf/proto"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

func Event(event live.Event) *minigamesv1.MinigameEvent {
	switch e := event.(type) {
	case live.Practice:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_Practice{Practice: practice(e)}}
	case live.MatchStarted:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_PlaneMatch{PlaneMatch: started(e)}}
	case live.MatchTick:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_PlaneTick{PlaneTick: tick(e)}}
	case live.LoopStarted:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_LoopMatch{LoopMatch: loopStarted(e)}}
	case live.LoopTick:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_LoopTick{LoopTick: loopTick(e)}}
	case live.FlagStarted:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_FlagMatch{FlagMatch: flagStarted(e)}}
	case live.FlagTick:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_FlagTick{FlagTick: flagTick(e)}}
	case live.MatchOver:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_MatchOver{MatchOver: over(e)}}
	case live.MatchCalledOff:
		return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_MatchCalledOff{
			MatchCalledOff: &minigamesv1.MatchCalledOff{MatchId: e.Match.String()},
		}}
	}
	return nil
}

// The event rides in the message's unknown fields: its own fields read empty, and the JSON codec drops it.
func Shared(frame *live.Frame) *minigamesv1.MinigameEvent {
	out, _ := frame.Encoded(func(event live.Event) any {
		full := Event(event)
		wire, err := proto.Marshal(full)
		if err != nil {
			return full
		}
		raw := &minigamesv1.MinigameEvent{}
		raw.ProtoReflect().SetUnknown(wire)
		return raw
	}).(*minigamesv1.MinigameEvent)
	return out
}

func Heartbeat() *minigamesv1.MinigameEvent {
	return &minigamesv1.MinigameEvent{Event: &minigamesv1.MinigameEvent_Heartbeat{Heartbeat: &minigamesv1.Heartbeat{}}}
}

func practice(e live.Practice) *minigamesv1.Practice {
	out := &minigamesv1.Practice{Open: e.Open, Seated: e.Seated, Game: gameOf(e.Kind)}
	for _, seat := range e.Seats {
		out.Seats = append(out.Seats, &minigamesv1.PracticeSeat{AccountId: seat.Account.String(), CountryId: string(seat.Country)})
	}
	if e.StartsAt != nil {
		at := e.StartsAt.UnixMilli()
		out.StartsAtUnixMs = &at
	}
	return out
}

func started(e live.MatchStarted) *minigamesv1.PlaneMatch {
	out := &minigamesv1.PlaneMatch{
		MatchId: e.Match.String(), Board: e.Province.Board, ProvinceId: uint32(e.Province.ID),
		Ground: ground(e.Grid, e.Cells), Teams: teams(e.Teams), Pilots: pilots(e.Pilots),
		Plane: uint32(max(0, e.Plane)), //nolint:gosec // a seat's index.
		Rules: &minigamesv1.PlaneRules{
			Speed: e.Rules.Speed, TurnRate: e.Rules.TurnRate, BombRadius: e.Rules.BombRadius, Bombs: uint32(e.Rules.Bombs), //nolint:gosec // a few bombs.
			Reload: e.Rules.Reload, RoundSeconds: e.Rules.RoundSeconds,
			LoopRecharge: e.Rules.LoopRecharge, Knockout: e.Rules.Knockout, Shield: e.Rules.Shield,
		},
		Owners:   make([]uint32, len(e.Owners)),
		Time:     e.Time,
		Heard:    e.Heard,
		Watching: e.Watching,
	}
	for k, owner := range e.Owners {
		out.Owners[k] = uint32(owner)
	}
	for _, fort := range e.Forts {
		out.Forts = append(out.Forts, &minigamesv1.PlaneFort{Tile: uint32(fort.Tile), Capital: fort.Capital, Home: uint32(fort.Home)}) //nolint:gosec // indices.
	}
	for _, pad := range e.Pads {
		out.Pads = append(out.Pads, &minigamesv1.PlanePad{X: float32(pad.X), Y: float32(pad.Y)})
	}
	return out
}

func tick(e live.MatchTick) *minigamesv1.PlaneTick {
	out := &minigamesv1.PlaneTick{
		Time: e.Time, Ack: e.Ack, Planes: make([]*minigamesv1.PlaneState, len(e.Planes)),
		Watchers: uint32(max(0, e.Watchers)), //nolint:gosec // a count capped by the module's config.
	}
	for k, p := range e.Planes {
		out.Planes[k] = plane(p)
	}
	for _, event := range e.Events {
		out.Events = append(out.Events, planeEvent(event))
	}
	return out
}

func plane(p planes.Plane) *minigamesv1.PlaneState {
	out := &minigamesv1.PlaneState{
		X: float32(p.X), Y: float32(p.Y), Heading: float32(p.Heading), Want: float32(p.Want), Turn: float32(p.Turn),
		Clock: float32(p.Clock), Alive: p.Alive, Hp: float32(p.HP), Bombs: uint32(p.Bombs), Reload: float32(p.Reload), //nolint:gosec // a few bombs.
		LoopAt: float32(p.LoopAt), LoopFrom: float32(p.LoopFrom), LoopTo: float32(p.LoopTo),
		LoopReadyAt: float32(p.LoopReadyAt), BoostUntil: float32(p.BoostUntil), ShieldUntil: float32(p.ShieldUntil),
		RespawnAt: float32(p.RespawnAt), DownAt: float32(p.DownAt), ComebackX: float32(p.ComebackX),
		ComebackY: float32(p.ComebackY), Kills: uint32(p.Kills), Deaths: uint32(p.Deaths), Repairing: p.Repairing, //nolint:gosec // counts.
		Cmd: p.Cmd, GunAt: float32(p.GunAt), PadReady: make([]float32, len(p.PadReady)),
	}
	for k, at := range p.PadReady {
		out.PadReady[k] = float32(at)
	}
	return out
}

func by(plane int) *uint32 {
	if plane < 0 {
		return nil
	}
	out := uint32(plane) //nolint:gosec // a seat's index.
	return &out
}

func planeEvent(event planes.Event) *minigamesv1.PlaneEvent {
	switch e := event.(type) {
	case planes.Shot:
		return &minigamesv1.PlaneEvent{Event: &minigamesv1.PlaneEvent_Shot{Shot: &minigamesv1.PlaneShot{
			Plane: uint32(e.Plane), Cmd: e.Cmd, X: float32(e.X), Y: float32(e.Y), Vx: float32(e.VX), Vy: float32(e.VY), //nolint:gosec // a seat's index.
			Target: uint32(e.Target), At: float32(e.At), //nolint:gosec // a seat's index.
		}}}
	case planes.Hit:
		hit := &minigamesv1.PlaneHit{Plane: uint32(e.Plane), By: by(e.By), Hp: float32(e.HP), At: float32(e.At)} //nolint:gosec // a seat's index.
		if e.Bullet >= 0 {
			bullet := uint32(e.Bullet) //nolint:gosec // a command's seq.
			hit.Bullet = &bullet
		}
		return &minigamesv1.PlaneEvent{Event: &minigamesv1.PlaneEvent_Hit{Hit: hit}}
	case planes.Kill:
		return &minigamesv1.PlaneEvent{Event: &minigamesv1.PlaneEvent_Kill{Kill: &minigamesv1.PlaneKill{
			Plane: uint32(e.Plane), By: by(e.By), At: float32(e.At), ComebackX: float32(e.ComebackX), //nolint:gosec // a seat's index.
			ComebackY: float32(e.ComebackY), RespawnAt: float32(e.RespawnAt),
		}}}
	case planes.Drop:
		return &minigamesv1.PlaneEvent{Event: &minigamesv1.PlaneEvent_Drop{Drop: &minigamesv1.PlaneDrop{
			Plane: uint32(e.Plane), Cmd: e.Cmd, X0: float32(e.X0), Y0: float32(e.Y0), X: float32(e.X), Y: float32(e.Y), //nolint:gosec // a seat's index.
			At: float32(e.At), Lands: float32(e.Lands),
		}}}
	case planes.Landing:
		tiles := make([]uint32, len(e.Tiles))
		for k, tile := range e.Tiles {
			tiles[k] = uint32(tile) //nolint:gosec // a tile's index.
		}
		return &minigamesv1.PlaneEvent{Event: &minigamesv1.PlaneEvent_Landing{Landing: &minigamesv1.PlaneLanding{
			Plane: uint32(e.Plane), Cmd: e.Cmd, X: float32(e.X), Y: float32(e.Y), Team: uint32(e.Faction), //nolint:gosec // indices.
			At: float32(e.At), Tiles: tiles,
		}}}
	case planes.Shell:
		return &minigamesv1.PlaneEvent{Event: &minigamesv1.PlaneEvent_Shell{Shell: &minigamesv1.PlaneShell{
			X0: float32(e.X0), Y0: float32(e.Y0), X: float32(e.X), Y: float32(e.Y), At: float32(e.At),
			Bursts: float32(e.Bursts), Team: uint32(e.Faction), Target: uint32(e.Target), //nolint:gosec // indices.
		}}}
	}
	return nil
}

func over(e live.MatchOver) *minigamesv1.MatchOver {
	out := &minigamesv1.MatchOver{MatchId: e.Match.String(), Standings: Standings(e.Ranking)}
	for i, standing := range e.Ranking {
		for _, point := range e.FlagTrails[standing.Country] {
			out.Standings[i].FlagTrail = append(out.Standings[i].FlagTrail, flagPoint(point))
		}
	}
	return out
}

func Standings(ranking minigame.Ranking) []*minigamesv1.Standing {
	out := make([]*minigamesv1.Standing, 0, len(ranking))
	for _, standing := range ranking {
		out = append(out, &minigamesv1.Standing{
			CountryId: string(standing.Country), Tiles: uint32(standing.Tiles), Kills: uint32(standing.Kills), //nolint:gosec // counts.
			Deaths: uint32(standing.Deaths), //nolint:gosec // counts.
		})
	}
	return out
}

func gameOf(kind records.Kind) minigamesv1.Game {
	switch kind {
	case records.Loops:
		return minigamesv1.Game_GAME_LOOP
	case records.Flags:
		return minigamesv1.Game_GAME_FLAG
	}
	return minigamesv1.Game_GAME_PLANE
}

func ground(grid planes.Grid, cells []int32) *minigamesv1.PlaneGround {
	out := &minigamesv1.PlaneGround{
		CentreX: grid.Centre.X, CentreY: grid.Centre.Y, CentreZ: grid.Centre.Z, Unit: grid.Unit,
		Cols: uint32(grid.Cols), Rows: uint32(grid.Rows), X0: grid.X0, Y0: grid.Y0,
		Cells: make([]uint32, len(cells)),
	}
	for i, cell := range cells {
		out.Cells[i] = uint32(cell)
	}
	return out
}

func teams(countries []minigame.Country) []*minigamesv1.PlaneTeam {
	out := make([]*minigamesv1.PlaneTeam, len(countries))
	for i, country := range countries {
		out[i] = &minigamesv1.PlaneTeam{CountryId: string(country)}
	}
	return out
}

func pilots(seats []live.Pilot) []*minigamesv1.PlanePilot {
	out := make([]*minigamesv1.PlanePilot, len(seats))
	for i, pilot := range seats {
		out[i] = &minigamesv1.PlanePilot{AccountId: pilot.Account.String(), Team: uint32(pilot.Team)}
	}
	return out
}
