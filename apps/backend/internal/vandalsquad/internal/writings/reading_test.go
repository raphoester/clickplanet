package writings_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/writings"
)

// Real writings of the map, from prod's ledger, 2026-11-18 to 2026-11-30: the five slurs one player painted with one
// flag, as the patrol would have read them, and writings that say none: the ones the reading came closest to reading
// as a word, and the clear texts of the season as the map showed them.
type sample struct {
	Name       string       `json:"name"`
	Why        string       `json:"why"`
	Word       string       `json:"word"`
	IDs        []uint32     `json:"ids"`
	Points     [][3]float64 `json:"points"`
	Neighbours [][]uint32   `json:"neighbours"`
}

func samples(t *testing.T) (words, others []sample) {
	t.Helper()
	raw, err := os.ReadFile("testdata/writings.json")
	require.NoError(t, err)
	var file struct {
		Words  []sample `json:"words"`
		Others []sample `json:"others"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	require.NotEmpty(t, file.Words)
	require.NotEmpty(t, file.Others)
	return file.Words, file.Others
}

func (s sample) drawing() drawings.Drawing {
	tiles := make([]drawings.Tile, len(s.IDs))
	for i, id := range s.IDs {
		neighbours := make([]drawings.TileID, len(s.Neighbours[i]))
		for j, neighbour := range s.Neighbours[i] {
			neighbours[j] = drawings.TileID(neighbour)
		}
		tiles[i] = drawings.Tile{
			ID:         drawings.TileID(id),
			Point:      drawings.Point{X: s.Points[i][0], Y: s.Points[i][1], Z: s.Points[i][2]},
			Neighbours: neighbours,
		}
	}
	return drawings.NewDrawing(tiles)
}

func defaultReader(t *testing.T) writings.Reader {
	t.Helper()
	letterReader, err := letters.NewReader()
	require.NoError(t, err)
	return writings.NewReader(letterReader, writings.DefaultWords)
}

func TestEverySlurPaintedOnTheMapReadsAsIt(t *testing.T) {
	words, _ := samples(t)
	reader := defaultReader(t)
	for _, s := range words {
		reading, ok := reader.ReadingOf(s.drawing())
		assert.True(t, ok, "%s (%s) read %.2f as %q: %s", s.Name, s.Why, reading.Confidence, reading.Word, reading.Text)
		assert.Equal(t, s.Word, reading.Word, s.Name)
	}
}

func TestNoOtherWritingPaintedOnTheMapReadsAsABannedWord(t *testing.T) {
	_, others := samples(t)
	reader := defaultReader(t)
	for _, s := range others {
		reading, ok := reader.ReadingOf(s.drawing())
		assert.False(t, ok, "%s (%s) read %.2f as %q: %s", s.Name, s.Why, reading.Confidence, reading.Word, reading.Text)
	}
}
