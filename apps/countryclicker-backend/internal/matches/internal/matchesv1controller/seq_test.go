package matchesv1controller

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func TestEveryKindOfEventCarriesTheRoomsCount(t *testing.T) {
	for name, change := range map[string]rooms.Event{
		"state":     {State: &rooms.State{}},
		"take":      {Take: &match.Take{}},
		"claim":     {Claim: &match.Claim{}},
		"blast":     {Blast: &match.Blast{}},
		"knock-out": {KnockOut: &match.KnockOut{}},
		"loot":      {Loot: &match.Loot{}},
		"dropped":   {Dropped: &match.Dropped{}},
		"placement": {Placement: &match.Placement{}},
		"refill":    {Refill: &match.Refilling{}},
		"end":       {End: &match.Result{}},
	} {
		change.Seq = 41
		event := eventOf(change, "g1")
		require.NotNil(t, event.GetEvent(), name)
		assert.Equal(t, uint64(41), event.GetSeq(), name)
	}
}

func TestAnEventThatChangesNoTileKeepsTheMapsVersion(t *testing.T) {
	assert.Equal(t, uint64(7), versionAfter(rooms.Event{Loot: &match.Loot{}}, 7))
	assert.Equal(t, uint64(7), versionAfter(rooms.Event{Refill: &match.Refilling{}}, 7))
	assert.Equal(t, uint64(8), versionAfter(rooms.Event{Take: &match.Take{Version: 8}}, 7))
}

func TestAHeartbeatCarriesTheVersionTheCountAndTheTimeLeft(t *testing.T) {
	event := heartbeatEvent(7, 41, rooms.Clock{Runs: true, Left: 90 * time.Second})

	assert.Equal(t, uint64(41), event.GetSeq())
	assert.Equal(t, uint64(7), event.GetHeartbeat().GetVersion())
	assert.Equal(t, 90*time.Second, event.GetHeartbeat().GetTimeLeft().AsDuration())
	assert.Nil(t, heartbeatEvent(7, 41, rooms.Clock{}).GetHeartbeat().GetTimeLeft())
}

func TestAStateTellsTheTimeLeftByTheServersClock(t *testing.T) {
	running := stateEvent(rooms.State{Clock: rooms.Clock{Runs: true, Left: 42 * time.Second}}, "g1").GetState()
	held := stateEvent(rooms.State{}, "g1").GetState()

	assert.Equal(t, 42*time.Second, running.GetTimeLeft().AsDuration())
	assert.Nil(t, held.GetTimeLeft())
	assert.IsType(t, &matchesv1.MatchState{}, running)
}
