package clicks_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var (
	ana = cpsession.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	bob = cpsession.AccountID(uuid.MustParse("6f1c2a3e-8b4d-4e5f-9a6b-7c8d9e0f1a2b"))
)

func TestAClaimForTheFlagTheTileWearsChangesNothing(t *testing.T) {
	tile := clicks.TileSnapshot{ID: 7, Owner: "fr", Shields: 3, Holder: ana}.Restore()

	claimed, impact := tile.Claimed("fr", bob)

	assert.Equal(t, tile, claimed)
	assert.Equal(t, clicks.Impact{Tile: 7, Owner: "fr", Outcome: clicks.Unchanged, Shields: 3}, impact)
}

var staked = clicks.StakeID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e01"))

func TestAClickOnAStakedTileIsRefused(t *testing.T) {
	tile := clicks.TileSnapshot{ID: 7, Owner: "fr", Holder: ana, Stake: staked}.Restore()

	_, _, err := tile.Clicked("de", bob)

	require.ErrorIs(t, err, clicks.ErrStaked)
}

func TestAClaimOfAStakedTileChangesNothing(t *testing.T) {
	tile := clicks.TileSnapshot{ID: 7, Owner: "fr", Shields: 2, Holder: ana, Stake: staked}.Restore()

	claimed, impact := tile.Claimed("de", bob)

	assert.Equal(t, tile, claimed)
	assert.Equal(t, clicks.Impact{Tile: 7, Owner: "fr", Outcome: clicks.Unchanged, Shields: 2}, impact)
}

func TestAClickOnAFreeTileClaimsIt(t *testing.T) {
	tile := clicks.TileSnapshot{ID: 7, Owner: "fr", Holder: ana}.Restore()

	claimed, impact, err := tile.Clicked("de", bob)

	require.NoError(t, err)
	assert.Equal(t, clicks.TileSnapshot{ID: 7, Owner: "de", Holder: bob}, claimed.TakeSnapshot())
	assert.Equal(t, clicks.Taken, impact.Outcome)
}
