package ledger

import (
	"encoding/binary"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

// Rewind is a History's frames rewound from the map now, of one stage: the stage of the map now. It reads the entries
// from since on, and the ones before only to see through what a revert forgot, from erased: the erasure before them.
type Rewind struct {
	at      []time.Time
	rewound clicks.Stage

	previous map[uint32]string
	steps    []map[uint32]Owner
	hits     map[uint32]uint32
	erasure  *Erasure
}

func NewRewind(since, until time.Time, step time.Duration, rewound clicks.Stage, erased *Erasure) (*Rewind, error) {
	if until.Before(since) || step <= 0 {
		return nil, ErrInvalidHistory
	}
	at := []time.Time{since}
	for next := since.Add(step); next.Before(until); next = next.Add(step) {
		at = append(at, next)
	}
	if since.Before(until) {
		at = append(at, until)
	}
	steps := make([]map[uint32]Owner, len(at))
	for i := range steps {
		steps[i] = map[uint32]Owner{}
	}
	return &Rewind{
		at: at, rewound: rewound, previous: map[uint32]string{}, steps: steps, hits: map[uint32]uint32{}, erasure: erased,
	}, nil
}

// Record takes the entries in position order: a tile opens on what it held before its first change at or after since.
func (r *Rewind) Record(entry Entry) error {
	if entry.Stage != r.rewound {
		_, err := EventOf(entry)
		return err
	}
	event, kept, err := r.erasure.Read(entry)
	if err != nil || !kept || entry.At.Before(r.at[0]) {
		return err
	}
	frame, during := r.frameOf(entry.At)
	event.Replay(func(taking Taking) {
		if _, seen := r.previous[taking.Tile]; !seen {
			r.previous[taking.Tile] = taking.Previous
		}
		if during {
			r.steps[frame][taking.Tile] = Owner{Country: taking.Country, At: entry.At}
			if !taking.Moved {
				r.hits[taking.Tile]++
			}
		}
	})
	if during {
		event.Strikes(func(strike Strike) { r.hits[strike.Tile]++ })
	}
	return nil
}

// An entry at a step's time is in the next frame, as in a History.
func (r *Rewind) frameOf(at time.Time) (int, bool) {
	for frame := 1; frame < len(r.at); frame++ {
		if at.Before(r.at[frame]) {
			return frame, true
		}
	}
	return 0, false
}

func (r *Rewind) Frames(now clicks.DenseBatch) []Frame {
	opening := r.openingOf(now)
	shown := make(map[uint32]string)
	frames := []Frame{{At: r.at[0], Owners: opening, Whole: true}}
	for frame := 1; frame < len(r.at); frame++ {
		owners := map[uint32]Owner{}
		for tile, owner := range r.steps[frame] {
			was, seen := shown[tile]
			if !seen {
				was = opening[tile].Country
			}
			if owner.Country != was {
				owners[tile] = owner
				shown[tile] = owner.Country
			}
		}
		frames = append(frames, Frame{At: r.at[frame], Owners: owners})
	}
	return frames
}

func (r *Rewind) openingOf(now clicks.DenseBatch) map[uint32]Owner {
	owners := make(map[uint32]Owner, len(now.Tiles)/2)
	for i := 0; i+1 < len(now.Tiles); i += 2 {
		tile := now.Start + uint32(i/2)
		country, seen := r.previous[tile]
		if code := int(binary.LittleEndian.Uint16(now.Tiles[i:])); !seen && code < len(now.Codes) {
			country = now.Codes[code]
		}
		if country != "" {
			owners[tile] = Owner{Country: country}
		}
	}
	return owners
}

func (r *Rewind) Hits() map[uint32]uint32 {
	return r.hits
}
