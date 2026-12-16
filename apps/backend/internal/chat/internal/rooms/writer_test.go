package rooms_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
)

func TestOnlyANewerVersionChangesAWriter(t *testing.T) {
	allowed, changed := rooms.Writer{}.Allow(2)
	assert.True(t, changed)
	assert.Equal(t, rooms.Writer{Version: 2, Writes: true}, allowed)

	_, changed = allowed.Allow(2)
	assert.False(t, changed, "the same fact twice")
	_, changed = allowed.Stop(1, false)
	assert.False(t, changed, "an older fact")

	stopped, changed := allowed.Stop(3, false)
	assert.True(t, changed)
	assert.False(t, stopped.Writes)
	again, changed := stopped.Allow(4)
	assert.True(t, changed, "a player who left joins again")
	assert.True(t, again.Writes)
}

func TestAKickHeardBeforeTheJoinStillKeepsThePlayerOut(t *testing.T) {
	kicked, changed := rooms.Writer{}.Stop(3, true)
	assert.True(t, changed)

	joined, changed := kicked.Allow(2)
	assert.False(t, changed)
	assert.False(t, joined.Writes)
	_, changed = kicked.Allow(9)
	assert.False(t, changed, "a kick is final")
}
