package inmemory_ledger_storage_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

// written is an event as the storage keeps it once appended on the world's map, on earth-1.
func written(t *testing.T, event ledger.Event) ledger.Entry {
	t.Helper()
	entry, err := event.Entry()
	require.NoError(t, err)
	entry.Stage = clicks.WorldStage
	return entry
}

func loaded(t *testing.T, config inmemory_ledger_storage.Config, persistence inmemory_ledger_storage.Persistence) *inmemory_ledger_storage.Storage {
	t.Helper()
	storage := newStorage(config, persistence)
	require.NoError(t, storage.Load(t.Context()))
	return storage
}

func TestAnEmptyStoreLoadsAnEmptyLedger(t *testing.T) {
	storage := loaded(t, inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	assert.Empty(t, replay(storage))
	assert.Equal(t, ledger.Position(0), storage.Replay(func(clicks.Stage, ledger.Event) {}))
}

func TestALedgerSurvivesARestartWithItsPositionsAndMarks(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()

	before := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	before.Append(clicks.WorldStage, take(1, "bot", "ps", "il", start))
	before.Append(clicks.WorldStage, take(2, "player", "fr", "", start.Add(time.Second)))
	require.NoError(t, before.Flush(ctx))
	before.Forget(ledger.Caller{Scope: "bot"}, ledger.Span{Before: before.Replay(func(clicks.Stage, ledger.Event) {})})
	before.Append(clicks.WorldStage, take(3, "bot", "ps", "", start.Add(time.Minute)))
	require.NoError(t, before.Flush(ctx))

	after := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	assert.Equal(t, replay(before), replay(after))
	assert.Equal(t, ledger.Position(3), after.Replay(func(clicks.Stage, ledger.Event) {}))

	after.Append(clicks.WorldStage, take(4, "bot", "ps", "", start.Add(time.Hour)))
	assert.Len(t, replay(after), 3, "positions carry on past the stored takes")
}

func TestAFailedLoadRefusesTheBoot(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	persistence.FailWith(errors.New("connection refused"))

	storage := newStorage(inmemory_ledger_storage.Config{}, persistence)

	require.ErrorContains(t, storage.Load(t.Context()), "connection refused")
}

func TestFlushWritesOnlyTheTakesSinceTheLastFlush(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{}, persistence)

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	require.NoError(t, storage.Flush(ctx))
	storage.Append(clicks.WorldStage, take(2, "b", "de", "", start))
	require.NoError(t, storage.Flush(ctx))
	require.NoError(t, storage.Flush(ctx))

	assert.Equal(t, 2, persistence.Saves(), "a flush with nothing new writes nothing")
	assert.Equal(t, []inmemory_ledger_storage.Stored{
		{Position: 0, Entry: written(t, take(1, "a", "fr", "", start))},
		{Position: 1, Entry: written(t, take(2, "b", "de", "", start))},
	}, persistence.Stored())
}

func TestAFailedFlushKeepsTheChangesForTheNextOne(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{}, persistence)

	storage.Append(clicks.WorldStage, take(1, "bot", "ps", "", start))
	storage.Forget(ledger.Caller{Scope: "bot"}, ledger.Span{Before: storage.Replay(func(clicks.Stage, ledger.Event) {})})
	persistence.FailWith(errors.New("connection reset"))
	require.Error(t, storage.Flush(ctx))

	persistence.Heal()
	storage.Append(clicks.WorldStage, take(2, "player", "fr", "", start))
	require.NoError(t, storage.Flush(ctx))

	assert.Len(t, persistence.Stored(), 2)
	assert.Equal(t, map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 1}}, persistence.Marks().Forgotten)
}

func TestFlushKeepsWhatTheRetentionDroppedWithoutItsScope(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{}, persistence)

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, take(2, "a", "fr", "", start.Add(time.Hour)))
	require.NoError(t, storage.Flush(ctx))

	storage.ForgetBefore(start.Add(time.Minute))
	require.NoError(t, storage.Flush(ctx))

	assert.Equal(t, []inmemory_ledger_storage.Stored{
		{Position: 0, Entry: written(t, take(1, "", "fr", "", start))},
		{Position: 1, Entry: written(t, take(2, "a", "fr", "", start.Add(time.Hour)))},
	}, persistence.Stored())
	assert.Equal(t, ledger.Position(1), persistence.Marks().Head)
}

func TestARestartLoadsOnlyTheTakesFromTheHead(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	before := loaded(t, inmemory_ledger_storage.Config{}, persistence)

	before.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	before.Append(clicks.WorldStage, take(2, "b", "de", "", start.Add(time.Hour)))
	require.NoError(t, before.Flush(ctx))
	before.ForgetBefore(start.Add(time.Minute))
	require.NoError(t, before.Flush(ctx))

	after := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	assert.Equal(t, []ledger.Taking{take(2, "b", "de", "", start.Add(time.Hour))}, replay(after))
	assert.Len(t, persistence.Stored(), 2, "the persistence keeps the take memory left behind")
}

func TestATakeDroppedBeforeItWasFlushedIsNeverWritten(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{MaxTakes: 1}, persistence)

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, take(2, "b", "fr", "", start))
	require.NoError(t, storage.Flush(ctx))

	assert.Equal(t, []inmemory_ledger_storage.Stored{{Position: 1, Entry: written(t, take(2, "b", "fr", "", start))}}, persistence.Stored())
}

func TestPositionsCarryOnPastALedgerTheRetentionEmptied(t *testing.T) {
	ctx := t.Context()
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{}, persistence)

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, take(2, "a", "fr", "", start))
	storage.ForgetBefore(start.Add(time.Hour))
	require.NoError(t, storage.Flush(ctx))

	after := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	assert.Equal(t, ledger.Position(2), after.Replay(func(clicks.Stage, ledger.Event) {}))
}

func TestRunFlushesOnShutdown(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{FlushInterval: time.Hour}, persistence)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		storage.Run(ctx)
	}()

	storage.Append(clicks.WorldStage, take(7, "a", "fr", "", start))
	cancel()

	require.Eventually(t, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}, 5*time.Second, 10*time.Millisecond, "Run did not return after the context was cancelled")

	assert.Len(t, persistence.Stored(), 1)
}

func TestRunFlushesOnItsInterval(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{FlushInterval: 10 * time.Millisecond}, persistence)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go storage.Run(ctx)

	storage.Append(clicks.WorldStage, take(7, "a", "fr", "", start))

	assert.Eventually(t, func() bool { return len(persistence.Stored()) == 1 }, 5*time.Second, 10*time.Millisecond)
}

func TestFlushWritesABombingAsOneEvent(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	storage := loaded(t, inmemory_ledger_storage.Config{}, persistence)

	hit := bombing("bomber", start, []uint32{1, 2}, "fr", "il")
	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, hit)
	require.NoError(t, storage.Flush(t.Context()))

	assert.Equal(t, []inmemory_ledger_storage.Stored{
		{Position: 0, Entry: written(t, take(1, "a", "fr", "", start))},
		{Position: 1, Entry: written(t, hit)},
	}, persistence.Stored())
}

func TestABombingSurvivesARestart(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()

	before := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	before.Append(clicks.WorldStage, bombing("bomber", start, []uint32{1, 2}, "fr", "il"))
	before.Append(clicks.WorldStage, take(1, "a", "fr", "", start.Add(time.Second)))
	before.Append(clicks.WorldStage, bombing("bomber", start.Add(2*time.Second), nil))
	require.NoError(t, before.Flush(t.Context()))

	after := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	assert.Equal(t, replay(before), replay(after))
	assert.Equal(t, ledger.Position(3), after.Replay(func(clicks.Stage, ledger.Event) {}))
	assert.Equal(t, inmemory_ledger_storage.Stored{
		Position: 2, Entry: written(t, ledger.Bombing{Scope: "bomber", At: start.Add(2 * time.Second), Blast: clicks.Blast{CountryID: "de"}}),
	}, persistence.Stored()[2], "a bomb in the sea is kept too")
}

func TestAnEventOfAKindTheLedgerDoesNotKnowRefusesTheBoot(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	require.NoError(t, persistence.Save(t.Context(), inmemory_ledger_storage.Changes{
		Entries: slices.Values([]inmemory_ledger_storage.Stored{{Position: 0, Entry: ledger.Entry{Kind: "quake", Scope: "a"}}}),
	}))

	require.ErrorIs(t, newStorage(inmemory_ledger_storage.Config{}, persistence).Load(t.Context()), ledger.ErrUnknownKind)
}

func saved(storage *inmemory_ledger_storage.Storage, from ledger.Position, most int) ([]ledger.Position, ledger.Position) {
	var positions []ledger.Position
	next := storage.ReplaySaved(from, most, func(position ledger.Position, _ clicks.Stage, _ ledger.Event) {
		positions = append(positions, position)
	})
	return positions, next
}

func TestReplaySavedTellsOnlyWhatAFlushWrote(t *testing.T) {
	storage := loaded(t, inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, take(2, "a", "fr", "", start))
	require.NoError(t, storage.Flush(t.Context()))
	storage.Append(clicks.WorldStage, take(3, "a", "fr", "", start))

	positions, next := saved(storage, 0, 10)
	assert.Equal(t, []ledger.Position{0, 1}, positions)
	assert.Equal(t, ledger.Position(2), next)

	positions, next = saved(storage, 2, 10)
	assert.Empty(t, positions, "a take still in memory is not told")
	assert.Equal(t, ledger.Position(2), next)

	require.NoError(t, storage.Flush(t.Context()))
	positions, next = saved(storage, 2, 10)
	assert.Equal(t, []ledger.Position{2}, positions)
	assert.Equal(t, ledger.Position(3), next)
}

func TestReplaySavedTellsAtMostABatch(t *testing.T) {
	storage := loaded(t, inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())
	for tile := range uint32(5) {
		storage.Append(clicks.WorldStage, take(tile, "a", "fr", "", start))
	}
	require.NoError(t, storage.Flush(t.Context()))

	positions, next := saved(storage, 1, 2)

	assert.Equal(t, []ledger.Position{1, 2}, positions)
	assert.Equal(t, ledger.Position(3), next)
}

func TestEventsKeptTogetherTakeTheNextPositionsInOneSave(t *testing.T) {
	persistence := inmemory_ledger_storage.NewMemoryPersistence()
	before := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	before.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	first := ledger.Transferring{Account: "b", Country: "de", At: start.Add(time.Second), Moved: []clicks.Recolored{{Tile: 1, Previous: "fr"}}}
	second := ledger.Transferring{Account: "c", Country: "de", At: start.Add(time.Second), Moved: []clicks.Recolored{{Tile: 2, Previous: "fr"}}}

	require.NoError(t, before.AppendWith(t.Context(), clicks.WorldStage, cpatomic.FakeTransactioner{},
		func(context.Context) ([]ledger.Event, error) { return []ledger.Event{first, second}, nil }))

	assert.Equal(t, []inmemory_ledger_storage.Stored{
		{Position: 0, Entry: written(t, take(1, "a", "fr", "", start))},
		{Position: 1, Entry: written(t, first)},
		{Position: 2, Entry: written(t, second)},
	}, persistence.Stored())
	after := loaded(t, inmemory_ledger_storage.Config{}, persistence)
	assert.Equal(t, replay(before), replay(after))
	assert.Equal(t, ledger.Position(3), after.Replay(func(clicks.Stage, ledger.Event) {}))
}
