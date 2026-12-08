package inmemory_tile_storage_test

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func (s *testSuite) TestAWaveFloodsInlandAsFarAsItsPowerAndTakesOffTheMinesAndTrapsItReaches() {
	ctx := context.Background()
	ground := clicks.LinkedGround(clicks.BordersOf(30), clicks.NewCapitals(map[string]uint32{}),
		[]clicks.Edge{{From: 1, To: 2}, {From: 2, To: 3}, {From: 3, To: 4}, {From: 4, To: 5}, {From: 5, To: 6}})
	storage := inmemory_tile_storage.New(clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "fr", 5: "fr", 6: "fr"}),
		cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{}, cptime.SystemClock{},
		slog.New(slog.DiscardHandler))
	s.Require().NoError(storage.Load(ctx, clicks.WorldStage))
	s.mined(storage, "fr", 2)
	s.trapped(storage, "fr", 3)

	blast, err := storage.Clear(ctx, clicks.Blast{CountryID: "de", Wave: &clicks.Wave{
		Reach: 1, Rings: 16, Depth: 4, Cap: 100, Coast: []clicks.Landfall{{Tile: 1, Arc: 0.1}},
	}})
	s.Require().NoError(err)

	s.Equal([]uint32{1, 2, 3}, blast.Cleared, "4 tiles inland, the fourth held by nobody")
	s.Len(blast.Wave.Hits, 4)
	s.Empty(s.minesOf(storage, "fr"))
	s.Empty(s.trapsOf(storage, "fr"))
	owner, _ := storage.Owner(5)
	s.Equal("fr", owner)
}
