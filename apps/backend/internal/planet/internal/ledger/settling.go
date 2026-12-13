package ledger

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const kindSettle = "settle"

type Settling struct {
	Stake   clicks.StakeID
	Account string
	Country string
	At      time.Time
	Moved   []clicks.Recolored
}

func (s Settling) Replay(see func(Taking)) {
	for _, moved := range s.Moved {
		see(Taking{Tile: moved.Tile, Account: s.Account, Country: s.Country, Previous: moved.Previous, At: s.At, Moved: true})
	}
}

func (s Settling) Strikes(func(Strike)) {}

func (s Settling) Show(see func(Scene)) {
	for _, moved := range s.Moved {
		see(Scene{At: s.At, Change: &Change{
			TileUpdate: clicks.TileUpdate{Tile: moved.Tile, Value: s.Country, Previous: moved.Previous, Shields: moved.Shields},
			Was:        moved.Shields,
		}})
	}
}

type settlePayload struct {
	Stake string      `json:"stake"`
	Moved []movedJSON `json:"moved"`
}

func (s Settling) Entry() (Entry, error) {
	payload := settlePayload{Stake: s.Stake.String(), Moved: make([]movedJSON, len(s.Moved))}
	for i, moved := range s.Moved {
		payload.Moved[i] = movedJSON{Tile: moved.Tile, Owner: moved.Previous, Shields: moved.Shields}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Entry{}, fmt.Errorf("failed to write down stake %s settled to %s: %w", s.Stake, s.Country, err)
	}
	entry := Entry{Kind: kindSettle, Account: s.Account, Country: s.Country, At: s.At, Payload: encoded}
	if len(s.Moved) > 0 {
		entry.Tile, entry.Previous = s.Moved[0].Tile, s.Moved[0].Previous
	}
	return entry, nil
}

func settlingOf(entry Entry) (Event, error) {
	var payload settlePayload
	if err := json.Unmarshal(entry.Payload, &payload); err != nil {
		return nil, fmt.Errorf("failed to read the settlement to %s: %w", entry.Country, err)
	}
	stake, err := uuid.Parse(payload.Stake)
	if err != nil {
		return nil, fmt.Errorf("failed to read the stake of a settlement to %s: %w", entry.Country, err)
	}
	settling := Settling{Stake: clicks.StakeID(stake), Account: entry.Account, Country: entry.Country, At: entry.At}
	for _, moved := range payload.Moved {
		settling.Moved = append(settling.Moved, clicks.Recolored{Tile: moved.Tile, Previous: moved.Owner, Shields: moved.Shields})
	}
	return settling, nil
}
