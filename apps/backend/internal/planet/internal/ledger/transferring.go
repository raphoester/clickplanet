package ledger

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const kindTransfer = "transfer"

type Transferring struct {
	Transfer clicks.TransferID
	From     string
	Account  string
	Country  string
	At       time.Time
	Moved    []clicks.Recolored
}

func (t Transferring) Replay(see func(Taking)) {
	for _, moved := range t.Moved {
		see(Taking{Tile: moved.Tile, Account: t.Account, Country: t.Country, Previous: moved.Previous, At: t.At, Moved: true})
	}
}

func (t Transferring) Strikes(func(Strike)) {}

func (t Transferring) Show(see func(Scene)) {
	for _, moved := range t.Moved {
		see(Scene{At: t.At, Change: &Change{
			TileUpdate: clicks.TileUpdate{Tile: moved.Tile, Value: t.Country, Previous: moved.Previous, Shields: moved.Shields},
			Was:        moved.Shields,
		}})
	}
}

type transferPayload struct {
	Transfer string      `json:"transfer"`
	From     string      `json:"from"`
	Moved    []movedJSON `json:"moved"`
}

func (t Transferring) Entry() (Entry, error) {
	payload := transferPayload{Transfer: t.Transfer.String(), From: t.From, Moved: make([]movedJSON, len(t.Moved))}
	for i, moved := range t.Moved {
		payload.Moved[i] = movedJSON{Tile: moved.Tile, Owner: moved.Previous, Shields: moved.Shields}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Entry{}, fmt.Errorf("failed to write down transfer %s to %s: %w", t.Transfer, t.Country, err)
	}
	entry := Entry{Kind: kindTransfer, Account: t.Account, Country: t.Country, At: t.At, Payload: encoded}
	if len(t.Moved) > 0 {
		entry.Tile, entry.Previous = t.Moved[0].Tile, t.Moved[0].Previous
	}
	return entry, nil
}

func transferringOf(entry Entry) (Event, error) {
	var payload transferPayload
	if err := json.Unmarshal(entry.Payload, &payload); err != nil {
		return nil, fmt.Errorf("failed to read the transfer to %s: %w", entry.Country, err)
	}
	transfer, err := uuid.Parse(payload.Transfer)
	if err != nil {
		return nil, fmt.Errorf("failed to read the id of a transfer to %s: %w", entry.Country, err)
	}
	transferring := Transferring{
		Transfer: clicks.TransferID(transfer), From: payload.From, Account: entry.Account, Country: entry.Country, At: entry.At,
	}
	for _, moved := range payload.Moved {
		transferring.Moved = append(transferring.Moved, clicks.Recolored{Tile: moved.Tile, Previous: moved.Owner, Shields: moved.Shields})
	}
	return transferring, nil
}
