package graffiti

import (
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/paint"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/swastikas"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/writings"
)

type IDProvider interface {
	NewID() (ID, error)
}

type Patrol struct {
	span     time.Duration
	lookBack time.Duration
	page     string
	ids      IDProvider
	writings writings.Reader
}

func NewPatrol(span, lookBack time.Duration, page string, ids IDProvider, reader writings.Reader) Patrol {
	return Patrol{span: span, lookBack: lookBack, page: page, ids: ids, writings: reader}
}

// What one flag's paint shows, the tiles its players still hold: each drawing that reads as a swastika, and each
// writing that says a word no writing may say.
func (p Patrol) SightingsOf(
	board drawings.Board, flag string, held []drawings.Tile, scale cpboards.Scale, at time.Time,
) []Sighting {
	split := drawings.Split(held)
	var seen []Sighting
	for _, drawing := range split {
		if _, ok := swastikas.ReadingOf(drawing, scale); ok {
			seen = append(seen, Sighting{Board: board, Flag: flag, Kind: Swastika, Drawing: drawing, At: at})
		}
	}
	for _, writing := range writings.Of(split) {
		if reading, ok := p.writings.ReadingOf(writing); ok {
			seen = append(seen, Sighting{
				Board: board, Flag: flag, Kind: Text, Drawing: writing, At: at,
				Reading: Reading{Word: reading.Word, Confidence: reading.Confidence},
			})
		}
	}
	return seen
}

func (p Patrol) Since(now time.Time) time.Time {
	return now.Add(-p.span)
}

// From when a new graffiti's takes are read for its painter.
func (p Patrol) PaintersSince(now time.Time) time.Time {
	return now.Add(-p.lookBack)
}

// The graffiti kept on its tiles that a sighting is seen again as, if any.
func (p Patrol) SeenAgain(kept []Graffiti, seen Sighting) (Graffiti, bool, error) {
	i := slices.IndexFunc(kept, func(g Graffiti) bool { return g.shows(seen) })
	if i < 0 {
		return Graffiti{}, false, nil
	}
	link, err := p.linkOf(seen)
	if err != nil {
		return Graffiti{}, false, err
	}
	return kept[i].seenAgain(seen, link), true, nil
}

// A new graffiti of a sighting no kept one shows, under the account that first painted it.
func (p Patrol) GraffitiOf(seen Sighting, painter paint.Painter) (Graffiti, error) {
	link, err := p.linkOf(seen)
	if err != nil {
		return Graffiti{}, err
	}
	id, err := p.ids.NewID()
	if err != nil {
		return Graffiti{}, fmt.Errorf("failed to name a new graffiti: %w", err)
	}
	return Snapshot{
		ID: id, Board: seen.Board, Account: painter.Account, Flag: painter.Flag, Kind: seen.Kind, Reading: seen.Reading,
		Tiles:     seen.Drawing.IDs(),
		FlaggedAt: seen.At, SeenAt: seen.At, Link: link,
	}.Restore()
}

func (p Patrol) linkOf(seen Sighting) (string, error) {
	scale, err := cpboards.ScaleOf(string(seen.Board))
	if err != nil {
		return "", fmt.Errorf("failed to frame a drawing on its board: %w", err)
	}
	return LinkOf(p.page, pointsOf(seen.Drawing), scale), nil
}

func pointsOf(drawing drawings.Drawing) []drawings.Point {
	tiles := drawing.Tiles()
	points := make([]drawings.Point, len(tiles))
	for i, tile := range tiles {
		points[i] = tile.Point
	}
	return points
}
