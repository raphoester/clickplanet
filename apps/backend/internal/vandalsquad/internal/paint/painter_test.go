package paint_test

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/paint"
)

type painted struct {
	Name    string     `json:"name"`
	Why     string     `json:"why"`
	Ground  string     `json:"ground"`
	Painter string     `json:"painter"`
	Flag    string     `json:"flag"`
	IDs     []uint32   `json:"ids"`
	Takes   []takeSeen `json:"takes"`
}

type takeSeen struct {
	By   string    `json:"by"`
	Tile uint32    `json:"tile"`
	Flag string    `json:"flag"`
	At   time.Time `json:"at"`
}

func accountOf(label string) cpsession.AccountID {
	return cpsession.AccountID(uuid.NewSHA1(uuid.NameSpaceOID, []byte(label)))
}

func (p painted) takes() []paint.Take {
	takes := make([]paint.Take, len(p.Takes))
	for i, take := range p.Takes {
		takes[i] = paint.Take{Account: accountOf(take.By), Tile: drawings.TileID(take.Tile), Flag: take.Flag, At: take.At}
	}
	return takes
}

func (p painted) tiles() []drawings.TileID {
	tiles := make([]drawings.TileID, len(p.IDs))
	for i, id := range p.IDs {
		tiles[i] = drawings.TileID(id)
	}
	return tiles
}

func paintedOnTheMap(t *testing.T) []painted {
	t.Helper()
	raw, err := os.ReadFile("testdata/painters.json")
	require.NoError(t, err)
	var file struct {
		Painters []painted `json:"painters"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	require.NotEmpty(t, file.Painters)
	return file.Painters
}

func TestEveryDrawingPaintedOnTheMapIsItsWritersNotItsRepaintersNorTheGroundsConquerors(t *testing.T) {
	for _, p := range paintedOnTheMap(t) {
		painter, ok := paint.FirstPainterOf(p.takes(), p.tiles(), p.Ground)

		require.True(t, ok, p.Name)
		assert.Equal(t, paint.Painter{Account: accountOf(p.Painter), Flag: p.Flag}, painter, "%s: %s", p.Name, p.Why)
	}
}

func TestATileWhoseLatestTakeIsTheGroundsHasNoPainter(t *testing.T) {
	ana := accountOf("ana")
	takes := []paint.Take{{Account: ana, Tile: 1, Flag: "pl", At: noon}, {Account: bob, Tile: 1, Flag: "ru", At: noon}}

	_, ok := paint.FirstPainterOf(takes, []drawings.TileID{1}, "ru")

	assert.False(t, ok, "a word painted back to the ground is gone")
}
