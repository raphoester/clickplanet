package replays

import (
	"errors"
	"io"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Part is the replay of an ended season, whole or its finale alone.
type Part struct {
	Season season.Number
	Finale bool
}

// Key names where the snapshot of a part is kept.
type Key string

var ErrNotBuilt = errors.New("this replay is not built")

const (
	seasonStep = 30 * time.Minute
	finaleStep = 10 * time.Second
)

// Frames is the window a part draws, a frame every step.
type Frames struct {
	Since time.Time
	Until time.Time
	Step  time.Duration
}

type Due struct {
	Part   Part
	Frames Frames
}

// DueOf is each part of the sealed seasons with no snapshot, oldest first: the season, then its finale if it had one.
func DueOf(sealed []season.Window, built []Part) []Due {
	kept := cpcolls.NewSet(built...)
	var due []Due
	for _, window := range sealed {
		for _, part := range partsOf(window) {
			if !kept.Contains(part.Part) {
				due = append(due, part)
			}
		}
	}
	return due
}

func partsOf(window season.Window) []Due {
	parts := []Due{{
		Part:   Part{Season: window.Number},
		Frames: Frames{Since: window.StartsAt, Until: window.EndsAt, Step: seasonStep},
	}}
	if window.Finale.Planned() {
		parts = append(parts, Due{
			Part:   Part{Season: window.Number, Finale: true},
			Frames: Frames{Since: window.FinaleStartsAt(), Until: window.EndsAt, Step: finaleStep},
		})
	}
	return parts
}

// Snapshot is a part's replay as GetSeasonReplay answers it, its protobuf gzipped: read as it comes, then closed.
type Snapshot struct {
	Gzipped io.ReadCloser
	Size    int64
}
