package inmemory_tile_storage_test

import (
	"context"
	"time"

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
	held, all, world := storage.HeldFor(ana)
	s.Equal(4, held)
	s.Empty(all)
	s.True(world)
	listener, _, err := storage.Subscribe(ctx)
	s.Require().NoError(err)

	until := time.Now().Add(5 * time.Second)
	_, err = storage.Recolor(ctx, ana, "xb", until, func(context.Context, clicks.Stage, []clicks.Recolored, func(context.Context) error) error {
		return context.Canceled
	})
	s.Require().ErrorIs(err, context.Canceled)
	before, _ := storage.Owner(12)
	s.Equal("de", before)
	var moved []clicks.Recolored
	commit := func(ctx context.Context, _ clicks.Stage, tiles []clicks.Recolored, save func(context.Context) error) error {
		moved = tiles
		return save(ctx)
	}
	n, err := storage.Recolor(ctx, ana, "xb", until, commit)
	s.Require().NoError(err)
	s.Equal(4, n)
	none, err := storage.Recolor(ctx, ana, "xb", until, commit)
	s.Require().NoError(err)
	s.Zero(none)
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
	held, all, world = storage.HeldFor(ana)
	s.Equal(4, held)
	s.Equal("xb", all)
	s.True(world)
	s.Equal(map[clicks.ProvinceID]string{1: "xb"}, storage.Fortresses(), "the island it held whole is locked to the flag")
	change := <-listener
	s.Require().Len(change.Updates, 4)
	update := change.Updates[0]
	s.False(update.Clicked)
	s.Equal("xb", update.Value)
	restarted := s.loadedOn(inmemory_tile_storage.Config{}, persistence)
	s.Equal(2, restarted.Shields(12))
	s.Equal(storage.HoldsOf([]uint32{12, 13}), restarted.HoldsOf([]uint32{12, 13}))
}
