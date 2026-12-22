package trial

import (
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Track the direct route separately from British occupation. A defence
// that breaks every original link can still lose to a second passage,
// a successful repair or a heart born on the island.
type channel struct {
	pairs                             *cpcolls.Set[[2]uint32]
	landings, links30                 int
	british6, british30, britishFinal int
	firstGap                          time.Duration
	reconnected                       bool
}

func observeDeparture(m *lab.Match) *channel {
	c := &channel{pairs: cpcolls.NewSet[[2]uint32]()}
	for _, l := range m.Void.Filaments() {
		c.pairs.Add([2]uint32{l.From, l.To}, [2]uint32{l.To, l.From})
	}
	return c
}

func (c *channel) observe(m *lab.Match) {
	elapsed := time.Duration(m.Ticks) * lab.Tick
	const crossing = organism.TravelBeats * organism.Period
	if elapsed < crossing {
		return
	}
	connected := 0
	for _, l := range m.Void.Filaments() {
		if l.Remaining == 0 && c.pairs.Contains([2]uint32{l.From, l.To}) {
			connected++
		}
	}
	if elapsed == crossing {
		c.landings, c.british6 = connected, m.Occupied()["gb"]
	}
	if elapsed == 30*time.Second {
		c.links30, c.british30 = connected, m.Occupied()["gb"]
	}
	if connected == 0 && c.firstGap == 0 {
		c.firstGap = elapsed
	} else if c.firstGap != 0 && connected > 0 {
		c.reconnected = true
	}
}
