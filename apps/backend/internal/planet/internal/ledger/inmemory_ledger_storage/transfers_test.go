package inmemory_ledger_storage_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func TestNetTransfersCountEachTilesOldFlagFromTheStartEvenAfterARestart(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	store := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	move := ledger.Moving{Account: "player", Country: "se", At: start, Moved: []clicks.Recolored{
		{Tile: 1, Previous: "pl"}, {Tile: 2, Previous: "pl"}, {Tile: 3, Previous: "ro"},
	}}
	store.Append(clicks.Stage{Map: "arena", Board: 1}, move)
	store.Append(clicks.WorldStage, take(4, "hand", "se", "pl", start))
	store.Append(clicks.WorldStage, move)
	assert.Equal(t, map[string]int64{"se": 3, "pl": -2, "ro": -1}, store.NetTransfers(start))

	later := start.Add(time.Minute)
	gift := ledger.Transferring{Account: "receiver", Country: "pl", At: later, Moved: []clicks.Recolored{
		{Tile: 1, Previous: "se"}, {Tile: 5, Previous: "pl"},
	}}
	require.NoError(t, store.AppendWith(t.Context(), clicks.WorldStage, cpatomic.FakeTransactioner{},
		func(context.Context) ([]ledger.Event, error) { return []ledger.Event{gift}, nil }))

	for _, read := range []*inmemory_ledger_storage.Storage{store, loaded(t, inmemory_ledger_storage.Config{}, persistence)} {
		assert.Equal(t, map[string]int64{"se": 2, "pl": -1, "ro": -1}, read.NetTransfers(start))
		assert.Equal(t, map[string]int64{"se": -1, "pl": 1}, read.NetTransfers(later))
		assert.Empty(t, read.NetTransfers(later.Add(time.Second)))
		read.Forget(ledger.Caller{Account: "receiver"}, ledger.Span{Before: 4})
		assert.Equal(t, map[string]int64{"se": 3, "pl": -2, "ro": -1}, read.NetTransfers(start))
		read.ForgetBefore(later)
		assert.Empty(t, read.NetTransfers(start))
	}
}
