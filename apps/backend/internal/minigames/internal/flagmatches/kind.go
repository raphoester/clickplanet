package flagmatches

import "github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"

type kind struct{}

func (kind) Seq(command flags.Command) uint32 { return command.Seq }

func (kind) Fill(previous flags.Command, seq uint32) (flags.Command, bool) {
	return flags.Command{Seq: seq, Want: previous.Want, Activate: flags.NoPickup}, true
}

func (kind) Drop(queue []flags.Command) int {
	var kept [flags.FirePickup + 1]bool
	for i, old := range queue {
		if old.Activate == flags.NoPickup || kept[old.Activate] {
			return i
		}
		kept[old.Activate] = true
	}
	return 0
}
