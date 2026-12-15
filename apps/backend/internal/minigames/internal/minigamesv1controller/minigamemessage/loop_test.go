package minigamemessage

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
)

func TestAPilotFollowingAWallSendsItsSide(t *testing.T) {
	message := Event(live.LoopTick{Pilots: []loops.Pilot{{Alive: true, Side: -1}, {Alive: true, Side: 1}, {Alive: true}}})

	pilots := message.GetLoopTick().GetPilots()
	assert.Equal(t, []int32{-1, 1, 0}, []int32{pilots[0].GetSide(), pilots[1].GetSide(), pilots[2].GetSide()})
}
