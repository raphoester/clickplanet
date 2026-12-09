package matchesv1controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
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

func TestARefillIsToldWithTheSeatsCharges(t *testing.T) {
	used := refilledEvent(match.Refilling{Seat: 2, Charges: match.Charges{Refills: 1, Shields: 3}}).GetRefillUsed()

	assert.Equal(t, uint32(2), used.GetSeat())
	assert.Equal(t, uint32(1), used.GetCharges().GetRefills())
	assert.Equal(t, uint32(3), used.GetCharges().GetShields())
}

func TestALootedRefillIsToldAsARefill(t *testing.T) {
	looted := lootEvent(match.Loot{Seat: 1, Tile: 9, Kind: match.Refill, Gained: 1, Charges: match.Charges{Refills: 1}})

	assert.Equal(t, matchesv1.ChargeKind_CHARGE_KIND_REFILL, looted.GetBoxLooted().GetKind())
	assert.Equal(t, uint32(1), looted.GetBoxLooted().GetCharges().GetRefills())
	assert.Equal(t, uint32(1), lootRulesOf(rules.TheLoot()).GetHeld().GetRefills())
}

func TestAStateTellsTheCallersBudgetWhileTheMatchPlays(t *testing.T) {
	seats := []match.SeatView{
		{Index: 0, Name: "Ada", Guest: "g1", Clicks: cpratelimit.State{Tokens: 12, Capacity: 45, PerSecond: 1}},
		{Index: 1, Name: "Bob", Guest: "g2", Clicks: cpratelimit.State{Tokens: 3, Capacity: 45, PerSecond: 1}},
	}
	playing := rooms.State{Snapshot: match.Snapshot{Phase: match.Playing, Seats: seats, EnemyCost: 2}}
	waiting := rooms.State{Snapshot: match.Snapshot{Phase: match.Countdown, Seats: seats, EnemyCost: 2}}

	told := stateEvent(playing, "g2").GetState()

	assert.InDelta(t, 3, told.GetBudget().GetTokens(), 1e-9)
	assert.Equal(t, uint32(45), told.GetBudget().GetCapacity())
	assert.InDelta(t, 1, told.GetBudget().GetRefillPerSecond(), 1e-9)
	assert.InDelta(t, 2, told.GetEnemyClickCost(), 1e-9)
	assert.Nil(t, stateEvent(playing, "nobody").GetState().GetBudget())
	assert.Nil(t, stateEvent(waiting, "g2").GetState().GetBudget())
}
