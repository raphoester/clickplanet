package loopmatches

import "github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"

type kind struct{}

func (kind) Seq(command loops.Command) uint32 { return command.Seq }

func (kind) Fill(previous loops.Command, seq uint32) (loops.Command, bool) {
	return loops.Command{Seq: seq, Want: previous.Want}, true
}

func (kind) Drop([]loops.Command) int { return 0 }
