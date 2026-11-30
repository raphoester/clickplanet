package graffiti_test

import (
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/graffiti"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/paint"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/writings"
)

var (
	at  = time.Date(2026, 11, 6, 20, 15, 0, 0, time.UTC)
	ana = cpsession.AccountID(uuid.MustParse("01900000-0000-7000-8000-000000000001"))
)

func drawing(tiles ...drawings.TileID) drawings.Drawing {
	made := make([]drawings.Tile, len(tiles))
	for i, id := range tiles {
		made[i] = drawings.Tile{ID: id, Point: point(-4, 22)}
	}
	return drawings.NewDrawing(made)
}

func sighting(flag string, seen time.Time, tiles ...drawings.TileID) graffiti.Sighting {
	return graffiti.Sighting{Board: "earth-1", Flag: flag, Kind: graffiti.Swastika, Drawing: drawing(tiles...), At: seen}
}

func patrol() graffiti.Patrol {
	return graffiti.NewPatrol(time.Hour, 6*time.Hour, "https://clickplanet.lol/play", &graffiti.SequentialIDs{},
		writings.DefaultReader())
}

const link = "https://clickplanet.lol/play?lat=-4.00&lon=22.00&zoom=20.0"

func TestANewGraffitiIsItsFirstPaintersWithTheFlagItPaintedWith(t *testing.T) {
	flagged, err := patrol().GraffitiOf(sighting("ie", at, 1, 2, 3), paint.Painter{Account: ana, Flag: "pl"})

	require.NoError(t, err)
	assert.Equal(t, graffiti.Snapshot{
		ID: graffiti.ID{15: 1}, Board: "earth-1", Account: ana, Flag: "pl", Kind: graffiti.Swastika,
		Tiles:     []drawings.TileID{1, 2, 3},
		FlaggedAt: at, SeenAt: at, Link: link,
	}, flagged.TakeSnapshot())
}

func TestADrawingSeenAgainInAnyFlagKeepsItsPainterAndFirstFlaggingAndTakesItsNewShape(t *testing.T) {
	watch := patrol()
	first, err := watch.GraffitiOf(sighting("pl", at, 1, 2, 3), paint.Painter{Account: ana, Flag: "pl"})
	require.NoError(t, err)

	again, ok, err := watch.SeenAgain([]graffiti.Graffiti{first}, sighting("ie", at.Add(time.Minute), 3, 4))

	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, graffiti.Snapshot{
		ID: graffiti.ID{15: 1}, Board: "earth-1", Account: ana, Flag: "pl", Kind: graffiti.Swastika,
		Tiles:     []drawings.TileID{3, 4},
		FlaggedAt: at, SeenAt: at.Add(time.Minute), Link: link,
	}, again.TakeSnapshot())
}

func TestOtherTilesAnotherKindAnotherBoardOrAForgottenPainterAreAnotherGraffiti(t *testing.T) {
	watch := patrol()
	first, err := watch.GraffitiOf(sighting("ro", at, 1, 2), paint.Painter{Account: ana, Flag: "ro"})
	require.NoError(t, err)

	for name, other := range map[string]graffiti.Sighting{
		"other tiles": sighting("ro", at, 7, 8),
		"a text": func() graffiti.Sighting {
			seen := sighting("ro", at, 1, 2)
			seen.Kind, seen.Reading = graffiti.Text, graffiti.Reading{Word: "nigga", Confidence: 0.5}
			return seen
		}(),
		"another board": func() graffiti.Sighting {
			seen := sighting("ro", at, 1, 2)
			seen.Board = cpboards.Fixture
			return seen
		}(),
	} {
		_, ok, err := watch.SeenAgain([]graffiti.Graffiti{first}, other)
		require.NoError(t, err)
		assert.False(t, ok, name)
	}

	_, ok, err := watch.SeenAgain([]graffiti.Graffiti{first.Anonymized()}, sighting("ro", at, 1, 2))
	require.NoError(t, err)
	assert.False(t, ok, "a forgotten painter's graffiti is nobody's")
}

func TestASnapshotMissingAPartDoesNotRestore(t *testing.T) {
	valid := graffiti.Snapshot{
		ID: graffiti.ID{15: 1}, Board: "earth-1", Flag: "ro", Kind: graffiti.Swastika, Tiles: []drawings.TileID{1},
		FlaggedAt: at, SeenAt: at, Link: link,
	}
	_, err := valid.Restore()
	require.NoError(t, err, "a graffiti whose painter was forgotten restores")
	text := valid
	text.Kind, text.Reading = graffiti.Text, graffiti.Reading{Word: "nigger", Confidence: 0.5}
	_, err = text.Restore()
	require.NoError(t, err, "a text restores with its reading")

	for name, change := range map[string]func(*graffiti.Snapshot){
		"no id":       func(s *graffiti.Snapshot) { s.ID = graffiti.ID{} },
		"no board":    func(s *graffiti.Snapshot) { s.Board = "" },
		"no flag":     func(s *graffiti.Snapshot) { s.Flag = "" },
		"no kind":     func(s *graffiti.Snapshot) { s.Kind = "smiley" },
		"no tile":     func(s *graffiti.Snapshot) { s.Tiles = nil },
		"never":       func(s *graffiti.Snapshot) { s.FlaggedAt = time.Time{} },
		"seen before": func(s *graffiti.Snapshot) { s.SeenAt = at.Add(-time.Minute) },
		"no link":     func(s *graffiti.Snapshot) { s.Link = "" },
		"a word":      func(s *graffiti.Snapshot) { s.Reading = graffiti.Reading{Word: "nigger", Confidence: 0.5} },
		"no word": func(s *graffiti.Snapshot) {
			s.Kind, s.Reading = graffiti.Text, graffiti.Reading{Confidence: 0.5}
		},
		"never sure": func(s *graffiti.Snapshot) {
			s.Kind, s.Reading = graffiti.Text, graffiti.Reading{Word: "nigger"}
		},
		"surer than sure": func(s *graffiti.Snapshot) {
			s.Kind, s.Reading = graffiti.Text, graffiti.Reading{Word: "nigger", Confidence: 1.5}
		},
	} {
		broken := valid
		change(&broken)
		_, err := broken.Restore()
		assert.ErrorIs(t, err, graffiti.ErrInvalidGraffiti, name)
	}
}

// Longitude 0 is on -x, and the east is towards +z: the frontend's globe.
func point(lat, lon float64) drawings.Point {
	la, lo := lat*math.Pi/180, lon*math.Pi/180
	return drawings.Point{X: -math.Cos(la) * math.Cos(lo), Y: math.Sin(la), Z: math.Cos(la) * math.Sin(lo)}
}

func TestTheLinkOpensTheGlobeOnTheDrawingsMiddle(t *testing.T) {
	link := graffiti.LinkOf("https://clickplanet.lol/play", []drawings.Point{point(-4, 22), point(-4.2, 22.4)}, cpboards.Earth1())

	assert.Equal(t, "https://clickplanet.lol/play?lat=-4.10&lon=22.20&zoom=20.0", link, "a drawing is framed at the closest zoom")
}

func TestTheClosestZoomShowsATileAsWideOnABoardOfItsOwn(t *testing.T) {
	fixture, err := cpboards.ScaleOf(cpboards.Fixture)
	require.NoError(t, err)

	link := graffiti.LinkOf("https://clickplanet.lol/play", []drawings.Point{point(-4, 22), point(-4.2, 22.4)}, fixture)

	assert.Equal(t, "https://clickplanet.lol/play?lat=-4.10&lon=22.20&zoom=2.1", link, "20 over the fixture's 9.7")
}

func TestABigDrawingIsFramedFromFarther(t *testing.T) {
	link := graffiti.LinkOf("https://clickplanet.lol/play", []drawings.Point{point(0, -10), point(0, 10)}, cpboards.Earth1())

	assert.Equal(t, "https://clickplanet.lol/play?lat=0.00&lon=0.00&zoom=2.3", link)
}
