package ledger_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var mover = cpsession.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))

func moved(at time.Time) ledger.Moving {
	return ledger.Moving{Scope: "1.2.3.4", Account: mover.String(), Country: "xb", At: at, Moved: []clicks.Recolored{
		{Tile: 7, Previous: "fr", Shields: 2}, {Tile: 8, Previous: "de"},
	}}
}

func TestAMoveIsOneEntryOfEveryTileWithTheFlagItWoreAndItsShields(t *testing.T) {
	entry, err := moved(start).Entry()
	require.NoError(t, err)

	assert.JSONEq(t, `{"moved": [{"tile": 7, "owner": "fr", "shields": 2}, {"tile": 8, "owner": "de"}]}`, string(entry.Payload))
	entry.Payload = nil
	assert.Equal(t, ledger.Entry{
		Kind: "move", Tile: 7, Scope: "1.2.3.4", Account: mover.String(), Country: "xb", Previous: "fr", At: start,
	}, entry)

	entry, err = moved(start).Entry()
	require.NoError(t, err)
	read, err := ledger.EventOf(entry)
	require.NoError(t, err)
	assert.Equal(t, moved(start), read)
}

func TestAMoveRepaintsItsTilesAndIsNoTake(t *testing.T) {
	takings := changes(moved(start))

	require.Len(t, takings, 2)
	for _, taking := range takings {
		assert.True(t, taking.Moved)
		assert.False(t, taking.Credited(), "no TilesTaken, no XP, no mission")
		assert.Equal(t, "xb", taking.Country)
	}
	var scenes []ledger.Scene
	moved(start).Show(func(scene ledger.Scene) { scenes = append(scenes, scene) })
	assert.Equal(t, &ledger.Change{
		TileUpdate: clicks.TileUpdate{Tile: 7, Value: "xb", Previous: "fr", Shields: 2}, Was: 2,
	}, scenes[0].Change, "drawn as a plain change, its shields kept")
}

func TestAHistoryDrawsAMoveWithNoHit(t *testing.T) {
	history, err := ledger.NewHistory(historySince, historyUntil, time.Hour, clicks.WorldStage)
	require.NoError(t, err)

	record(t, history, take(7, "fr", historySince.Add(-time.Hour)), moved(historySince.Add(10*time.Minute)))

	frames := history.Frames()
	assert.Equal(t, "xb", frames[1].Owners[7].Country)
	assert.Empty(t, history.Hits(), "nobody fought over the tiles")
}

func TestTheTopPlayersCountAMovedTileAsTheMoversAndNoTake(t *testing.T) {
	tally := ledger.NewTally(func(ledger.Taking) bool { return true })
	tally.See(ledger.Taking{Tile: 7, Scope: "1.2.3.4", Account: mover.String(), Country: "fr", At: start})
	tally.See(moved(start.Add(time.Minute)))

	players := tally.Players(owners{7: "xb", 8: "xb"})

	require.Len(t, players, 1)
	assert.Equal(t, 1, players[0].Takes)
	assert.Equal(t, 1, players[0].Tiles, "its take holds the tile under its new flag")
	assert.Equal(t, start, players[0].LastAt)
}

type stubRecolors struct {
	held []uint32
	most []int
}

func (s *stubRecolors) Recolor(_ context.Context, _ cpsession.AccountID, _ string, most int) ([]clicks.Recolored, error) {
	s.most = append(s.most, most)
	var batch []clicks.Recolored
	for len(s.held) > 0 && len(batch) < most {
		batch = append(batch, clicks.Recolored{Tile: s.held[0], Previous: "fr"})
		s.held = s.held[1:]
	}
	return batch, nil
}

func TestAMoveRecordingMovesBatchAfterBatchAndRecordsOneEvent(t *testing.T) {
	tiles := newTiles(map[uint32]string{})
	recolors := &stubRecolors{held: []uint32{1, 2, 3, 4, 5}}
	events := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence(), slog.New(slog.DiscardHandler))
	recording := ledger.NewMoveRecording(recolors, tiles, events, clicks.Pacing{Batch: 2}, cptime.NewFixedClock(start))

	count, err := recording.Move(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), mover, "xb")

	require.NoError(t, err)
	assert.Equal(t, 5, count)
	assert.Equal(t, []int{2, 2, 2}, recolors.most)
	require.Len(t, written(events), 1)
	assert.Len(t, written(events)[0].(ledger.Moving).Moved, 5)
}

func TestNoTileMovesOnAnArenasMap(t *testing.T) {
	tiles := newTiles(map[uint32]string{})
	tiles.stage = clicks.MapID("battle").On(clicks.TestBoard)
	recolors := &stubRecolors{held: []uint32{1}}
	events := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence(), slog.New(slog.DiscardHandler))
	recording := ledger.NewMoveRecording(recolors, tiles, events, clicks.Pacing{Batch: 2}, cptime.NewFixedClock(start))

	_, err := recording.Move(t.Context(), mover, "xb")

	require.ErrorIs(t, err, ledger.ErrNotTheWorld)
	assert.Empty(t, written(events))
}
