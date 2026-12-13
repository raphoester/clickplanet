package inmemory_tile_storage_test

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const equatorTiles = 12

var (
	pot      = clicks.StakeID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e01"))
	otherPot = clicks.StakeID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e02"))
	staker   = cpsession.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e11"))
	rival    = cpsession.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e12"))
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

func (s *testSuite) TestAStakeTakesTheAccountsTilesNearestItsEpicentre() {
	persistence := heldBy(staker, "fr", 1, 2, 3, 6, 9)
	persistence.Hold(5, rival)
	storage := s.onTheEquator(persistence)

	staked, err := storage.Stake(pot, staker, 5, 3)

	s.Require().NoError(err)
	s.Equal([]uint32{6, 3, 2}, staked)
	for _, tile := range staked {
		s.Equal(pot, s.tileOf(storage, tile).Stake)
	}
	s.Equal(clicks.NoStake, s.tileOf(storage, 1).Stake)
}

func (s *testSuite) TestAStakeAboveTheHoldingsIsRefusedAndHoldsNothing() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))

	_, err := storage.Stake(pot, staker, 1, 3)

	s.Require().ErrorIs(err, clicks.ErrTooFewTiles)
	for _, tile := range []uint32{1, 2} {
		s.Equal(clicks.NoStake, s.tileOf(storage, tile).Stake)
	}
}

func (s *testSuite) TestAStakeSkipsTheTilesOfAnotherStake() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2, 3, 4))
	first, err := storage.Stake(otherPot, staker, 1, 2)
	s.Require().NoError(err)

	second, err := storage.Stake(pot, staker, 1, 2)

	s.Require().NoError(err)
	s.Equal([]uint32{1, 2}, first)
	s.Equal([]uint32{3, 4}, second)
	held, _, err := storage.HeldNearest(staker, 1)
	s.Require().NoError(err)
	s.Empty(held, "the preview skips staked tiles too")
}

func (s *testSuite) TestTheSameBetTwiceStakesTheSameTiles() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2, 3))
	first, err := storage.Stake(pot, staker, 2, 2)
	s.Require().NoError(err)

	second, err := storage.Stake(pot, staker, 2, 2)

	s.Require().NoError(err)
	s.Equal(first, second)
}

func (s *testSuite) TestThePreviewAndTheStakeShareOneOrder() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 3, 5, 8, 12))

	preview, _, err := storage.HeldNearest(staker, 6)
	s.Require().NoError(err)
	staked, err := storage.Stake(pot, staker, 6, 5)
	s.Require().NoError(err)

	s.Equal(preview, staked)
	s.Equal([]uint32{5, 8, 3, 1, 12}, staked)
}

func (s *testSuite) TestNoStakeIsTakenWhileAnArenaPlays() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)
	_, err = storage.Blank(ctx, battle.On(clicks.TestBoard), noStart, nil, opens(true))
	s.Require().NoError(err)

	_, err = storage.Stake(otherPot, staker, 1, 1)
	s.Require().ErrorIs(err, clicks.ErrStakesOffMap)
	_, err = storage.Unstake(pot)
	s.Require().ErrorIs(err, clicks.ErrStakesOffMap)
	_, err = storage.Settle(context.Background(), pot, "de", func(clicks.Positions, []uint32) ([]clicks.Award, error) { return nil, nil }, settleNow)
	s.Require().ErrorIs(err, clicks.ErrStakesOffMap)
}

func (s *testSuite) TestAStakeOfTheWorldWaitsUnderAnArenaAndIsThereAgainAfter() {
	ctx := context.Background()
	persistence := heldBy(staker, "fr", 1, 2)
	storage := s.onTheEquator(persistence)
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)
	_, err = storage.Blank(ctx, battle.On(clicks.TestBoard), noStart, nil, opens(true))
	s.Require().NoError(err)

	put, err := storage.PutBack(ctx, battle, clicks.WorldStage, keeps(true))
	s.Require().NoError(err)
	s.Require().True(put)

	s.Equal(pot, s.tileOf(storage, 1).Stake)
	s.Equal(map[uint32]clicks.StakeID{1: pot}, persistence.StoredStakes())
}

func (s *testSuite) TestAStakeIsFlushedWithItsTileAndReadAgainAtBoot() {
	ctx := context.Background()
	persistence := heldBy(staker, "fr", 1, 2)
	storage := s.onTheEquator(persistence)
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)

	s.Require().NoError(storage.Flush(ctx))
	booted := s.onTheEquator(persistence)

	s.Equal(map[uint32]clicks.StakeID{1: pot}, persistence.StoredStakes())
	s.Equal(pot, s.tileOf(booted, 1).Stake)
	released, err := booted.Unstake(pot)
	s.Require().NoError(err)
	s.Equal([]uint32{1}, released, "a stake read at boot is the same stake")
}

func (s *testSuite) TestAClickOnAStakedTileIsRefused() {
	ctx := cpctx.AddAccountToContext(context.Background(), rival.String())
	storage := s.onTheEquator(heldBy(staker, "fr", 1))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)

	_, err = clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, 1, "de")

	s.Require().ErrorIs(err, clicks.ErrStaked)
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
}

func (s *testSuite) TestAWriteThatDoesNotRefuseLeavesAStakedTileAsItIs() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)

	s.Require().NoError(storage.Set(ctx, 1, "de"))
	s.Require().NoError(storage.Enclose(ctx, clicks.Enclosure{Country: "de"}, func(tiles clicks.Claimable) error {
		return tiles.Set(ctx, clicks.TileSnapshot{ID: 1, Owner: "de"}.Restore())
	}))

	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: staker, Stake: pot}, s.tileOf(storage, 1))
}

func (s *testSuite) TestABombLeavesAStakedTile() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)

	blast, err := storage.Clear(ctx, clicks.Blast{Tile: 1, CountryID: "de", Point: clicks.Pin{Longitude: 10}.Point(), Radius: 1})

	s.Require().NoError(err)
	s.NotContains(blast.Cleared, uint32(1))
	s.NotContains(blast.Struck, uint32(1))
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
}

func (s *testSuite) TestAShieldIsNotPlacedOnAStakedTile() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)

	_, err = storage.Shield(context.Background(), 1, "fr", 10, clicks.PlacementID{})

	s.Require().ErrorIs(err, clicks.ErrStaked)
	s.Zero(storage.Shields(1))
}

func (s *testSuite) TestARevertLeavesAStakedTile() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)

	restored, err := storage.Restore(context.Background(), []clicks.Restoration{
		{Tile: 1, From: "fr", To: "de"}, {Tile: 2, From: "fr", To: "de"},
	})

	s.Require().NoError(err)
	s.Equal(1, restored)
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
}

func (s *testSuite) TestASeasonalMoveLeavesAStakedTile() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 1)
	s.Require().NoError(err)
	commit := func(ctx context.Context, _ clicks.Stage, _ []clicks.Recolored, save func(context.Context) error) error {
		return save(ctx)
	}

	moved, err := storage.Recolor(context.Background(), staker, "de", time.Now().Add(time.Minute), commit)

	s.Require().NoError(err)
	s.Equal(1, moved)
	owner, _ := storage.Owner(1)
	s.Equal("fr", owner)
	owner, _ = storage.Owner(2)
	s.Equal("de", owner)
}

func (s *testSuite) TestAKnockOutLeavesTheStakedTilesOfTheFlagOut() {
	ctx := context.Background()
	persistence := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{island[0]: "fr", 5: "fr", 6: "fr"})
	persistence.Hold(5, staker)
	storage := s.withCapitals(persistence)
	_, err := storage.Stake(pot, staker, 5, 1)
	s.Require().NoError(err)

	impact, err := clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, island[0], "de")

	s.Require().NoError(err)
	s.Require().NotNil(impact.KnockedOut)
	s.Equal([]uint32{6}, impact.KnockedOut.Cleared)
	owner, _ := storage.Owner(5)
	s.Equal("fr", owner)
}

func (s *testSuite) TestACutOffLeavesAStakedTile() {
	ctx := context.Background()
	persistence := franceInTheCorridor()
	persistence.Hold(5, staker)
	storage := s.inTheCorridor(persistence, clicks.CapitalRules{CutOff: true})
	_, err := storage.Stake(pot, staker, 5, 1)
	s.Require().NoError(err)

	impact, err := clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, 3, "de")

	s.Require().NoError(err)
	s.Require().NotNil(impact.CutOff)
	s.Equal([]uint32{4, 6}, impact.CutOff.Cleared)
	owner, _ := storage.Owner(5)
	s.Equal("fr", owner)
}

func (s *testSuite) TestAReleaseUnfreezesTheTilesAndChangesNothingElse() {
	ctx := context.Background()
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 2)
	s.Require().NoError(err)
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)

	released, err := storage.Unstake(pot)

	s.Require().NoError(err)
	s.Equal([]uint32{1, 2}, released)
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: staker}, s.tileOf(storage, 1))
	change := <-changes
	s.Require().NotNil(change.Unstaking)
	s.Equal(before.Seq+1, change.Version.Seq)
	s.Equal(clicks.Unstaking{Stake: pot, Tiles: []uint32{1, 2}}, *change.Unstaking)
	_, err = clicks.NewClaiming(storage, tenShields, clicks.NewSnareLog()).Click(ctx, 1, "de")
	s.Require().NoError(err)
	again, err := storage.Unstake(pot)
	s.Require().NoError(err)
	s.Empty(again)
}

func (s *testSuite) TestASettlementGivesTheLosersTilesToTheReceiversAndUnfreezesTheWinnersOwn() {
	ctx := context.Background()
	persistence := heldBy(staker, "fr", 1, 2, 3)
	for _, tile := range []uint32{7, 8} {
		persistence.Hold(tile, rival)
	}
	persistence.Shield(2, 3)
	rows := map[uint32]string{7: "de", 8: "de"}
	for tile, flag := range rows {
		s.Require().NoError(persistence.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: tile, Owner: flag, Holder: rival}}, nil, nil))
	}
	storage := s.onTheEquator(persistence)
	_, err := storage.Stake(pot, staker, 2, 3)
	s.Require().NoError(err)
	_, err = storage.Stake(pot, rival, 7, 2)
	s.Require().NoError(err)
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)
	var asked []uint32
	divide := func(_ clicks.Positions, losers []uint32) ([]clicks.Award, error) {
		asked = slices.Clone(losers)
		return []clicks.Award{{Account: rival, Tiles: []uint32{3, 2}}, {Account: staker, Tiles: []uint32{1}}}, nil
	}

	won, err := storage.Settle(context.Background(), pot, "de", divide, settleNow)

	s.Require().NoError(err)
	s.ElementsMatch([]uint32{1, 2, 3}, asked)
	s.Equal([]clicks.Won{
		{Account: rival, Tiles: []clicks.Recolored{{Tile: 3, Previous: "fr"}, {Tile: 2, Previous: "fr", Shields: 3}}},
		{Account: staker, Tiles: []clicks.Recolored{{Tile: 1, Previous: "fr"}}},
	}, won)
	s.Equal(clicks.TileSnapshot{ID: 2, Owner: "de", Shields: 3, Holder: rival}, s.tileOf(storage, 2))
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "de", Holder: staker}, s.tileOf(storage, 1))
	s.Equal(clicks.TileSnapshot{ID: 7, Owner: "de", Holder: rival}, s.tileOf(storage, 7), "the winners keep their own")

	updates := <-changes
	s.Len(updates.Updates, 3)
	s.Equal(before.Seq+3, updates.Version.Seq)
	settled := <-changes
	s.Require().NotNil(settled.Settlement)
	s.Equal(before.Seq+4, settled.Version.Seq)
	s.Equal(pot, settled.Settlement.Stake)
	s.Equal("de", settled.Settlement.Country)
	s.ElementsMatch([]uint32{7, 8}, settled.Settlement.Kept)

	s.Empty(persistence.StoredStakes(), "the rows are kept in the settlement's commit")
	s.Equal("de", persistence.Stored()[3])
	again, err := storage.Settle(context.Background(), pot, "de", divide, settleNow)
	s.Require().NoError(err)
	s.Empty(again, "a stake settled is gone from the map")
}

func (s *testSuite) TestASettlementWhoseAwardsDoNotMatchTheLosersChangesNothing() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2))
	_, err := storage.Stake(pot, staker, 1, 2)
	s.Require().NoError(err)

	_, err = storage.Settle(context.Background(), pot, "de", func(clicks.Positions, []uint32) ([]clicks.Award, error) {
		return []clicks.Award{{Account: rival, Tiles: []uint32{1}}}, nil
	}, settleNow)

	s.Require().ErrorIs(err, clicks.ErrAwardsMismatch)
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: staker, Stake: pot}, s.tileOf(storage, 1))
}

func (s *testSuite) TestAProvinceSaysWhoHoldsItsTilesForWhichFlag() {
	persistence := heldBy(staker, "fr", 1, 2)
	persistence.Hold(3, rival)
	storage := s.onTheEquator(persistence)
	s.Require().NoError(storage.Set(context.Background(), 4, "de"))

	holdings, _, known := storage.ProvinceHoldings(1)

	s.True(known)
	s.ElementsMatch([]clicks.Holding{{Account: staker, Flag: "fr", Tiles: 2}}, holdings)
	_, _, known = storage.ProvinceHoldings(9)
	s.False(known)
}

func settleNow(ctx context.Context, _ clicks.Stage, _ []clicks.Won, save func(context.Context) error) error {
	return save(ctx)
}

func (s *testSuite) TestASettlementWhoseCommitFailsMovesNothingAndTellsNothing() {
	ctx := context.Background()
	persistence := heldBy(staker, "fr", 1, 2)
	storage := s.onTheEquator(persistence)
	_, err := storage.Stake(pot, staker, 1, 2)
	s.Require().NoError(err)
	s.Require().NoError(storage.Flush(ctx))
	changes, before, err := storage.Subscribe(ctx)
	s.Require().NoError(err)
	divide := func(clicks.Positions, []uint32) ([]clicks.Award, error) {
		return []clicks.Award{{Account: rival, Tiles: []uint32{1, 2}}}, nil
	}
	var asked []clicks.Won

	_, err = storage.Settle(ctx, pot, "de", divide, func(ctx context.Context, _ clicks.Stage, won []clicks.Won, save func(context.Context) error) error {
		asked = won
		s.Require().NoError(save(ctx))
		return context.Canceled
	})

	s.Require().ErrorIs(err, context.Canceled)
	s.Equal([]clicks.Won{{Account: rival, Tiles: []clicks.Recolored{{Tile: 1, Previous: "fr"}, {Tile: 2, Previous: "fr"}}}}, asked)
	s.Equal(clicks.TileSnapshot{ID: 1, Owner: "fr", Holder: staker, Stake: pot}, s.tileOf(storage, 1))
	s.Equal(before, storage.Version())
	s.Empty(changes)
	won, err := storage.Settle(ctx, pot, "de", divide, settleNow)
	s.Require().NoError(err)
	s.Len(won, 1, "the stake is still open, so a retry settles it")
}

func (s *testSuite) TestASettlementWaitsWhileAMoveHoldsTheWorld() {
	storage := s.onTheEquator(heldBy(staker, "fr", 1, 2, 3))
	_, err := storage.Stake(pot, staker, 1, 2)
	s.Require().NoError(err)
	divide := func(clicks.Positions, []uint32) ([]clicks.Award, error) {
		return []clicks.Award{{Account: rival, Tiles: []uint32{1, 2}}}, nil
	}
	var inner error
	moving := func(ctx context.Context, _ clicks.Stage, _ []clicks.Recolored, save func(context.Context) error) error {
		_, inner = storage.Settle(ctx, pot, "de", divide, settleNow)
		return save(ctx)
	}

	_, err = storage.Recolor(context.Background(), staker, "de", time.Now().Add(time.Minute), moving)

	s.Require().NoError(err)
	s.Require().ErrorIs(inner, clicks.ErrWorldBusy)
}
