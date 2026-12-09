package matchesv1controller

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

func detailsOf(t *testing.T, err error) []any {
	t.Helper()
	var refused *connect.Error
	require.ErrorAs(t, err, &refused)
	assert.Equal(t, connect.CodeFailedPrecondition, refused.Code())
	details := make([]any, 0, len(refused.Details()))
	for _, detail := range refused.Details() {
		value, err := detail.Value()
		require.NoError(t, err)
		details = append(details, value)
	}
	return details
}

func TestAClickRefusalSaysWhetherTheTileIsHeldOrOutOfReach(t *testing.T) {
	held := detailsOf(t, refusal(match.ErrHeld))
	far := detailsOf(t, refusal(match.ErrOutOfReach))
	late := detailsOf(t, refusal(match.ErrNotPlaying))

	require.Len(t, held, 1)
	assert.IsType(t, &matchesv1.HeldRefusal{}, held[0])
	require.Len(t, far, 1)
	assert.IsType(t, &matchesv1.ReachRefusal{}, far[0])
	assert.Empty(t, late)
}

func TestAFullRoomIsToldApartFromARateLimit(t *testing.T) {
	for _, full := range []error{rooms.ErrFull, match.ErrFlagFull} {
		var refused *connect.Error
		require.ErrorAs(t, refusal(full), &refused)
		assert.Equal(t, connect.CodeResourceExhausted, refused.Code())
		require.Len(t, refused.Details(), 1)
		detail, err := refused.Details()[0].Value()
		require.NoError(t, err)
		assert.IsType(t, &matchesv1.FullRefusal{}, detail)
	}

	limited := connect.NewError(connect.CodeResourceExhausted, ErrTooManyRoomCalls)
	assert.Empty(t, limited.Details())
}

func TestAShieldRefusalHasClickPlanetsCodes(t *testing.T) {
	assert.Empty(t, detailsOf(t, refusal(match.ErrNotYourTile)))
	assert.Empty(t, detailsOf(t, refusal(match.ErrTileFull)))
	var none *connect.Error
	require.ErrorAs(t, refusal(match.ErrNoShield), &none)
	assert.Equal(t, connect.CodeNotFound, none.Code())
}

func TestARefillRefusalHasClickPlanetsCodes(t *testing.T) {
	var full, none *connect.Error
	require.ErrorAs(t, refusal(match.ErrStockFull), &full)
	assert.Equal(t, connect.CodeFailedPrecondition, full.Code())
	assert.Empty(t, full.Details())
	require.ErrorAs(t, refusal(match.ErrNoRefill), &none)
	assert.Equal(t, connect.CodeNotFound, none.Code())
}

func TestAClickWithNoStockIsRefusedWithTheSeatsBudget(t *testing.T) {
	budget := match.Budget{State: cpratelimit.State{Tokens: 0.5, Capacity: 45, PerSecond: 2}}

	var refused *connect.Error
	require.ErrorAs(t, throttled(match.ErrThrottled, budget), &refused)

	assert.Equal(t, connect.CodeResourceExhausted, refused.Code())
	require.Len(t, refused.Details(), 1)
	value, err := refused.Details()[0].Value()
	require.NoError(t, err)
	told, ok := value.(*matchesv1.ClickBudget)
	require.True(t, ok)
	assert.InDelta(t, 0.5, told.GetTokens(), 1e-9)
	assert.Equal(t, uint32(45), told.GetCapacity())
	assert.InDelta(t, 2, told.GetRefillPerSecond(), 1e-9)
}
