package matchesv1controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func TestEveryListenerSeesWhichSeatOwnsTheRoom(t *testing.T) {
	state := rooms.State{
		Snapshot: match.Snapshot{Seats: []match.SeatView{
			{Index: 0, Name: "Ada", Guest: "g1"},
			{Index: 1, Name: "Bob", Guest: "g2"},
			{Index: 2, Name: "Bot 3", Bot: true},
		}},
		Owner: "g2",
	}

	seats := stateEvent(state, "g1").GetState().GetSeats()

	require.Len(t, seats, 3)
	assert.False(t, seats[0].GetOwner())
	assert.True(t, seats[1].GetOwner())
	assert.False(t, seats[2].GetOwner())
	assert.False(t, stateEvent(state, "g1").GetState().GetOwner(), "the caller is not the owner")
}
