package world_replay_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/world_replay"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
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
	db := server.OpenNewSchema(t, "planet", migrations.FS)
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

type counted struct {
	entries int
	last    ledger.Entry
}

func (*counted) Done(ledger.Entry) bool { return false }

func (c *counted) Record(entry ledger.Entry) error {
	c.entries++
	c.last = entry
	return nil
}

func (*counted) Wipe(time.Time) {}

func (*counted) Cut(time.Time, clicks.BoardID, ledger.Carry) {}

func TestARevertReadsTheCurrentSeasonFromItsReset(t *testing.T) {
	db := server.OpenNewSchema(t, "planet", migrations.FS)
	reset := painted.Add(time.Hour)
	// A click can get its timestamp just before the reset and its position just after it.
	times := []time.Time{painted, reset.Add(-time.Second), reset, reset.Add(-time.Millisecond), reset.Add(time.Minute)}
	stored := make([]inmemory_ledger_storage.Stored, 0, len(times))
	for position, at := range times {
		entry, err := take(vandal, 1, "ie", "cn", at).Entry()
		require.NoError(t, err)
		entry.Stage = clicks.WorldStage
		stored = append(stored, inmemory_ledger_storage.Stored{Position: ledger.Position(position + 4), Entry: entry}) //nolint:gosec // a few events.
	}
	require.NoError(t, postgres_ledger_store.New(db).Save(t.Context(), inmemory_ledger_storage.Changes{
		Entries: slices.Values(stored),
	}))
	_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO map_resets (id, at) VALUES ('season-1', $1)`, reset)
	require.NoError(t, err)
	world := world_replay.NewToNow(
		world_replay.NewPostgresReplay(db, postgres_era_store.New(db), noCarries{}), cptime.NewFixedClock(reset.Add(time.Hour)))

	replayed := &counted{}
	read, err := world.Replay(t.Context(), func(clicks.Stage) ledger.Replayed { return replayed })
	require.NoError(t, err)

	assert.Equal(t, ledger.Span{From: 6, Before: 9}, read)
	assert.Equal(t, 2, replayed.entries)
	assert.Equal(t, vandal, replayed.last.Account)
	assert.Equal(t, "203.0.113.7", replayed.last.Scope)
}

func TestAMapFromBeforeAResetWhoseRowsLeftForR2IsRefused(t *testing.T) {
	db := server.OpenNewSchema(t, "planet", migrations.FS)
	reset := painted.Add(time.Hour)
	_, err := db.On(t.Context()).ExecContext(t.Context(), `INSERT INTO map_resets (id, at) VALUES ('season-2', $1)`, reset)
	require.NoError(t, err)
	world := world_replay.NewPostgresReplay(db, postgres_era_store.New(db), noCarries{})
	_, err = world.Plan(t.Context(), painted, reset.Add(time.Hour))
	require.NoError(t, err, "no order yet")

	_, err = db.On(t.Context()).ExecContext(t.Context(),
		`INSERT INTO ledger_archive_orders (reset, before_position, ordered_at) VALUES ('season-2', 0, $1)`, reset)
	require.NoError(t, err)
	_, err = world.Plan(t.Context(), painted, reset.Add(time.Hour))
	require.ErrorIs(t, err, archives.ErrArchived)
	_, err = world.Plan(t.Context(), reset, reset.Add(time.Hour))
	require.NoError(t, err, "a map from the reset on plays no row before it")
}
