package world_replay_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/world_replay"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
)

type held struct {
	reading chan struct{}
	release chan struct{}
}

func newHeld() held {
	return held{reading: make(chan struct{}, 1), release: make(chan struct{})}
}

func (held) Done(ledger.Entry) bool { return false }

func (h held) Record(ledger.Entry) error {
	h.reading <- struct{}{}
	<-h.release
	return nil
}

func (held) Wipe(time.Time) {}

func (held) Cut(time.Time, clicks.BoardID, ledger.Carry) {}

func (h held) read() bool { return len(h.reading) > 0 }

func TestTwoReplaysAskedAtOnceRunOneAfterTheOther(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "planet", migrations.FS)
	entry, err := take(vandal, 1, "ie", "cn", painted).Entry()
	require.NoError(t, err)
	entry.Stage = clicks.WorldStage
	require.NoError(t, postgres_ledger_store.New(db).Save(t.Context(), inmemory_ledger_storage.Changes{
		Entries: slices.Values([]inmemory_ledger_storage.Stored{{Position: 1, Entry: entry}}),
	}))
	world := world_replay.NewPostgresReplay(db, postgres_era_store.New(db), noCarries{})
	plan, err := world.Plan(t.Context(), painted, painted)
	require.NoError(t, err)

	first, second := newHeld(), newHeld()
	replayed := make(chan error, 2)
	replay := func(on held) {
		_, err := world.Replay(t.Context(), plan, painted, on)
		replayed <- err
	}

	go replay(first)
	require.Eventually(t, first.read, 5*time.Second, 10*time.Millisecond)
	go replay(second)
	assert.Never(t, second.read, 300*time.Millisecond, 10*time.Millisecond, "the second reads while the first does")

	close(first.release)
	require.Eventually(t, second.read, 5*time.Second, 10*time.Millisecond)
	close(second.release)
	require.NoError(t, <-replayed)
	require.NoError(t, <-replayed)
}
