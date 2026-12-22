package lab

import (
	"slices"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
)

// A frame adds the simulated click budget and local statistics to Planet's
// read model. Drawing never changes the map or the player's score.
type Frame struct {
	organism.View
	Ticks        int
	Tokens       float64
	Started      int
	Players, You Counts
	Occupied     map[string]int
	Hits         []Hit
}

func (m *Match) Frame() Frame {
	return Frame{
		View: m.Void.View(), Ticks: m.Ticks, Tokens: m.Tokens, Started: m.Started,
		Players: m.Players, You: m.You, Occupied: m.Occupied(), Hits: slices.Clone(m.Hits),
	}
}
