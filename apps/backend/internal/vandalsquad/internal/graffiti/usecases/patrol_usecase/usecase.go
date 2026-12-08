package patrol_usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/graffiti"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/paint"
)

// A painting smaller than the smallest swastika players drew, or a word of four letters, is no drawing worth reading.
const leastTiles = 12

type Planet interface {
	// Every take of the world's map on the board it plays, and that board.
	Takes(ctx context.Context, since, until time.Time) (drawings.Board, []paint.Take, error)
	// One tile per id asked of the board, in the order asked: drawings.ErrOtherBoard when the map in play plays another.
	Tiles(ctx context.Context, board drawings.Board, ids []drawings.TileID) ([]drawings.MapTile, error)
}

type Graffiti interface {
	On(ctx context.Context, board drawings.Board, tiles []drawings.TileID) ([]graffiti.Graffiti, error)
	Save(ctx context.Context, graffiti ...graffiti.Graffiti) error
}

type Reporter interface {
	Report(ctx context.Context, graffiti graffiti.Graffiti)
}

type Clock interface {
	Now() time.Time
}

func New(planet Planet, kept Graffiti, reporter Reporter, clock Clock, patrol graffiti.Patrol) *UseCase {
	return &UseCase{planet: planet, graffiti: kept, reporter: reporter, clock: clock, patrol: patrol}
}

type UseCase struct {
	planet   Planet
	graffiti Graffiti
	reporter Reporter
	clock    Clock
	patrol   graffiti.Patrol
}

// One look at what each flag's players painted lately: the tiles they still hold, read as drawings and writings, and
// each swastika and banned word that shows on the map flagged under the player who first painted it.
func (u *UseCase) Execute(ctx context.Context) error {
	now := u.clock.Now()
	board, takes, err := u.planet.Takes(ctx, u.patrol.Since(now), now)
	if err != nil {
		return fmt.Errorf("failed to read what players painted: %w", err)
	}
	paintings := paint.PaintingsOf(takes, leastTiles)
	if len(paintings) == 0 {
		return nil
	}
	// The largest drawing is as much ground on any board.
	scale, err := cpboards.ScaleOf(string(board))
	if err != nil {
		return fmt.Errorf("failed to scale the drawings to planet's board: %w", err)
	}

	var painted []drawings.TileID
	for _, painting := range paintings {
		painted = append(painted, painting.IDs()...)
	}
	tiles, err := u.planet.Tiles(ctx, board, unique(painted))
	if errors.Is(err, drawings.ErrOtherBoard) {
		// An arena plays a board of its own: the world's drawings wait for the world's map.
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to ask planet the tiles players painted: %w", err)
	}
	onMap := make(map[drawings.TileID]drawings.MapTile, len(tiles))
	for _, tile := range tiles {
		onMap[tile.ID] = tile
	}

	var sightings []graffiti.Sighting
	var rims []drawings.TileID
	for _, painting := range paintings {
		for _, seen := range u.patrol.SightingsOf(board, painting.Flag, painting.Held(onMap), scale, now) {
			sightings = append(sightings, seen)
			rims = append(rims, seen.Drawing.Rim()...)
		}
	}
	if len(sightings) == 0 {
		return nil
	}

	around, err := u.planet.Tiles(ctx, board, unique(rims))
	if errors.Is(err, drawings.ErrOtherBoard) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to ask planet the tiles around the drawings: %w", err)
	}
	flags := make(map[drawings.TileID]string, len(around))
	for _, tile := range around {
		flags[tile.ID] = tile.Flag
	}

	earlier := &painters{planet: u.planet, board: board, since: u.patrol.PaintersSince(now), until: now}
	for _, seen := range sightings {
		if err := u.note(ctx, seen, flags, earlier); err != nil {
			return err
		}
	}
	return nil
}

func (u *UseCase) note(ctx context.Context, seen graffiti.Sighting, flags map[drawings.TileID]string, earlier *painters) error {
	rim := seen.Drawing.Rim()
	aroundFlags := make([]string, len(rim))
	for i, id := range rim {
		aroundFlags[i] = flags[id]
	}
	if !drawings.Visible(seen.Flag, aroundFlags) {
		return nil
	}

	kept, err := u.graffiti.On(ctx, seen.Board, seen.Drawing.IDs())
	if err != nil {
		return fmt.Errorf("failed to read the graffiti on a drawing's tiles: %w", err)
	}
	noted, again, err := u.patrol.SeenAgain(kept, seen)
	if err != nil {
		return err //nolint:wrapcheck // the patrol named it.
	}
	if again {
		return u.keep(ctx, noted)
	}

	painter, ok, err := earlier.of(ctx, seen.Drawing.IDs(), drawings.GroundOf(seen.Flag, aroundFlags))
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	noted, err = u.patrol.GraffitiOf(seen, painter)
	if err != nil {
		return err //nolint:wrapcheck // the patrol named it.
	}
	if err := u.keep(ctx, noted); err != nil {
		return err
	}
	u.reporter.Report(ctx, noted)
	return nil
}

func (u *UseCase) keep(ctx context.Context, noted graffiti.Graffiti) error {
	if err := u.graffiti.Save(ctx, noted); err != nil {
		return fmt.Errorf("failed to keep a graffiti: %w", err)
	}
	return nil
}

// The takes a new graffiti's painter is read from, asked of planet once a patrol, when one is first needed.
type painters struct {
	planet       Planet
	board        drawings.Board
	since, until time.Time
	takes        []paint.Take
	read         bool
}

func (p *painters) of(ctx context.Context, tiles []drawings.TileID, ground string) (paint.Painter, bool, error) {
	if !p.read {
		board, takes, err := p.planet.Takes(ctx, p.since, p.until)
		if err != nil {
			return paint.Painter{}, false, fmt.Errorf("failed to read who painted a new graffiti: %w", err)
		}
		if board != p.board {
			// The world switched boards since the patrol read: the next patrol reads it again.
			takes = nil
		}
		p.takes, p.read = takes, true
	}
	painter, ok := paint.FirstPainterOf(p.takes, tiles, ground)
	return painter, ok, nil
}

func unique(ids []drawings.TileID) []drawings.TileID {
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	return slices.Compact(sorted)
}
