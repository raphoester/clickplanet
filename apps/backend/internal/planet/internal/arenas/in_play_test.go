package arenas_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestTheArenaOpenAtBootFreezesAsItsOpeningSays(t *testing.T) {
	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second}
	clock := cptime.NewFixedClock(starts.Add(5 * time.Second))
	inPlay := arenas.NewInPlay(clock)

	inPlay.Resume(arenas.Arena{ID: "battle", Opening: opening, Opened: true})

	assert.True(t, bool(inPlay.Freeze()))
	clock.Advance(3 * time.Second)
	assert.False(t, bool(inPlay.Freeze()))
}

func TestAnArenaClosedAtBootIsNotResumed(t *testing.T) {
	clock := cptime.NewFixedClock(starts)
	inPlay := arenas.NewInPlay(clock)

	inPlay.Resume(arenas.Arena{ID: "battle", Opening: arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second}, Opened: true, Closed: true})

	assert.False(t, bool(inPlay.Freeze()))
}

func TestOnlyTheArenaOpenClosesIt(t *testing.T) {
	clock := cptime.NewFixedClock(starts)
	inPlay := arenas.NewInPlay(clock)
	inPlay.Open(arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second})

	inPlay.Close("never-opened")
	assert.True(t, bool(inPlay.Freeze()))

	inPlay.Close("battle")
	assert.False(t, bool(inPlay.Freeze()))
}

func TestAFinishedArenaFreezesUntilItCloses(t *testing.T) {
	clock := cptime.NewFixedClock(starts.Add(time.Hour))
	inPlay := arenas.NewInPlay(clock)
	inPlay.Open(arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second})
	assert.False(t, bool(inPlay.Freeze()))

	inPlay.Finish("another")
	assert.False(t, bool(inPlay.Freeze()), "another arena's finish")

	inPlay.Finish("battle")
	assert.True(t, bool(inPlay.Freeze()))

	inPlay.Close("battle")
	assert.False(t, bool(inPlay.Freeze()))
}

func TestAnArenaFinishedAtBootStaysFrozen(t *testing.T) {
	inPlay := arenas.NewInPlay(cptime.NewFixedClock(starts.Add(time.Hour)))

	inPlay.Resume(arenas.Arena{
		ID: "battle", Opening: arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second},
		Opened: true, Finished: true,
	})

	assert.True(t, bool(inPlay.Freeze()))
}

func TestAnEndMovedWithinTheFreezeFreezesAtOnce(t *testing.T) {
	now := starts.Add(time.Hour)
	inPlay := arenas.NewInPlay(cptime.NewFixedClock(now))
	inPlay.Open(arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second})

	inPlay.Move(arenas.Moving{ID: "battle", EndsAt: now.Add(time.Minute)})
	assert.False(t, bool(inPlay.Freeze()), "a minute away")

	inPlay.Move(arenas.Moving{ID: "another", EndsAt: now})
	assert.False(t, bool(inPlay.Freeze()), "another arena's end")

	inPlay.Move(arenas.Moving{ID: "battle", EndsAt: now.Add(5 * time.Second)})
	assert.True(t, bool(inPlay.Freeze()), "within the freeze")
}

func TestAnEndMovedInThePastFreezesAtOnce(t *testing.T) {
	now := starts.Add(time.Hour)
	inPlay := arenas.NewInPlay(cptime.NewFixedClock(now))
	inPlay.Open(arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second})

	inPlay.Move(arenas.Moving{ID: "battle", EndsAt: now.Add(-time.Minute)})

	assert.True(t, bool(inPlay.Freeze()))
}

func TestAFinishedArenaStaysFrozenWhenItsEndMoves(t *testing.T) {
	now := starts.Add(time.Hour)
	inPlay := arenas.NewInPlay(cptime.NewFixedClock(now))
	inPlay.Open(arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second})
	inPlay.Finish("battle")

	inPlay.Move(arenas.Moving{ID: "battle", EndsAt: now.Add(30 * time.Second)})

	assert.True(t, bool(inPlay.Freeze()))
}
