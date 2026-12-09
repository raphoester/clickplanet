package prom_rooms_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/prom_rooms"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpprom"
)

type fakeRooms struct {
	rooms.Executor

	err error
}

func (f *fakeRooms) Click(match.ID, string, ground.Tile, match.Use) (match.Budget, error) {
	return match.Budget{Capacity: 45}, f.err
}

func TestEachClickIsCountedByItsOutcome(t *testing.T) {
	registry := cpprom.NewRegistry()
	inner := &fakeRooms{}
	d := prom_rooms.New(inner, registry)

	budget, err := d.Click(match.ID{}, "guest-1", 1, match.Use{})
	require.NoError(t, err)
	assert.Equal(t, 45, budget.Capacity)
	inner.err = match.ErrThrottled
	for range 2 {
		_, err = d.Click(match.ID{}, "guest-1", 1, match.Use{})
		require.ErrorIs(t, err, match.ErrThrottled)
	}
	inner.err = match.ErrOutOfReach
	for range 3 {
		_, err = d.Click(match.ID{}, "guest-1", 1, match.Use{})
		require.ErrorIs(t, err, match.ErrOutOfReach)
	}

	for outcome, want := range map[string]float64{"accepted": 1, "throttled": 2, "refused": 3} {
		got, found := cpprom.Read(registry, "clicks_total", map[string]string{"outcome": outcome})
		require.True(t, found, outcome)
		assert.InDelta(t, want, got, 0, outcome)
	}
}
