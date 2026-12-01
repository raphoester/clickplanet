package ledger

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const kindMove = "move"

// Moving is every tile a player held moved to the flag it paid for, at once: the readers repaint them, still its
// tiles, and none is a take, so nobody gains a tile, XP or a mission's progress.
type Moving struct {
	Scope   string
	Account string
	Country string
	At      time.Time
	Moved   []clicks.Recolored
}

func (m Moving) Replay(see func(Taking)) {
	for _, moved := range m.Moved {
		see(Taking{
			Tile: moved.Tile, Scope: m.Scope, Account: m.Account, Country: m.Country, Previous: moved.Previous, At: m.At,
			Moved: true,
		})
	}
}

func (m Moving) Strikes(func(Strike)) {}

func (m Moving) Show(see func(Scene)) {
	for _, moved := range m.Moved {
		see(Scene{At: m.At, Change: &Change{
			TileUpdate: clicks.TileUpdate{Tile: moved.Tile, Value: m.Country, Previous: moved.Previous, Shields: moved.Shields},
			Was:        moved.Shields,
		}})
	}
}

type movedJSON struct {
	Tile    uint32 `json:"tile"`
	Owner   string `json:"owner"`
	Shields int    `json:"shields,omitempty"`
}

type movePayload struct {
	Moved []movedJSON `json:"moved"`
}

func (m Moving) Entry() (Entry, error) {
	payload := movePayload{Moved: make([]movedJSON, len(m.Moved))}
	for i, moved := range m.Moved {
		payload.Moved[i] = movedJSON{Tile: moved.Tile, Owner: moved.Previous, Shields: moved.Shields}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Entry{}, fmt.Errorf("failed to write down the move of %d tiles to %s: %w", len(m.Moved), m.Country, err)
	}
	entry := Entry{Kind: kindMove, Scope: m.Scope, Account: m.Account, Country: m.Country, At: m.At, Payload: encoded}
	if len(m.Moved) > 0 {
		entry.Tile, entry.Previous = m.Moved[0].Tile, m.Moved[0].Previous
	}
	return entry, nil
}

func movingOf(entry Entry) (Event, error) {
	var payload movePayload
	if err := json.Unmarshal(entry.Payload, &payload); err != nil {
		return nil, fmt.Errorf("failed to read the move to %s: %w", entry.Country, err)
	}
	moving := Moving{Scope: entry.Scope, Account: entry.Account, Country: entry.Country, At: entry.At}
	for _, moved := range payload.Moved {
		moving.Moved = append(moving.Moved, clicks.Recolored{Tile: moved.Tile, Previous: moved.Owner, Shields: moved.Shields})
	}
	return moving, nil
}
