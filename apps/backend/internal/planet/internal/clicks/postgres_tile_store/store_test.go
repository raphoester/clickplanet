package postgres_tile_store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/postgres_tile_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite
	db    *cppg.Postgres
	store *postgres_tile_store.Store
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "planet", migrations.FS)
	s.store = postgres_tile_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.Require().NoError(eras.Reseed(s.T().Context(), s.db))
}

func (s *testSuite) load() map[uint32]string {
	loaded := map[uint32]string{}
	s.Require().NoError(s.store.Load(context.Background(), clicks.World, func(tile inmemory_tile_storage.Tile) {
		loaded[tile.ID] = tile.Owner
	}))
	return loaded
}

func owned(owner string, ids ...uint32) []inmemory_tile_storage.Tile {
	tiles := make([]inmemory_tile_storage.Tile, len(ids))
	for i, id := range ids {
		tiles[i] = inmemory_tile_storage.Tile{ID: id, Owner: owner}
	}
	return tiles
}

func (s *testSuite) TestAnEmptyTableLoadsNothing() {
	s.Empty(s.load())
}

func (s *testSuite) TestSaveThenLoad() {
	ctx := context.Background()

	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, append(append(owned("fr", 0), owned("us", 7)...), owned("de", 257_948)...), nil, nil))

	s.Equal(map[uint32]string{0: "fr", 7: "us", 257_948: "de"}, s.load())
}

func (s *testSuite) TestSaveOverwritesAnOwnerAndDeletesAFreedTile() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, owned("fr", 1, 2, 3), nil, nil))

	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, append(owned("us", 1), owned("", 2, 4)...), nil, nil))

	s.Equal(map[uint32]string{1: "us", 3: "fr"}, s.load(),
		"a freed tile has no row, and freeing one that had none is not an error")
}

func (s *testSuite) TestSaveSpansChunks() {
	const count = 25_000
	ids := make([]uint32, count)
	for i := range ids {
		ids[i] = uint32(i)
	}

	s.Require().NoError(s.store.Save(context.Background(), clicks.WorldStage, owned("bg", ids...), nil, nil))

	s.Len(s.load(), count)
}

func (s *testSuite) TestAFailedSaveWritesNothing() {
	ctx := context.Background()

	ids := make([]uint32, 15_000)
	for i := range ids {
		ids[i] = uint32(i)
	}
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, owned("fr", 20_000), nil, nil))
	_, err := s.db.On(ctx).ExecContext(ctx, `ALTER TABLE tiles ADD CONSTRAINT not_bg_past_ten_thousand CHECK (id < 10000 OR country <> 'bg')`)
	s.Require().NoError(err)
	defer func() {
		_, err := s.db.On(ctx).ExecContext(ctx, `ALTER TABLE tiles DROP CONSTRAINT not_bg_past_ten_thousand`)
		s.Require().NoError(err)
	}()

	s.Require().Error(s.store.Save(ctx, clicks.WorldStage, owned("bg", ids...), nil, nil))

	s.Equal(map[uint32]string{20_000: "fr"}, s.load())
}

func (s *testSuite) TestShieldsAreKeptWithTheirTile() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{
		{ID: 1, Owner: "fr", Shields: 3},
		{ID: 2, Owner: "fr"},
	}, nil, nil))
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: 1, Owner: "fr", Shields: 2}}, nil, nil))

	shields := map[uint32]int{}
	s.Require().NoError(s.store.Load(ctx, clicks.World, func(tile inmemory_tile_storage.Tile) {
		shields[tile.ID] = tile.Shields
	}))
	s.Equal(map[uint32]int{1: 2, 2: 0}, shields)
}

func (s *testSuite) TestTheHolderIsKeptWithItsTile() {
	ctx := context.Background()
	ana := cpsession.AccountID(uuid.New())
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{
		{ID: 1, Owner: "fr", Holder: ana},
		{ID: 2, Owner: "fr", Holder: ana},
		{ID: 3, Owner: "de"},
	}, nil, nil))
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: 2, Owner: "fr"}}, nil, nil))

	holders := map[uint32]cpsession.AccountID{}
	s.Require().NoError(s.store.Load(ctx, clicks.World, func(tile inmemory_tile_storage.Tile) {
		holders[tile.ID] = tile.Holder
	}))
	s.Equal(map[uint32]cpsession.AccountID{1: ana, 2: cpsession.NoAccount, 3: cpsession.NoAccount}, holders)
}

func (s *testSuite) TestAProvinceLockIsKeptForItsMapAlone() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, nil, []inmemory_tile_storage.Province{
		{ID: 3, Asset: "provinces-a.bin", FortifiedBy: "fr"},
		{ID: 4, Asset: "provinces-a.bin", FortifiedBy: "de"},
		{ID: 3, Asset: "provinces-b.bin", FortifiedBy: "us"},
	}, nil))
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, nil, []inmemory_tile_storage.Province{
		{ID: 3, Asset: "provinces-a.bin", FortifiedBy: "bg"},
	}, nil))

	s.Equal(map[clicks.ProvinceID]string{3: "bg", 4: "de"}, s.provinces("provinces-a.bin"))
	s.Equal(map[clicks.ProvinceID]string{3: "us"}, s.provinces("provinces-b.bin"))
	s.Empty(s.provinces("provinces-c.bin"))
}

func (s *testSuite) provinces(asset string) map[clicks.ProvinceID]string {
	held := map[clicks.ProvinceID]string{}
	s.Require().NoError(s.store.LoadProvinces(context.Background(), clicks.World, asset,
		func(province clicks.ProvinceID, fortifiedBy string) { held[province] = fortifiedBy }))
	return held
}

func (s *testSuite) TestAStakeIsSavedWithItsTileAndClearedWithIt() {
	ctx := context.Background()
	pot := clicks.StakeID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e91"))
	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{
		{ID: 1, Owner: "fr", Stake: pot}, {ID: 2, Owner: "fr"},
	}, nil, nil))

	stakes := map[uint32]clicks.StakeID{}
	s.Require().NoError(s.store.Load(ctx, clicks.World, func(tile inmemory_tile_storage.Tile) { stakes[tile.ID] = tile.Stake }))
	s.Equal(map[uint32]clicks.StakeID{1: pot, 2: clicks.NoStake}, stakes)

	s.Require().NoError(s.store.Save(ctx, clicks.WorldStage, []inmemory_tile_storage.Tile{{ID: 1, Owner: "de"}}, nil, nil))
	s.Require().NoError(s.store.Load(ctx, clicks.World, func(tile inmemory_tile_storage.Tile) { stakes[tile.ID] = tile.Stake }))
	s.Equal(clicks.NoStake, stakes[1])
}
