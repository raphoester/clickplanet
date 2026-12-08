package matchesv1controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func TestAKnockOutTellsWhetherItsLandWentBlankOrToTheTaker(t *testing.T) {
	blank := knockedOutEvent(match.KnockOut{
		Nation:  1,
		By:      0,
		Capital: 7,
		Land:    rules.Blank,
		Cleared: []ground.Tile{7, 8},
		Cut:     []ground.Tile{12},
		Version: 4,
	}).GetKnockedOut()
	taker := knockedOutEvent(match.KnockOut{
		Nation:  1,
		By:      0,
		Capital: 7,
		Land:    rules.ToTaker,
		Taken:   []ground.Tile{7, 8},
		Version: 4,
	}).GetKnockedOut()

	assert.Equal(t, matchesv1.KnockOut_KNOCK_OUT_BLANK, blank.GetLand())
	assert.Equal(t, []uint32{7, 8}, blank.GetCleared())
	assert.Equal(t, []uint32{12}, blank.GetCut())
	assert.Empty(t, blank.GetTaken())
	assert.Equal(t, matchesv1.KnockOut_KNOCK_OUT_TAKER, taker.GetLand())
	assert.Equal(t, []uint32{7, 8}, taker.GetTaken())
	assert.Empty(t, taker.GetCleared())
}

func TestTheKnockOutKnobReadsBackWhatItWrites(t *testing.T) {
	for _, knockOut := range rules.TheOffer().KnockOuts {
		named, err := knockOutNamed(knockOutOf(knockOut))

		require.NoError(t, err)
		assert.Equal(t, knockOut, named)
	}
	_, err := knockOutNamed(matchesv1.KnockOut_KNOCK_OUT_UNSPECIFIED)
	assert.ErrorIs(t, err, errNoKnockOut)
}
