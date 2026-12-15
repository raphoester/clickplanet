package inmemory_ledger_storage

import (
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

// Keep one balance per move or transfer alongside its record. A live read need not decode
// tens of thousands of tiles, and a revert can still remove a single event.
type transfer struct {
	Stored
	net map[string]int64
}

func transferOf(event ledger.Event) map[string]int64 {
	switch event.(type) {
	case ledger.Moving, ledger.Transferring:
		net := map[string]int64{}
		event.Replay(func(tile ledger.Taking) {
			if tile.Country != tile.Previous {
				net[tile.Country]++
				net[tile.Previous]--
			}
		})
		return net
	default:
		return nil
	}
}

// NetTransfers counts tiles received less tiles given away on the world map since the given time.
func (s *Storage) NetTransfers(since time.Time) map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	net := map[string]int64{}
	head := s.headPositionLocked()
	for _, c := range s.chunks {
		for _, change := range c.transfers {
			if change.Position < head || change.Entry.At.Before(since) || forgottenAt(s.forgotten, change.Entry, change.Position) {
				continue
			}
			for flag, count := range change.net {
				net[flag] += count
			}
		}
	}
	return net
}
