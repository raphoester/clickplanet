package voidmessage

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
)

func Front(s rehearsal.PlayerView) *voidv1.VoidFront {
	out := &voidv1.VoidFront{
		Board: s.Board, Version: s.Version, Ticks: uint32(s.Ticks), Phase: s.Phase, Paused: s.Paused, Contained: s.Contained,
		EruptionLeft: uint32(s.Remaining), Response: string(s.Response), ResponseLeft: uint32(s.Hold),
		Spore: s.Spore, SporeInBeats: uint32(s.SporeIn), CounterattackBeats: uint32(s.Counter),
		BalanceTenths: uint32(s.Balance), Strikes: uint32(s.You.Strikes), Saved: uint32(s.You.Saved), Killed: uint32(s.You.Kills),
		Cells: make([]*voidv1.VoidCell, len(s.Tissue.Cells)),
	}
	for i, c := range s.Tissue.Cells {
		out.Cells[i] = &voidv1.VoidCell{
			TileId: c.ID, Born: uint32(c.Born), Hp: uint32(c.HP), EnergyCapacity: uint32(c.Capacity), Core: c.Core, Source: c.Source,
			Gestation: uint32(c.Gestation), Dying: uint32(c.Dying), Open: c.Open, Contracting: c.Contracting,
		}
	}
	for _, h := range s.Tissue.Hearts {
		out.Hearts = append(out.Hearts, &voidv1.VoidHeart{
			TileId: h.ID, Energy: uint32(h.Energy), Capacity: uint32(h.Max), Mature: h.Mature,
			Level: uint32(h.Level), LevelProgress: uint32(h.LevelProgress), NextLevelTiles: uint32(h.NextLevelTiles),
		})
	}
	for _, l := range s.Tissue.Filaments {
		out.Filaments = append(out.Filaments, &voidv1.VoidFilament{FromTile: l.From, ToTile: l.To, Remaining: uint32(l.Remaining)})
	}
	for _, tr := range s.Tissue.Transfers {
		out.Transfers = append(out.Transfers, &voidv1.VoidTransfer{Path: tr.Path, Energy: uint32(tr.Energy)})
	}
	return out
}

func Refusal(err error) error {
	switch {
	case errors.Is(err, rehearsal.ErrSession):
		return connect.NewError(connect.CodeUnauthenticated, rehearsal.ErrSession)
	case errors.Is(err, rehearsal.ErrClosed):
		return connect.NewError(connect.CodeNotFound, rehearsal.ErrClosed)
	case errors.Is(err, rehearsal.ErrFull):
		return connect.NewError(connect.CodeResourceExhausted, rehearsal.ErrFull)
	default:
		return fmt.Errorf("practice: %w", err)
	}
}
