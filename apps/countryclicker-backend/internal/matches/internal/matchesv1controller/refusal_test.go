package matchesv1controller

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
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

func TestAShieldRefusalHasClickPlanetsCodes(t *testing.T) {
	assert.Empty(t, detailsOf(t, refusal(match.ErrNotYourTile)))
	assert.Empty(t, detailsOf(t, refusal(match.ErrTileFull)))
	var none *connect.Error
	require.ErrorAs(t, refusal(match.ErrNoShield), &none)
	assert.Equal(t, connect.CodeNotFound, none.Code())
}
