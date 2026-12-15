package inmemory_tile_storage_test

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestWorldLockWatchdog(t *testing.T) {
	stall := os.Getenv("CP_STALL_COMMIT") == "1"
	if !stall {
		binary, err := os.Executable()
		require.NoError(t, err)
		cmd := exec.CommandContext(t.Context(), binary, "-test.run=^TestWorldLockWatchdog$") //nolint:gosec // only this test binary and a fixed test name.
		cmd.Env = append(os.Environ(), "CP_STALL_COMMIT=1")
		output, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		require.ErrorAs(t, err, &exit, "%s", output)
		require.Equal(t, 1, exit.ExitCode(), "%s", output)
		require.Equal(t, "still committing", string(output))
	}

	synctest.Test(t, func(t *testing.T) {
		account := cpsession.AccountID{15: 1}
		rows := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "de"})
		rows.Hold(1, account)
		tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: clicks.GroundOf(clicks.BordersOf(1))},
			clicks.NewPlayed(), clicks.NoCapitals(), inmemory_tile_storage.Config{}, rows,
			cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{}, cptime.SystemClock{}, nil)
		require.NoError(t, tiles.Load(t.Context(), clicks.WorldStage))
		require.NoError(t, tiles.Lock(held, account, testBoard, []uint32{1}))
		commit := func(ctx context.Context, _ clicks.Stage, _ []clicks.Given, save func(context.Context) error) error {
			start := time.Now()
			require.NoError(t, save(ctx))
			<-ctx.Done()
			require.Equal(t, 500*time.Millisecond, time.Since(start))
			time.Sleep(1500*time.Millisecond - time.Nanosecond)
			if stall {
				fmt.Print("still committing")
				select {}
			}
			return nil
		}
		given, err := tiles.Transfer(t.Context(), handed, []clicks.LockID{held}, testBoard,
			[]clicks.Handover{{Tile: 1, To: account, Country: "fr"}}, commit)
		require.NoError(t, err)
		require.Len(t, given, 1)
		time.Sleep(time.Minute)
		synctest.Wait()
		owner, _ := tiles.Owner(1)
		require.Equal(t, "fr", owner)
	})
}

func (s *testSuite) TestAMoveRepaintsEveryTileTheAccountHoldsToTheFlagWithItsShieldsAndItsHolder() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ana, bob := cpsession.AccountID(uuid.New()), cpsession.AccountID(uuid.New())
	persistence := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{
		island[0]: "fr", island[1]: "fr", island[2]: "fr", 12: "de", 13: "it",
	})
	for _, tile := range append([]uint32{12}, island...) {
		persistence.Hold(tile, ana)
	}
	persistence.Hold(13, bob)
	persistence.Shield(12, 2)
	storage := s.loadedOn(inmemory_tile_storage.Config{}, persistence)
	s.Equal(map[clicks.ProvinceID]string{1: "fr"}, storage.Fortresses())
	movable, world := storage.Movable(ana, "xb")
	s.Equal(4, movable)
	s.True(world)
	listener, _, err := storage.Subscribe(ctx)
	s.Require().NoError(err)
	before := storage.Version()

	moved, err := storage.MoveHeld(ana, "xb", time.Now())

	s.Require().NoError(err)
	s.Len(moved, 4)
	s.Contains(moved, clicks.Recolored{Tile: 12, Previous: "de", Shields: 2})
	for _, tile := range append([]uint32{12}, island...) {
		owner, _ := storage.Owner(tile)
		s.Equal("xb", owner, "tile %d", tile)
	}
	s.Equal(2, storage.Shields(12), "the shields stay")
	owner, _ := storage.Owner(13)
	s.Equal("it", owner, "another account's tile stays")
	s.Equal([]clicks.TileHold{{Tile: 12, Flag: "xb", Holder: ana}, {Tile: 13, Flag: "it", Holder: bob}},
		storage.HoldsOf([]uint32{12, 13}))
	held, all, world := storage.HeldFor(ana)
	s.Equal(4, held)
	s.Equal("xb", all)
	s.True(world)
	s.Equal(map[clicks.ProvinceID]string{1: "xb"}, storage.Fortresses(), "the island it held whole is locked to the flag")
	change := <-listener
	s.Require().Len(change.Updates, 4, "one change for the whole move")
	s.Equal(before.Seq+4, change.Version.Seq)
	s.False(change.Updates[0].Clicked)
	s.Equal("xb", change.Updates[0].Value)
	again, err := storage.MoveHeld(ana, "xb", time.Now())
	s.Require().NoError(err)
	s.Empty(again, "a second run moves nothing")
	movable, _ = storage.Movable(ana, "xb")
	s.Zero(movable)

	s.Require().NoError(storage.Flush(ctx))
	restarted := s.loadedOn(inmemory_tile_storage.Config{}, persistence)
	s.Equal(2, restarted.Shields(12))
	s.Equal(storage.HoldsOf([]uint32{12, 13}), restarted.HoldsOf([]uint32{12, 13}))
	s.Equal(map[clicks.ProvinceID]string{1: "xb"}, restarted.Fortresses())
}

func (s *testSuite) heldBy(account cpsession.AccountID, clock cptime.Clock) *inmemory_tile_storage.Storage {
	persistence := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{12: "de"})
	persistence.Hold(12, account)
	storage := inmemory_tile_storage.New(clicks.OneGround{Ground: clicks.GroundOf(borders)}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, persistence, cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{},
		clock, slog.New(slog.DiscardHandler))
	s.Require().NoError(storage.Load(context.Background(), clicks.WorldStage))
	return storage
}

func (s *testSuite) TestAMoveWaitsOnlyForThePlaysOfItsAccountBegunBeforeItWasRead() {
	ana := cpsession.AccountID(uuid.New())
	clock := cptime.NewFixedClock(time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC))
	storage := s.heldBy(ana, clock)
	stale := storage.BeginPlay(ana.String())
	clock.Advance(time.Second)
	read := clock.Now()
	clock.Advance(time.Second)
	fresh := storage.BeginPlay(ana.String())
	defer fresh()
	clock.Advance(time.Second)

	moved, err := storage.MoveHeld(ana, "xb", read)

	s.Require().ErrorIs(err, clicks.ErrWorldBusy)
	s.Empty(moved)
	owner, _ := storage.Owner(12)
	s.Equal("de", owner)
	stale()
	moved, err = storage.MoveHeld(ana, "xb", read)
	s.Require().NoError(err, "a play begun after the move was read reads the new flag")
	s.Len(moved, 1)
}

func (s *testSuite) TestAPlayThatEndsLeavesTheEarlierPlaysOfItsAccountHoldingTheMove() {
	ana := cpsession.AccountID(uuid.New())
	clock := cptime.NewFixedClock(time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC))
	storage := s.heldBy(ana, clock)
	stale := storage.BeginPlay(ana.String())
	defer stale()
	clock.Advance(time.Second)
	read := clock.Now()
	storage.BeginPlay(ana.String())()

	moved, err := storage.MoveHeld(ana, "xb", read)

	s.Require().ErrorIs(err, clicks.ErrWorldBusy)
	s.Empty(moved)
}
