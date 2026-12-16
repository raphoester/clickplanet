package planematches

import "github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"

type kind struct{}

func (kind) Seq(command planes.Command) uint32 { return command.Seq }

func (kind) Fill(previous planes.Command, seq uint32) (planes.Command, bool) {
	return planes.Command{Seq: seq, View: previous.View}, true
}

func (kind) Drop([]planes.Command) int { return 0 }
