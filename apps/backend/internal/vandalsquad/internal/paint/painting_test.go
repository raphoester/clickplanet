package paint_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/paint"
)

var (
	noon = time.Date(2026, 11, 6, 20, 0, 0, 0, time.UTC)
	ana  = cpsession.AccountID(uuid.MustParse("01900000-0000-7000-8000-000000000001"))
	bob  = cpsession.AccountID(uuid.MustParse("01900000-0000-7000-8000-000000000002"))
)

func TestEachFlagsTilesAreItsPaintingWhoeverTookThem(t *testing.T) {
	takes := []paint.Take{
		{Account: ana, Tile: 3, Flag: "ro", At: noon},
		{Account: bob, Tile: 1, Flag: "ro", At: noon},
		{Account: ana, Tile: 2, Flag: "ro", At: noon},
		{Account: ana, Tile: 9, Flag: "fr", At: noon},
		{Account: bob, Tile: 4, Flag: "cz", At: noon},
	}

	assert.Equal(t, []paint.Painting{
		{Flag: "cz", Tiles: map[drawings.TileID]cpsession.AccountID{4: bob}},
		{Flag: "fr", Tiles: map[drawings.TileID]cpsession.AccountID{9: ana}},
		{Flag: "ro", Tiles: map[drawings.TileID]cpsession.AccountID{1: bob, 2: ana, 3: ana}},
	}, paint.PaintingsOf(takes, 1))
	assert.Equal(t, []paint.Painting{
		{Flag: "ro", Tiles: map[drawings.TileID]cpsession.AccountID{1: bob, 2: ana, 3: ana}},
	}, paint.PaintingsOf(takes, 3), "a flag's tiles count together, whoever took them")
}

func TestTheLatestTakeOfATileForAFlagIsTheOneThatCounts(t *testing.T) {
	takes := []paint.Take{
		{Account: ana, Tile: 1, Flag: "ro", At: noon},
		{Account: bob, Tile: 1, Flag: "fr", At: noon.Add(time.Minute)},
		{Account: bob, Tile: 1, Flag: "ro", At: noon.Add(2 * time.Minute)},
	}

	assert.Equal(t, []paint.Painting{
		{Flag: "fr", Tiles: map[drawings.TileID]cpsession.AccountID{1: bob}},
		{Flag: "ro", Tiles: map[drawings.TileID]cpsession.AccountID{1: bob}},
	}, paint.PaintingsOf(takes, 1))
}

func TestATakeOfNobodyIsNoPainting(t *testing.T) {
	assert.Empty(t, paint.PaintingsOf([]paint.Take{{Account: cpsession.NoAccount, Tile: 2, Flag: "fr", At: noon}}, 1))
}

func TestAPaintingHoldsTheTilesStillWearingItsFlagHeldByWhoTookThem(t *testing.T) {
	painting := paint.Painting{Flag: "ro", Tiles: map[drawings.TileID]cpsession.AccountID{1: ana, 2: ana, 3: ana, 4: bob, 5: bob}}
	onMap := map[drawings.TileID]drawings.MapTile{
		1: {Tile: drawings.Tile{ID: 1}, Flag: "ro", Holder: ana},
		2: {Tile: drawings.Tile{ID: 2}, Flag: "ro", Holder: bob},
		3: {Tile: drawings.Tile{ID: 3}, Flag: "", Holder: cpsession.NoAccount},
		5: {Tile: drawings.Tile{ID: 5}, Flag: "ro", Holder: bob},
	}

	assert.Equal(t, []drawings.Tile{{ID: 1}, {ID: 5}}, painting.Held(onMap),
		"another's take, a bomb's clear and a tile planet did not answer are not the flag's drawing")
}
