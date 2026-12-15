package transfer_tiles_usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/postgres_tile_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/postgres_lock_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/transfer_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type lostReply struct {
	cppg.Conn
	lost bool
}

var errLostReply = errors.New("connection lost during commit")

func (db *lostReply) InTx(ctx context.Context, do func(context.Context) error) error {
	if db.lost {
		return db.Conn.InTx(ctx, do) //nolint:wrapcheck // a test's fake.
	}
	db.lost = true
	if err := db.Conn.InTx(ctx, do); err != nil {
		return err //nolint:wrapcheck // a test's fake.
	}
	return errLostReply
}

type booted struct {
	tiles  *inmemory_tile_storage.Storage
	events *inmemory_ledger_storage.Storage
}

func boot(t *testing.T, db *cppg.Postgres) booted {
	t.Helper()
	pins := make([]clicks.Pin, 12)
	for i := range pins {
		pins[i] = clicks.Pin{Longitude: float64(i+1) * 10}
	}
	ground := clicks.PlacedGround(clicks.BordersOf(12), clicks.NewCapitals(map[string]uint32{}), pins, nil)
	logger := slog.New(slog.DiscardHandler)
	tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, postgres_tile_store.New(db), db, &inmemory_tile_storage.RecordedPlacements{},
		cptime.SystemClock{}, logger)
	require.NoError(t, tiles.Load(t.Context(), clicks.WorldStage))
	events := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, postgres_ledger_store.New(db), logger)
	require.NoError(t, events.Load(t.Context()))
	return booted{tiles: tiles, events: events}
}

func TestALostCommitReplyOfATransferSurvivesAFlushAndRestart(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenNewSchema(t, "planet", migrations.FS)
	require.NoError(t, postgres_tile_store.New(db).Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{
		{ID: 1, Owner: "fr", Holder: ana}, {ID: 2, Owner: "fr", Holder: ana, Shields: 4}, {ID: 10, Owner: "de", Holder: bob},
	}, nil, nil))
	before := boot(t, db)
	store := postgres_lock_store.New(db)
	require.NoError(t, before.tiles.Lock(anasLock, ana, board, []uint32{1, 2}))
	require.NoError(t, before.tiles.Flush(ctx))
	require.NoError(t, store.Save(ctx, locks.Taken(anasLock, ana, at)))
	desk := locks.Desk{Mutex: &sync.Mutex{}, Store: store, Clock: cptime.NewFixedClock(at)}
	transfer := transfer_tiles_usecase.UseCase{
		Desk: desk, Tiles: before.tiles, Events: before.events, Tx: postgres_lock_store.New(&lostReply{Conn: db}), Flags: openFlags{},
	}

	moved, err := transfer.Execute(ctx, transfer_tiles_usecase.In{
		Transfer: handed, Locks: []locks.ID{anasLock}, Board: board,
		Items: []clicks.Handover{{Tile: 2, To: bob, Country: "de"}, {Tile: 1, To: bob, Country: "de"}},
	})

	require.NoError(t, err)
	require.Equal(t, 2, moved)
	require.NoError(t, before.tiles.Flush(ctx))
	require.NoError(t, before.events.Flush(ctx))
	after := boot(t, db)
	assert.Equal(t, map[string]int64{"fr": -2, "de": 2}, after.events.NetTransfers(at))
	assert.Equal(t, []clicks.TileHold{{Tile: 1, Flag: "de", Holder: bob}, {Tile: 2, Flag: "de", Holder: bob}},
		after.tiles.HoldsOf([]uint32{1, 2}))
	assert.Equal(t, 4, after.tiles.Shields(2))
	var events []ledger.Event
	after.events.Replay(func(_ clicks.Stage, event ledger.Event) { events = append(events, event) })
	assert.Equal(t, []ledger.Event{ledger.Transferring{
		Transfer: handed, From: ana.String(), Account: bob.String(), Country: "de", At: at, Moved: []clicks.Recolored{
			{Tile: 2, Previous: "fr", Shields: 4}, {Tile: 1, Previous: "fr"},
		},
	}}, events)
	kept, found, err := store.Lock(ctx, anasLock)
	require.NoError(t, err)
	require.True(t, found)
	assert.True(t, kept.TakeSnapshot().Freed)
	done, found, err := store.Transfer(ctx, handed)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, 2, done.TakeSnapshot().Moved)
}
