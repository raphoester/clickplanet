package inmemory_ledger_storage_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func TestSavedEntriesKeepTheirHeadAndEndWhileTheLedgerAdvances(t *testing.T) {
	storage := loaded(t, inmemory_ledger_storage.Config{MaxTakes: 3}, inmemory_ledger_storage.NewMemoryPersistence())
	for i := range uint32(3) {
		storage.Append(clicks.WorldStage, take(i, "bot", "fr", "it", start))
	}
	require.NoError(t, storage.Flush(t.Context()))
	storage.Append(clicks.WorldStage, take(3, "bot", "de", "fr", start))
	head, first := storage.SavedEntries(0)
	require.Equal(t, ledger.Position(1), head)
	_, tail := storage.SavedEntries(2)
	_, unsaved := storage.SavedEntries(3)

	// A reader does not hold a lock, and neither a flush nor eviction changes its view.
	require.NoError(t, storage.Flush(t.Context()))
	storage.ForgetBefore(start.Add(time.Hour))
	one := written(t, take(1, "", "fr", "it", start))
	two := written(t, take(2, "", "fr", "it", start))
	require.Equal(t, []ledger.Entry{one, two}, slices.Collect(first))
	require.Equal(t, []ledger.Entry{two}, slices.Collect(tail))
	require.Empty(t, slices.Collect(unsaved))
	head, gone := storage.SavedEntries(0)
	require.Equal(t, ledger.Position(4), head)
	require.Empty(t, slices.Collect(gone))
}

func TestSavedEntriesSeeOnlyCommittedRevertsIncludingDisjointSpans(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	for i := range uint32(5) {
		taking := take(i, "bot", "fr", "it", start)
		taking.Account = "account"
		storage.Append(clicks.WorldStage, taking)
	}
	require.NoError(t, storage.Flush(t.Context()))
	bot := ledger.Caller{Scope: "bot"}
	storage.Forget(bot, ledger.Span{Before: 1})
	persistence.FailWith(errors.New("failed flush"))
	require.Error(t, storage.Flush(t.Context()))
	_, failed := storage.SavedEntries(0)

	persistence.Heal()
	require.NoError(t, storage.Flush(t.Context()))
	storage.Forget(bot, ledger.Span{From: 2, Before: 3})
	require.NoError(t, storage.AppendWith(t.Context(), clicks.WorldStage, cpatomic.FakeTransactioner{},
		func(context.Context) ([]ledger.Event, error) {
			return []ledger.Event{take(5, "other", "de", "fr", start)}, nil
		}))
	_, disjoint := storage.SavedEntries(0)
	storage.Forget(bot, ledger.Span{From: 2, Before: 4})
	storage.Forget(ledger.Caller{Account: "account"}, ledger.Span{From: 4, Before: 5})
	require.NoError(t, storage.Flush(t.Context()))
	_, extended := storage.SavedEntries(0)
	storage.ForgetBefore(start.Add(time.Hour))

	for entry := range failed {
		require.False(t, entry.Forgotten)
	}
	var hidden []uint32
	for entry := range disjoint {
		require.Empty(t, entry.Account)
		require.Empty(t, entry.Scope)
		if entry.Forgotten {
			hidden = append(hidden, entry.Tile)
		}
	}
	require.Equal(t, []uint32{0, 2}, hidden)
	hidden = nil
	for entry := range extended {
		if entry.Forgotten {
			hidden = append(hidden, entry.Tile)
		}
	}
	require.Equal(t, []uint32{0, 2, 3, 4}, hidden)
}
