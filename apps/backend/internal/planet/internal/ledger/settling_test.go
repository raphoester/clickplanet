package ledger_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var (
	receiver = cpsession.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e71"))
	pot      = clicks.StakeID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e71"))
)

func settled(at time.Time) ledger.Settling {
	return ledger.Settling{Stake: pot, Account: receiver.String(), Country: "de", At: at, Moved: []clicks.Recolored{
		{Tile: 7, Previous: "fr", Shields: 2}, {Tile: 8, Previous: "fr"},
	}}
}

func TestASettlementIsOneEntryOfEveryTileItGaveWithTheStake(t *testing.T) {
	entry, err := settled(start).Entry()
	require.NoError(t, err)

	assert.JSONEq(t, `{"stake": "6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e71",
		"moved": [{"tile": 7, "owner": "fr", "shields": 2}, {"tile": 8, "owner": "fr"}]}`, string(entry.Payload))
	assert.Equal(t, "settle", entry.Kind)
	assert.Empty(t, entry.Scope)
	read, err := ledger.EventOf(entry)
	require.NoError(t, err)
	assert.Equal(t, settled(start), read)
}

func TestASettlementRepaintsItsTilesAndIsNoTake(t *testing.T) {
	takings := changes(settled(start))

	require.Len(t, takings, 2)
	for _, taking := range takings {
		assert.True(t, taking.Moved)
		assert.False(t, taking.Credited(), "no TilesTaken, no XP, no mission")
		assert.Equal(t, "de", taking.Country)
		assert.Equal(t, receiver.String(), taking.Account)
	}
	var strikes int
	settled(start).Strikes(func(ledger.Strike) { strikes++ })
	assert.Zero(t, strikes, "nobody was hit")
}

func TestARevertOfAReceiverGivesTheTilesBackToTheLosersFlag(t *testing.T) {
	b := newBoard(t, owners{7: "fr", 8: "fr"})
	b.record(settled(start))
	b.live[7], b.live[8] = "de", "de"

	restorations, _, err := b.undo(ledger.Caller{Account: receiver.String()}).Restorations(b.now(), clicks.WorldStage)

	require.NoError(t, err)
	assert.ElementsMatch(t, []clicks.Restoration{
		{Tile: 7, From: "de", To: "fr"}, {Tile: 8, From: "de", To: "fr"},
	}, restorations)
}
