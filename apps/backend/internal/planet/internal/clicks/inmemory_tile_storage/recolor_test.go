package inmemory_tile_storage_test

import (
	"context"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func (s *testSuite) TestARecolorMovesEveryTileTheAccountHoldsToTheFlagWithItsShieldsAndItsHolder() {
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
	s.Equal(4, storage.HeldBy(ana))
	listener, _, err := storage.Subscribe(ctx)
	s.Require().NoError(err)

	first, err := storage.Recolor(ctx, ana, "xb", 3)
	s.Require().NoError(err)
	rest, err := storage.Recolor(ctx, ana, "xb", 3)
	s.Require().NoError(err)
	none, err := storage.Recolor(ctx, ana, "xb", 3)
	s.Require().NoError(err)

	s.Len(first, 3)
	s.Len(rest, 1)
	s.Empty(none, "every tile wears the flag already")
	s.Contains(append(first, rest...), clicks.Recolored{Tile: 12, Previous: "de", Shields: 2})
	for _, tile := range append([]uint32{12}, island...) {
		owner, _ := storage.Owner(tile)
		s.Equal("xb", owner, "tile %d", tile)
	}
	s.Equal(2, storage.Shields(12), "the shields stay")
	owner, _ := storage.Owner(13)
	s.Equal("it", owner, "another account's tile stays")
	s.Equal([]clicks.TileHold{{Tile: 12, Flag: "xb", Holder: ana}, {Tile: 13, Flag: "it", Holder: bob}},
		storage.HoldsOf([]uint32{12, 13}))
	s.Equal(4, storage.HeldBy(ana))
	s.Equal(map[clicks.ProvinceID]string{1: "xb"}, storage.Fortresses(), "the island it held whole is locked to the flag")
	update := *(<-listener).Update
	s.False(update.Clicked)
	s.Equal("xb", update.Value)
}
