package inmemory_tile_storage_test

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	equatorTiles = 12
	testBoard    = clicks.BoardName("test-board")
	someArena    = clicks.MapID("some-arena")
)

var (
	held      = clicks.LockID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e01"))
	otherHeld = clicks.LockID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e02"))
	handed    = clicks.TransferID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e03"))
	holder    = cpsession.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e11"))
	other     = cpsession.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e12"))
)

func equator() []clicks.Pin {
	pins := make([]clicks.Pin, equatorTiles)
	for i := range pins {
		pins[i] = clicks.Pin{Longitude: float64(i+1) * 10}
	}
	return pins
}

func (s *testSuite) onTheEquator(persistence *inmemory_tile_storage.MemoryPersistence) *inmemory_tile_storage.Storage {
	ground := clicks.PlacedGround(clicks.BordersOf(equatorTiles, []uint32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}),
		clicks.NewCapitals(map[string]uint32{}), equator(), nil)
	storage := inmemory_tile_storage.New(clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, persistence, cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{},
		cptime.SystemClock{}, slog.New(slog.DiscardHandler))
	s.Require().NoError(storage.Load(context.Background(), clicks.WorldStage))
	return storage
}

func heldBy(account cpsession.AccountID, flag string, tiles ...uint32) *inmemory_tile_storage.MemoryPersistence {
	rows := map[uint32]string{}
	for _, tile := range tiles {
		rows[tile] = flag
	}
	persistence := inmemory_tile_storage.NewMemoryPersistence(rows)
	for _, tile := range tiles {
		persistence.Hold(tile, account)
	}
	return persistence
}

func (s *testSuite) tileOf(storage *inmemory_tile_storage.Storage, id uint32) clicks.TileSnapshot {
	var (
		tile clicks.Tile
		read error
	)
	s.Require().NoError(storage.Claim(context.Background(), func(tiles clicks.Claimable) error {
		tile, read = tiles.Tile(id)
		return nil
	}))
	s.Require().NoError(read)
	return tile.TakeSnapshot()
}

func (s *testSuite) locked(storage *inmemory_tile_storage.Storage, lock clicks.LockID, account cpsession.AccountID, tiles ...uint32) {
	s.Require().NoError(storage.Lock(lock, account, testBoard, tiles))
}

func transferNow(ctx context.Context, _ clicks.Stage, _ []clicks.Given, save func(context.Context) error) error {
	return save(ctx)
}

func (s *testSuite) TestALockFreezesTheTilesItNamesAndTellsIt() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2, 3, 6))
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)

	s.Require().NoError(storage.Lock(held, holder, testBoard, []uint32{6, 2, 3}))

	for _, tile := range []uint32{2, 3, 6} {
		s.Equal(held, s.tileOf(storage, tile).Lock)
	}
	s.Equal(clicks.NoLock, s.tileOf(storage, 1).Lock)
	change := <-changes
	s.Equal(before.Seq+1, change.Version.Seq)
	s.Equal(clicks.Locking{Lock: held, Tiles: []uint32{2, 3, 6}}, *change.Locking)
}

func (s *testSuite) TestALockOfATileTheHolderDoesNotHoldIsRefusedAndLocksNothing() {
	persistence := heldBy(holder, "fr", 1, 2)
	persistence.Hold(3, other)
	storage := s.onTheEquator(persistence)

	err := storage.Lock(held, holder, testBoard, []uint32{1, 3})

	s.Require().ErrorIs(err, clicks.ErrNotHeld)
	s.Equal(clicks.NoLock, s.tileOf(storage, 1).Lock)
	s.Require().ErrorIs(storage.Lock(held, holder, testBoard, []uint32{1, 12}), clicks.ErrNotHeld, "an empty tile")
}

func (s *testSuite) TestALockOfALockedTileIsRefused() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, otherHeld, holder, 1)

	err := storage.Lock(held, holder, testBoard, []uint32{1, 2})

	s.Require().ErrorIs(err, clicks.ErrLockedAgain)
	s.Equal(clicks.NoLock, s.tileOf(storage, 2).Lock)
}

func (s *testSuite) TestTheSameLockTwiceChangesNothingAndOtherTilesAreRefused() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2, 3))
	s.locked(storage, held, holder, 1, 2)

	s.Require().NoError(storage.Lock(held, holder, testBoard, []uint32{2, 1}))
	s.Require().ErrorIs(storage.Lock(held, holder, testBoard, []uint32{1, 2, 3}), clicks.ErrLockHeld)
	s.Equal(clicks.NoLock, s.tileOf(storage, 3).Lock)
}

func (s *testSuite) TestALockForAnotherBoardIsRefused() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1))

	err := storage.Lock(held, holder, "earth-0", []uint32{1})

	s.Require().ErrorIs(err, clicks.ErrOtherBoard)
}

func (s *testSuite) TestHeldTilesComeNearestFirstAndSkipLockedOnes() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 3, 5, 8, 12))

	nearest, _, err := storage.HeldNearest(holder, 6)
	s.Require().NoError(err)
	s.Equal([]uint32{5, 8, 3, 1, 12}, nearest)

	s.locked(storage, held, holder, 5)
	nearest, _, err = storage.HeldNearest(holder, 6)
	s.Require().NoError(err)
	s.Equal([]uint32{8, 3, 1, 12}, nearest)
}

func (s *testSuite) TestNoLockIsTakenWhileAnArenaPlays() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1)
	_, err := storage.Blank(ctx, someArena.On(clicks.TestBoard), noStart, nil, opens(true))
	s.Require().NoError(err)

	s.Require().ErrorIs(storage.Lock(otherHeld, holder, testBoard, []uint32{2}), clicks.ErrLocksOffMap)
	_, err = storage.Unlock(held)
	s.Require().ErrorIs(err, clicks.ErrLocksOffMap)
	_, err = storage.Transfer(ctx, handed, []clicks.LockID{held}, testBoard, nil, transferNow)
	s.Require().ErrorIs(err, clicks.ErrLocksOffMap)
}

func (s *testSuite) TestALockOfTheWorldWaitsUnderAnArenaAndIsThereAgainAfter() {
	ctx := context.Background()
	persistence := heldBy(holder, "fr", 1, 2)
	storage := s.onTheEquator(persistence)
	s.locked(storage, held, holder, 1)
	_, err := storage.Blank(ctx, someArena.On(clicks.TestBoard), noStart, nil, opens(true))
	s.Require().NoError(err)

	put, err := storage.PutBack(ctx, someArena, clicks.WorldStage, keeps(true))
	s.Require().NoError(err)
	s.Require().True(put)

	s.Equal(held, s.tileOf(storage, 1).Lock)
	s.Equal(map[uint32]clicks.LockID{1: held}, persistence.StoredLocks())
}

func (s *testSuite) TestALockIsFlushedWithItsTileAndReadAgainAtBoot() {
	ctx := context.Background()
	persistence := heldBy(holder, "fr", 1, 2)
	storage := s.onTheEquator(persistence)
	s.locked(storage, held, holder, 1)

	s.Require().NoError(storage.Flush(ctx))
	booted := s.onTheEquator(persistence)

	s.Equal(map[uint32]clicks.LockID{1: held}, persistence.StoredLocks())
	s.Equal(held, s.tileOf(booted, 1).Lock)
	freed, err := booted.Unlock(held)
	s.Require().NoError(err)
	s.Equal([]uint32{1}, freed, "a lock read at boot is the same lock")
}

func (s *testSuite) TestAClickOnALockedTileIsRefused() {
	ctx := cpctx.AddAccountToContext(context.Background(), other.String())
	storage := s.onTheEquator(heldBy(holder, "fr", 1))
	s.locked(storage, held, holder, 1)

	_, err := clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, 1, "de")

	s.Require().ErrorIs(err, clicks.ErrLocked)
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
}

func (s *testSuite) TestAWriteThatDoesNotRefuseLeavesALockedTileAsItIs() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1)

	s.Require().NoError(storage.Set(ctx, 1, "de"))
	s.Require().NoError(storage.Enclose(ctx, clicks.Enclosure{Country: "de"}, func(tiles clicks.Claimable) error {
		return tiles.Set(ctx, clicks.TileSnapshot{ID: 1, Owner: "de"}.Restore())
	}))

	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: holder, Lock: held}, s.tileOf(storage, 1))
}

func (s *testSuite) TestABombLeavesALockedTile() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1)

	blast, err := storage.Clear(ctx, clicks.Blast{Tile: 1, CountryID: "de", Point: clicks.Pin{Longitude: 10}.Point(), Radius: 1})

	s.Require().NoError(err)
	s.NotContains(blast.Cleared, uint32(1))
	s.NotContains(blast.Struck, uint32(1))
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
}

func (s *testSuite) TestAShieldIsNotPlacedOnALockedTile() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1))
	s.locked(storage, held, holder, 1)

	_, err := storage.Shield(context.Background(), 1, "fr", 10, clicks.PlacementID{})

	s.Require().ErrorIs(err, clicks.ErrLocked)
	s.Zero(storage.Shields(1))
}

func (s *testSuite) TestARevertLeavesALockedTile() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1)

	restored, err := storage.Restore(context.Background(), []clicks.Restoration{
		{Tile: 1, From: "fr", To: "de"}, {Tile: 2, From: "fr", To: "de"},
	})

	s.Require().NoError(err)
	s.Equal(1, restored)
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
}

func (s *testSuite) TestASeasonalMoveLeavesALockedTile() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1)
	commit := func(ctx context.Context, _ clicks.Stage, _ []clicks.Recolored, save func(context.Context) error) error {
		return save(ctx)
	}

	moved, err := storage.Recolor(context.Background(), holder, "de", time.Now().Add(time.Minute), commit)

	s.Require().NoError(err)
	s.Equal(1, moved)
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
	owner, _ = storage.Owner(2)
	s.Equal("de", owner)
}

func (s *testSuite) TestAKnockOutLeavesTheLockedTilesOfTheFlagOut() {
	ctx := context.Background()
	persistence := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{island[0]: "fr", 5: "fr", 6: "fr"})
	persistence.Hold(5, holder)
	storage := s.withCapitals(persistence)
	s.locked(storage, held, holder, 5)

	impact, err := clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, island[0], "de")

	s.Require().NoError(err)
	s.Require().NotNil(impact.KnockedOut)
	s.Equal([]uint32{6}, impact.KnockedOut.Cleared)
	owner, _ := storage.Owner(5)
	s.Equal("fr", owner)
}

func (s *testSuite) TestACutOffLeavesALockedTile() {
	ctx := context.Background()
	persistence := franceInTheCorridor()
	persistence.Hold(5, holder)
	storage := s.inTheCorridor(persistence, clicks.CapitalRules{CutOff: true})
	s.locked(storage, held, holder, 5)

	impact, err := clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, 3, "de")

	s.Require().NoError(err)
	s.Require().NotNil(impact.CutOff)
	s.Equal([]uint32{4, 6}, impact.CutOff.Cleared)
	owner, _ := storage.Owner(5)
	s.Equal("fr", owner)
}

func (s *testSuite) TestAnUnlockFreesTheTilesAndChangesNothingElse() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1, 2)
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)

	freed, err := storage.Unlock(held)

	s.Require().NoError(err)
	s.Equal([]uint32{1, 2}, freed)
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: holder}, s.tileOf(storage, 1))
	change := <-changes
	s.Equal(before.Seq+1, change.Version.Seq)
	s.Equal(clicks.Unlocking{Lock: held, Tiles: []uint32{1, 2}}, *change.Unlocking)
	_, err = clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, 1, "de")
	s.Require().NoError(err)
	again, err := storage.Unlock(held)
	s.Require().NoError(err)
	s.Empty(again)
}

func (s *testSuite) TestATransferMovesItsItemsAndFreesEveryTileOfItsLocks() {
	ctx := context.Background()
	persistence := heldBy(holder, "fr", 1, 2, 3)
	persistence.Shield(2, 3)
	s.Require().NoError(persistence.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{
		{ID: 7, Owner: "de", Holder: other}, {ID: 8, Owner: "de", Holder: other},
	}, nil, nil))
	storage := s.onTheEquator(persistence)
	s.locked(storage, held, holder, 1, 2, 3)
	s.locked(storage, otherHeld, other, 7, 8)
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)
	items := []clicks.Handover{
		{Tile: 3, To: other, Country: "de"},
		{Tile: 2, To: other, Country: "de"},
		{Tile: 1, To: holder, Country: "de"},
		{Tile: 7, To: other, Country: "de"},
	}

	given, err := storage.Transfer(ctx, handed, []clicks.LockID{held, otherHeld}, testBoard, items, transferNow)

	s.Require().NoError(err)
	s.Equal([]clicks.Given{
		{From: holder, To: other, Country: "de", Tiles: []clicks.Recolored{{Tile: 3, Previous: "fr"}, {Tile: 2, Previous: "fr", Shields: 3}}},
		{From: holder, To: holder, Country: "de", Tiles: []clicks.Recolored{{Tile: 1, Previous: "fr"}}},
	}, given, "a tile its holder keeps under its flag gives nothing")
	s.Equal(clicks.TileSnapshot{ID: 2, Owner: "de", Shields: 3, Holder: other}, s.tileOf(storage, 2))
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "de", Holder: holder}, s.tileOf(storage, 1))
	s.Equal(clicks.TileSnapshot{ID: 8, Owner: "de", Holder: other}, s.tileOf(storage, 8), "a tile no item names is only freed")

	updates := <-changes
	s.Len(updates.Updates, 3)
	s.Equal(before.Seq+3, updates.Version.Seq)
	transferred := <-changes
	s.Equal(before.Seq+4, transferred.Version.Seq)
	s.Equal(clicks.Transferred{Transfer: handed, Freed: []uint32{1, 2, 3, 7, 8}}, *transferred.Transferred)
	s.Empty(persistence.StoredLocks(), "the rows are kept in the transfer's commit")
	s.Equal("de", persistence.Stored()[3])

	again, err := storage.Transfer(ctx, handed, []clicks.LockID{held}, testBoard, nil, transferNow)
	s.Require().NoError(err)
	s.Empty(again, "a lock transferred is gone from the map")
}

func (s *testSuite) TestATransferOfATileOutsideItsLocksChangesNothing() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2))
	s.locked(storage, held, holder, 1)

	_, err := storage.Transfer(context.Background(), handed, []clicks.LockID{held}, testBoard,
		[]clicks.Handover{{Tile: 2, To: other, Country: "de"}}, transferNow)

	s.Require().ErrorIs(err, clicks.ErrNotInLocks)
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: holder, Lock: held}, s.tileOf(storage, 1))
}

func (s *testSuite) TestATileTransferredTwiceIsRefused() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1))
	s.locked(storage, held, holder, 1)

	_, err := storage.Transfer(context.Background(), handed, []clicks.LockID{held}, testBoard,
		[]clicks.Handover{{Tile: 1, To: other, Country: "de"}, {Tile: 1, To: holder, Country: "de"}}, transferNow)

	s.Require().ErrorIs(err, clicks.ErrTransferTwice)
}

func (s *testSuite) TestATransferWhoseCommitFailsMovesNothingAndTellsNothing() {
	ctx := context.Background()
	persistence := heldBy(holder, "fr", 1, 2)
	storage := s.onTheEquator(persistence)
	s.locked(storage, held, holder, 1, 2)
	s.Require().NoError(storage.Flush(ctx))
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)
	items := []clicks.Handover{{Tile: 1, To: other, Country: "de"}, {Tile: 2, To: other, Country: "de"}}
	var asked []clicks.Given

	_, err = storage.Transfer(ctx, handed, []clicks.LockID{held}, testBoard, items,
		func(ctx context.Context, _ clicks.Stage, given []clicks.Given, save func(context.Context) error) error {
			asked = given
			s.Require().NoError(save(ctx))
			return context.Canceled
		})

	s.Require().ErrorIs(err, context.Canceled)
	s.Equal([]clicks.Given{{From: holder, To: other, Country: "de", Tiles: []clicks.Recolored{{Tile: 1, Previous: "fr"}, {Tile: 2, Previous: "fr"}}}}, asked)
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: holder, Lock: held}, s.tileOf(storage, 1))
	s.Equal(before, storage.Version())
	s.Empty(changes)
	given, err := storage.Transfer(ctx, handed, []clicks.LockID{held}, testBoard, items, transferNow)
	s.Require().NoError(err)
	s.Len(given, 1, "the lock is still there, so a retry transfers it")
}

func (s *testSuite) TestATransferWaitsWhileAMoveHoldsTheWorld() {
	storage := s.onTheEquator(heldBy(holder, "fr", 1, 2, 3))
	s.locked(storage, held, holder, 1, 2)
	var inner error
	moving := func(ctx context.Context, _ clicks.Stage, _ []clicks.Recolored, save func(context.Context) error) error {
		_, inner = storage.Transfer(ctx, handed, []clicks.LockID{held}, testBoard, nil, transferNow)
		return save(ctx)
	}

	_, err := storage.Recolor(context.Background(), holder, "de", time.Now().Add(time.Minute), moving)

	s.Require().NoError(err)
	s.Require().ErrorIs(inner, clicks.ErrWorldBusy)
}

func (s *testSuite) TestAProvinceSaysWhoHoldsItsTilesForWhichFlag() {
	persistence := heldBy(holder, "fr", 1, 2)
	persistence.Hold(3, other)
	storage := s.onTheEquator(persistence)
	s.Require().NoError(storage.Set(context.Background(), 4, "de"))

	holdings, _, known := storage.ProvinceHoldings(1)

	s.True(known)
	s.ElementsMatch([]clicks.Holding{{Account: holder, Flag: "fr", Tiles: 2}}, holdings)
	_, _, known = storage.ProvinceHoldings(9)
	s.False(known)
}
