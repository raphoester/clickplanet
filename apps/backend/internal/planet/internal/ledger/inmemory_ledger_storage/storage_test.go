package inmemory_ledger_storage_test

import (
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
)

var start = time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)

func replay(storage *inmemory_ledger_storage.Storage) []ledger.Taking {
	var takings []ledger.Taking
	storage.Replay(func(_ clicks.Stage, event ledger.Event) {
		event.Replay(func(taking ledger.Taking) { takings = append(takings, taking) })
	})
	return takings
}

func newStorage(config inmemory_ledger_storage.Config, persistence inmemory_ledger_storage.Persistence) *inmemory_ledger_storage.Storage {
	return inmemory_ledger_storage.New(config, persistence, slog.New(slog.DiscardHandler))
}

func take(tile uint32, scope, country, previous string, at time.Time) ledger.Taking {
	return ledger.Taking{Tile: tile, Scope: scope, Country: country, Previous: previous, At: at}
}

func bombing(scope string, at time.Time, cleared []uint32, owners ...string) ledger.Bombing {
	return ledger.Bombing{Scope: scope, At: at, Blast: clicks.Blast{CountryID: "de", Cleared: cleared, Owners: owners}}
}

func bombed(tile uint32, scope, previous string, at time.Time) ledger.Taking {
	return ledger.Taking{Tile: tile, Scope: scope, Previous: previous, At: at}
}

func TestEveryTakeIsKeptInOrder(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	want := []ledger.Taking{
		take(7, "1.2.3.4", "fr", "de", start),
		take(7, "5.6.7.8", "de", "fr", start.Add(time.Second)),
		take(8, "1.2.3.4", "fr", "", start.Add(2*time.Second)),
	}
	for _, taking := range want {
		storage.Append(clicks.WorldStage, taking)
	}

	assert.Equal(t, want, replay(storage))
	assert.Equal(t, ledger.Position(3), storage.Replay(func(clicks.Stage, ledger.Event) {}))
}

func TestATimeIsKeptToTheSecond(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())
	storage.Append(clicks.WorldStage, take(1, "1.2.3.4", "fr", "", start.Add(900*time.Millisecond)))

	assert.Equal(t, start, replay(storage)[0].At)
}

func TestTakesSpanChunks(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	const n = 1<<16 + 10
	for i := range n {
		storage.Append(clicks.WorldStage, take(uint32(i), "1.2.3.4", "fr", "", start.Add(time.Duration(i)*time.Second)))
	}

	takings := replay(storage)
	require.Len(t, takings, n)
	assert.Equal(t, uint32(n-1), takings[n-1].Tile)

	storage.ForgetBefore(start.Add((1<<16 + 5) * time.Second))
	takings = replay(storage)
	require.Len(t, takings, 5)
	assert.Equal(t, uint32(1<<16+5), takings[0].Tile)
}

func TestForgetHidesTheScopesTakesBeforeThePositionOnly(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, take(1, "bot", "ps", "il", start))
	storage.Append(clicks.WorldStage, take(2, "player", "il", "", start))
	end := storage.Replay(func(clicks.Stage, ledger.Event) {})
	storage.Append(clicks.WorldStage, take(3, "bot", "ps", "", start.Add(time.Second)))

	storage.Forget(ledger.Caller{Scope: "bot"}, ledger.Span{Before: end})

	assert.Equal(t, []ledger.Taking{
		take(2, "player", "il", "", start),
		take(3, "bot", "ps", "", start.Add(time.Second)),
	}, replay(storage), "a take made after the revert read the ledger is not forgotten")
}

func TestTheCapDropsTheOldestTakes(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{MaxTakes: 2}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, take(2, "b", "fr", "", start))
	storage.Append(clicks.WorldStage, take(3, "c", "fr", "", start))

	takings := replay(storage)
	require.Len(t, takings, 2)
	assert.Equal(t, uint32(2), takings[0].Tile)
}

func TestAReplayRacingAppendsSeesAConsistentPrefix(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{MaxTakes: 1 << 17}, inmemory_ledger_storage.NewMemoryPersistence())

	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 1 << 18 {
			storage.Append(clicks.WorldStage, take(uint32(i), "1.2.3.4", "fr", "", start))
		}
	})

	for range 20 {
		last := int64(-1)
		storage.Replay(func(_ clicks.Stage, event ledger.Event) {
			event.Replay(func(taking ledger.Taking) {
				assert.Greater(t, int64(taking.Tile), last)
				last = int64(taking.Tile)
			})
		})
		storage.ForgetBefore(start)
	}

	wg.Wait()
}

func TestForgetOnAnAccountHidesItsTakesFromEveryScope(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	guest := take(1, "campus", "ps", "il", start)
	guest.Account = "a-guest"
	elsewhere := take(2, "home", "ps", "il", start)
	elsewhere.Account = "a-guest"
	classmate := take(3, "campus", "ps", "il", start)
	classmate.Account = "a-classmate"
	noAccount := take(4, "campus", "ps", "il", start)

	for _, taking := range []ledger.Taking{guest, elsewhere, classmate, noAccount} {
		storage.Append(clicks.WorldStage, taking)
	}
	storage.Forget(ledger.Caller{Account: "a-guest"}, ledger.Span{Before: storage.Replay(func(clicks.Stage, ledger.Event) {})})

	assert.Equal(t, []ledger.Taking{classmate, noAccount}, replay(storage))
}

func TestForgetHidesNothingBeforeTheSeasonItWasReadFrom(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	ended := take(1, "campus", "ps", "il", start)
	ended.Account = "a-guest"
	running := take(2, "campus", "ps", "il", start.Add(time.Hour))
	running.Account = "a-guest"
	storage.Append(clicks.WorldStage, ended)
	storage.Append(clicks.WorldStage, running)
	storage.Forget(ledger.Caller{Account: "a-guest"}, ledger.Span{From: 1, Before: 2})

	assert.Equal(t, []ledger.Taking{ended}, replay(storage))
}

func TestABombingReplaysAsOneClearPerTileInItsPlace(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))
	storage.Append(clicks.WorldStage, bombing("bomber", start.Add(time.Second), []uint32{1, 2}, "fr", "il"))
	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start.Add(2*time.Second)))

	assert.Equal(t, []ledger.Taking{
		take(1, "a", "fr", "", start),
		bombed(1, "bomber", "fr", start.Add(time.Second)),
		bombed(2, "bomber", "il", start.Add(time.Second)),
		take(1, "a", "fr", "", start.Add(2*time.Second)),
	}, replay(storage))
	assert.Equal(t, ledger.Position(3), storage.Replay(func(clicks.Stage, ledger.Event) {}), "a bombing is one event")
}

func TestABombingKeepsWhatItHitWhateverTheCallerDoesWithItsBlast(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	hit := bombing("bomber", start, []uint32{1}, "fr")
	storage.Append(clicks.WorldStage, hit)
	hit.Blast.Cleared[0], hit.Blast.Owners[0] = 9, "jp"

	assert.Equal(t, []ledger.Taking{bombed(1, "bomber", "fr", start)}, replay(storage))
}

func TestForgetHidesTheCallersBombings(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, bombing("bot", start, []uint32{1}, "fr"))
	storage.Append(clicks.WorldStage, take(2, "player", "il", "", start))
	storage.Forget(ledger.Caller{Scope: "bot"}, ledger.Span{Before: storage.Replay(func(clicks.Stage, ledger.Event) {})})

	assert.Equal(t, []ledger.Taking{take(2, "player", "il", "", start)}, replay(storage))
}

func TestTheRetentionDropsABombingWithItsTime(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, bombing("old", start, []uint32{1}, "fr"))
	storage.Append(clicks.WorldStage, take(2, "a", "fr", "", start.Add(time.Hour)))
	storage.Append(clicks.WorldStage, bombing("new", start.Add(2*time.Hour), []uint32{2}, "fr"))

	storage.ForgetBefore(start.Add(time.Minute))

	assert.Equal(t, []ledger.Taking{
		take(2, "a", "fr", "", start.Add(time.Hour)),
		bombed(2, "new", "fr", start.Add(2*time.Hour)),
	}, replay(storage))
}

func TestBombingsSpanChunks(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	const n = 1<<16 + 2
	for i := range uint32(n) {
		if i == 1<<16-1 || i == 1<<16 {
			storage.Append(clicks.WorldStage, bombing("bomber", start, []uint32{i}, "fr"))
			continue
		}
		storage.Append(clicks.WorldStage, take(i, "1.2.3.4", "fr", "", start))
	}

	takings := replay(storage)
	require.Len(t, takings, n)
	assert.Equal(t, bombed(1<<16-1, "bomber", "fr", start), takings[1<<16-1], "the last event of a chunk")
	assert.Equal(t, bombed(1<<16, "bomber", "fr", start), takings[1<<16], "the first event of the next")
	assert.Equal(t, "fr", takings[n-1].Country)
}

type unwritable struct{}

func (unwritable) Replay(func(ledger.Taking))  {}
func (unwritable) Strikes(func(ledger.Strike)) {}

func (unwritable) Show(func(ledger.Scene)) {}

func (unwritable) Entry() (ledger.Entry, error) { return ledger.Entry{}, errors.New("no words for it") }

func TestAnEventTheLedgerCannotWriteDownIsNotKept(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())

	storage.Append(clicks.WorldStage, unwritable{})
	storage.Append(clicks.WorldStage, take(1, "a", "fr", "", start))

	assert.Equal(t, []ledger.Taking{take(1, "a", "fr", "", start)}, replay(storage))
	assert.Equal(t, ledger.Position(1), storage.Replay(func(clicks.Stage, ledger.Event) {}))
}

func TestAReplayThroughReadsFromTheHeadThroughTheErasureOfTheEventsBeforeIt(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())
	paint := take(7, "vandal", "cn", "ie", start)
	storage.Append(clicks.WorldStage, paint)
	storage.Append(clicks.WorldStage, take(7, "1.2.3.4", "ie", "cn", start.Add(time.Hour)))
	storage.Append(clicks.WorldStage, take(8, "1.2.3.4", "fr", "de", start.Add(time.Hour)))
	storage.ForgetBefore(start.Add(time.Minute))
	entry, err := paint.Entry()
	require.NoError(t, err)
	entry.Stage, entry.Forgotten = clicks.WorldStage, true
	erased := ledger.NewErasure()
	_, _, err = erased.Read(entry)
	require.NoError(t, err)

	var (
		asked   []ledger.Position
		takings []ledger.Taking
	)
	end, err := storage.ReplayThrough(func(head ledger.Position) (*ledger.Erasure, error) {
		asked = append(asked, head)
		return erased, nil
	}, func(_ clicks.Stage, event ledger.Event) error {
		event.Replay(func(taking ledger.Taking) { takings = append(takings, taking) })
		return nil
	})
	require.NoError(t, err)

	assert.Equal(t, []ledger.Position{1}, asked)
	assert.Equal(t, ledger.Position(3), end)
	assert.Equal(t, []ledger.Taking{take(8, "1.2.3.4", "fr", "de", start.Add(time.Hour))}, takings,
		"a take back to what was under the forgotten paint is none")

	failed := errors.New("postgres is gone")
	_, err = storage.ReplayThrough(func(ledger.Position) (*ledger.Erasure, error) { return nil, failed },
		func(clicks.Stage, ledger.Event) error { return errors.New("nothing is replayed without the erasure") })
	require.ErrorIs(t, err, failed)
}

func TestReplayEntriesReadsFromTheHeadWithTheTakesARevertForgot(t *testing.T) {
	storage := newStorage(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence())
	storage.Append(clicks.WorldStage, take(6, "192.0.2.4", "fr", "", start))
	storage.Append(clicks.WorldStage, take(7, "vandal", "cn", "ie", start.Add(time.Hour)))
	storage.Append(clicks.WorldStage, take(8, "192.0.2.4", "fr", "de", start.Add(2*time.Hour)))
	storage.ForgetBefore(start.Add(time.Minute))
	storage.Forget(ledger.Caller{Scope: "vandal"}, ledger.Span{From: 1, Before: 2})

	var entries []ledger.Entry
	storage.ReplayEntries(func(entry ledger.Entry) { entries = append(entries, entry) })

	assert.Equal(t, []ledger.Entry{
		{
			Stage: clicks.WorldStage, Kind: "take", Tile: 7, Scope: "vandal", Country: "cn", Previous: "ie",
			At: start.Add(time.Hour), Forgotten: true,
		},
		{Stage: clicks.WorldStage, Kind: "take", Tile: 8, Scope: "192.0.2.4", Country: "fr", Previous: "de", At: start.Add(2 * time.Hour)},
	}, entries)
}
