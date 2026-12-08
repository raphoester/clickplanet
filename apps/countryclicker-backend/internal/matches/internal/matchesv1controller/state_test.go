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

func TestAPlacementIsToldWithTheTilesShieldsAndTheSeatsCharges(t *testing.T) {
	placed := placedEvent(match.Placement{
		Tile: 42, Seat: 1, Version: 7, Shields: 3, Charges: match.Charges{Shields: 4, Bombs: 1},
	}).GetShieldPlaced()

	assert.Equal(t, uint32(42), placed.GetTile())
	assert.Equal(t, uint32(1), placed.GetSeat())
	assert.Equal(t, uint64(7), placed.GetVersion())
	assert.Equal(t, uint32(3), placed.GetShields())
	assert.Equal(t, uint32(4), placed.GetCharges().GetShields())
	assert.Equal(t, uint32(1), placed.GetCharges().GetBombs())
}
