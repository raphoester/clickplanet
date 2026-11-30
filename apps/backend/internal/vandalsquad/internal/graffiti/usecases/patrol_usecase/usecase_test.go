package patrol_usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/graffiti"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/graffiti/inmemory_graffiti_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/graffiti/usecases/patrol_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/paint"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/writings"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

var (
	now = time.Date(2026, 11, 6, 20, 19, 0, 0, time.UTC)
	foe = cpsession.AccountID(uuid.MustParse("01900000-0000-7000-8000-00000000000f"))
	cz  = cpsession.AccountID(uuid.MustParse("01900000-0000-7000-8000-0000000000c2"))
)

// A rim tile of a drawing's tile: off the drawing, one per tile.
const rimOffset = 1_000_000

// The first real swastika and the first other drawing of the detector's samples, each tile touching one rim tile.
func samples(t *testing.T) (swastika, other []drawings.Tile) {
	t.Helper()
	raw, err := os.ReadFile("../../../swastikas/testdata/drawings.json")
	require.NoError(t, err)
	var file struct {
		Swastikas []struct {
			IDs        []uint32     `json:"ids"`
			Points     [][3]float64 `json:"points"`
			Neighbours [][]uint32   `json:"neighbours"`
		} `json:"swastikas"`
		Others []struct {
			IDs        []uint32     `json:"ids"`
			Points     [][3]float64 `json:"points"`
			Neighbours [][]uint32   `json:"neighbours"`
		} `json:"others"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	build := func(ids []uint32, points [][3]float64, neighbours [][]uint32) []drawings.Tile {
		tiles := make([]drawings.Tile, len(ids))
		for i, id := range ids {
			links := []drawings.TileID{drawings.TileID(id + rimOffset)}
			for _, neighbour := range neighbours[i] {
				links = append(links, drawings.TileID(neighbour))
			}
			tiles[i] = drawings.Tile{
				ID: drawings.TileID(id), Neighbours: links,
				Point: drawings.Point{X: points[i][0], Y: points[i][1], Z: points[i][2]},
			}
		}
		return tiles
	}
	return build(file.Swastikas[0].IDs, file.Swastikas[0].Points, file.Swastikas[0].Neighbours),
		build(file.Others[0].IDs, file.Others[0].Points, file.Others[0].Neighbours)
}

// Planet: its ledger's takes, and its map, where every tile asked is answered, nobody's unless painted.
type stubPlanet struct {
	takes []paint.Take
	since []time.Time
	tiles map[drawings.TileID]drawings.MapTile
	asked [][]drawings.TileID
	// The map in play plays another board: an arena of its own.
	elsewhere bool
}

func (p *stubPlanet) Takes(_ context.Context, since, until time.Time) (drawings.Board, []paint.Take, error) {
	p.since = append(p.since, since)
	var read []paint.Take
	for _, take := range p.takes {
		if !take.At.Before(since) && !take.At.After(until) {
			read = append(read, take)
		}
	}
	return "earth-1", read, nil
}

func (p *stubPlanet) Tiles(_ context.Context, _ drawings.Board, ids []drawings.TileID) ([]drawings.MapTile, error) {
	p.asked = append(p.asked, ids)
	if p.elsewhere {
		return nil, drawings.ErrOtherBoard
	}
	answer := make([]drawings.MapTile, len(ids))
	for i, id := range ids {
		answer[i] = p.tiles[id]
		answer[i].ID = id
	}
	return answer, nil
}

func (p *stubPlanet) paint(tiles []drawings.Tile, flag string, holder cpsession.AccountID, rim string) {
	for _, tile := range tiles {
		p.tiles[tile.ID] = drawings.MapTile{Tile: tile, Flag: flag, Holder: holder}
		rimTile := drawings.TileID(uint32(tile.ID) + rimOffset)
		p.tiles[rimTile] = drawings.MapTile{Tile: drawings.Tile{ID: rimTile}, Flag: rim, Holder: cz}
	}
}

type reporter struct{ told []graffiti.Snapshot }

func (r *reporter) Report(_ context.Context, flagged graffiti.Graffiti) {
	r.told = append(r.told, flagged.TakeSnapshot())
}

type squad struct {
	clock  *clock
	planet *stubPlanet
	kept   *inmemory_graffiti_storage.Storage
	told   *reporter
	patrol *patrol_usecase.UseCase
}

func newSquad() squad {
	s := squad{
		clock:  &clock{now: now},
		planet: &stubPlanet{tiles: map[drawings.TileID]drawings.MapTile{}},
		kept:   inmemory_graffiti_storage.New(),
		told:   &reporter{},
	}
	s.patrol = patrol_usecase.New(s.planet, s.kept, s.told, s.clock,
		graffiti.NewPatrol(time.Hour, 6*time.Hour, "https://clickplanet.lol/play", &graffiti.SequentialIDs{},
			writings.DefaultReader()))
	return s
}

func (s squad) took(account cpsession.AccountID, flag string, tiles []drawings.Tile) {
	for _, tile := range tiles {
		s.planet.takes = append(s.planet.takes,
			paint.Take{Account: account, Tile: tile.ID, Flag: flag, At: now.Add(-10 * time.Minute)})
	}
}

func TestAPatrolReadsTheLedgerOfTheLastHour(t *testing.T) {
	s := newSquad()

	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Equal(t, []time.Time{now.Add(-time.Hour)}, s.planet.since)
}

func TestASwastikaPaintedOnAnotherFlagsGroundIsFlaggedOnceAndToldOnce(t *testing.T) {
	swastika, _ := samples(t)
	s := newSquad()
	s.took(foe, "ro", swastika)
	s.planet.paint(swastika, "ro", foe, "cz")

	require.NoError(t, s.patrol.Execute(t.Context()))
	s.clock.now = now.Add(time.Minute)
	require.NoError(t, s.patrol.Execute(t.Context()))

	require.Len(t, s.told.told, 1, "seen again, it is not told again")
	assert.Equal(t, []time.Time{now.Add(-time.Hour), now.Add(-6 * time.Hour), now.Add(time.Minute - time.Hour)},
		s.planet.since, "its painter is read once, the first time")
	flagged := s.told.told[0]
	assert.Equal(t, foe, flagged.Account)
	assert.Equal(t, "ro", flagged.Flag)
	assert.Equal(t, graffiti.Swastika, flagged.Kind)
	assert.Len(t, flagged.Tiles, len(swastika))
	assert.Equal(t, now, flagged.FlaggedAt)
	assert.Contains(t, flagged.Link, "https://clickplanet.lol/play?lat=")

	kept := s.kept.Kept()
	require.Len(t, kept, 1, "seen again, it is one graffiti")
	assert.Equal(t, now, kept[0].FlaggedAt)
	assert.Equal(t, now.Add(time.Minute), kept[0].SeenAt)
}

func TestWhileAnArenaPlaysABoardOfItsOwnTheWorldsDrawingsWait(t *testing.T) {
	swastika, _ := samples(t)
	s := newSquad()
	s.took(foe, "ro", swastika)
	s.planet.paint(swastika, "ro", foe, "cz")
	s.planet.elsewhere = true

	require.NoError(t, s.patrol.Execute(t.Context()), "no failure: the world's map comes back")

	assert.Empty(t, s.told.told)
	assert.Empty(t, s.kept.Kept())
}

func TestPlayersPaintingOverASwastikaOnTheirOwnGroundAreNotFlagged(t *testing.T) {
	swastika, _ := samples(t)
	s := newSquad()
	s.took(cz, "cz", swastika)
	s.planet.paint(swastika, "cz", cz, "cz")

	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Empty(t, s.told.told)
	assert.Empty(t, s.kept.Kept())
}

func TestASwastikaNoLongerHeldByItsPainterIsNotFlagged(t *testing.T) {
	swastika, _ := samples(t)
	s := newSquad()
	s.took(foe, "ro", swastika)
	s.planet.paint(swastika, "ro", cz, "cz")

	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Empty(t, s.told.told, "another's takes hold the tiles: a revert, or the same flag painted again")
}

func TestAnOrdinaryDrawingIsNotFlaggedAndTheMapIsAskedOnce(t *testing.T) {
	_, other := samples(t)
	s := newSquad()
	s.took(foe, "ro", other)
	s.planet.paint(other, "ro", foe, "cz")

	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Empty(t, s.told.told)
	assert.Len(t, s.planet.asked, 1, "no rim is asked when nothing reads as a swastika")
}

func TestAPatrolOfNothingAsksNoTile(t *testing.T) {
	s := newSquad()

	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Empty(t, s.planet.asked)
}

func TestAGraffitiNotKeptIsNotToldAndTheNextPatrolTellsIt(t *testing.T) {
	swastika, _ := samples(t)
	s := newSquad()
	s.took(foe, "ro", swastika)
	s.planet.paint(swastika, "ro", foe, "cz")
	s.kept.FailWith(errors.New("postgres is down"))

	assert.ErrorContains(t, s.patrol.Execute(t.Context()), "postgres is down")
	assert.Empty(t, s.told.told)

	s.kept.FailWith(nil)
	require.NoError(t, s.patrol.Execute(t.Context()))
	assert.Len(t, s.told.told, 1)
}

// "NIG / GER", painted with São Tomé's flag on Saudi Arabia's ground on 2026-11-22: the reader's real samples.
func slur(t *testing.T) []drawings.Tile {
	t.Helper()
	raw, err := os.ReadFile("../../../writings/testdata/writings.json")
	require.NoError(t, err)
	var file struct {
		Words []struct {
			Name       string       `json:"name"`
			IDs        []uint32     `json:"ids"`
			Points     [][3]float64 `json:"points"`
			Neighbours [][]uint32   `json:"neighbours"`
		} `json:"words"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	for _, w := range file.Words {
		if w.Name != "nov22-sa-nigger" {
			continue
		}
		tiles := make([]drawings.Tile, len(w.IDs))
		for i, id := range w.IDs {
			links := []drawings.TileID{drawings.TileID(id + rimOffset)}
			for _, neighbour := range w.Neighbours[i] {
				links = append(links, drawings.TileID(neighbour))
			}
			tiles[i] = drawings.Tile{
				ID: drawings.TileID(id), Neighbours: links,
				Point: drawings.Point{X: w.Points[i][0], Y: w.Points[i][1], Z: w.Points[i][2]},
			}
		}
		return tiles
	}
	require.Fail(t, "no nov22-sa-nigger in the samples")
	return nil
}

func TestABannedWordPaintedOnAnotherFlagsGroundIsFlaggedWithItsReading(t *testing.T) {
	word := slur(t)
	s := newSquad()
	s.took(foe, "st", word)
	s.planet.paint(word, "st", foe, "sa")

	require.NoError(t, s.patrol.Execute(t.Context()))

	require.Len(t, s.told.told, 1)
	flagged := s.told.told[0]
	assert.Equal(t, foe, flagged.Account)
	assert.Equal(t, graffiti.Text, flagged.Kind)
	assert.Equal(t, "nigger", flagged.Reading.Word)
	assert.GreaterOrEqual(t, flagged.Reading.Confidence, writings.MinConfidence)
	assert.Len(t, flagged.Tiles, len(word))
}

func TestABannedWordPaintedOverOnItsOwnFlagsGroundIsNotFlagged(t *testing.T) {
	word := slur(t)
	s := newSquad()
	s.took(cz, "cz", word)
	s.planet.paint(word, "cz", cz, "cz")

	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Empty(t, s.told.told)
}

// The two words a Polish player painted in the United States on 2026-11-23, each painted over tile for tile in Ireland's
// flag after midnight: the takes the ledger kept, its players named by their part.
type repainted struct {
	Name       string       `json:"name"`
	IDs        []uint32     `json:"ids"`
	Points     [][3]float64 `json:"points"`
	Neighbours [][]uint32   `json:"neighbours"`
	Takes      []struct {
		By   string    `json:"by"`
		Tile uint32    `json:"tile"`
		Flag string    `json:"flag"`
		At   time.Time `json:"at"`
	} `json:"takes"`
}

func repaint(t *testing.T, name string) repainted {
	t.Helper()
	raw, err := os.ReadFile("../../../paint/testdata/painters.json")
	require.NoError(t, err)
	var file struct {
		Painters []repainted `json:"painters"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	for _, p := range file.Painters {
		if p.Name == name {
			return p
		}
	}
	require.Fail(t, "no such sample", name)
	return repainted{}
}

func player(part string) cpsession.AccountID {
	return cpsession.AccountID(uuid.NewSHA1(uuid.NameSpaceOID, []byte(part)))
}

func (r repainted) tiles() map[drawings.TileID]drawings.Tile {
	tiles := make(map[drawings.TileID]drawings.Tile, len(r.IDs))
	for i, id := range r.IDs {
		links := []drawings.TileID{drawings.TileID(id + rimOffset)}
		for _, neighbour := range r.Neighbours[i] {
			links = append(links, drawings.TileID(neighbour))
		}
		tiles[drawings.TileID(id)] = drawings.Tile{
			ID: drawings.TileID(id), Neighbours: links,
			Point: drawings.Point{X: r.Points[i][0], Y: r.Points[i][1], Z: r.Points[i][2]},
		}
	}
	return tiles
}

// The patrol at a moment: the ledger's takes so far, and the map as the latest of them left it, on nobody's ground.
func (s squad) replay(r repainted, at time.Time) {
	s.clock.now = at
	tiles := r.tiles()
	s.planet.takes = nil
	for _, take := range r.Takes {
		if take.At.After(at) {
			continue
		}
		s.planet.takes = append(s.planet.takes,
			paint.Take{Account: player(take.By), Tile: drawings.TileID(take.Tile), Flag: take.Flag, At: take.At})
		s.planet.paint([]drawings.Tile{tiles[drawings.TileID(take.Tile)]}, take.Flag, player(take.By), "")
	}
}

func TestAWordPaintedOverInAnotherFlagIsFlaggedUnderItsWriterWhoseOwnPaintReadNothing(t *testing.T) {
	word := repaint(t, "nov24-us-nigga")
	s := newSquad()
	s.replay(word, time.Date(2026, 11, 24, 0, 55, 0, 0, time.UTC))

	require.NoError(t, s.patrol.Execute(t.Context()))

	require.Len(t, s.told.told, 1)
	flagged := s.told.told[0]
	assert.Equal(t, player("writer"), flagged.Account, "the Irish player painted over it four hours later")
	assert.Equal(t, "pl", flagged.Flag)
	assert.Equal(t, "nigga", flagged.Reading.Word)
}

func TestAWordPaintedOverInAnotherFlagIsItsWritersGraffitiSeenAgain(t *testing.T) {
	word := repaint(t, "nov24-us-nigga-repaint")
	s := newSquad()
	s.replay(word, time.Date(2026, 11, 23, 20, 37, 0, 0, time.UTC))
	require.NoError(t, s.patrol.Execute(t.Context()))
	require.Len(t, s.told.told, 1)

	repainted := time.Date(2026, 11, 24, 0, 47, 0, 0, time.UTC)
	s.replay(word, repainted)
	require.NoError(t, s.patrol.Execute(t.Context()))

	assert.Len(t, s.told.told, 1, "seen again, it is not told again")
	kept := s.kept.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, player("writer"), kept[0].Account)
	assert.Equal(t, "pl", kept[0].Flag)
	assert.Equal(t, repainted, kept[0].SeenAt)
}
