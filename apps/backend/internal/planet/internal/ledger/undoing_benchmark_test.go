package ledger_test

import (
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

// Keep an earlier revert's paint on tile 1 throughout the replay. Most of the
// following events touch neither that paint nor the player being reverted.
func BenchmarkUndoing(b *testing.B) {
	const tiles = 50_000
	entries := make([]ledger.Entry, 0, tiles+tiles/10)
	live := liveMap{owners: owners{}}
	record := func(event ledger.Event, forgotten bool) {
		entry, err := event.Entry()
		if err != nil {
			b.Fatal(err)
		}
		entry.Stage, entry.Forgotten = clicks.WorldStage, forgotten
		entries = append(entries, entry)
	}
	for tile := uint32(1); tile <= tiles; tile++ {
		record(ledger.Taking{Tile: tile, Country: "fr", Scope: "seed"}, tile == 1)
		live.owners[tile] = "fr"
		if tile%10 != 0 {
			continue
		}
		scope := "other"
		if tile%100 == 0 {
			scope = "player"
		}
		record(ledger.Spreading{Tile: tile, Country: "de", Scope: scope, Impacts: []clicks.Impact{
			{Tile: tile - 1, Outcome: clicks.Taken, Owner: "fr"},
			{Tile: tile, Outcome: clicks.Taken, Owner: "fr"},
		}}, false)
		live.owners[tile-1], live.owners[tile] = "de", "de"
	}

	b.ReportAllocs()
	for b.Loop() {
		undoing := ledger.NewUndoing(ledger.Caller{Scope: "player"}, clicks.WorldStage)
		for _, entry := range entries {
			if err := undoing.Record(entry); err != nil {
				b.Fatal(err)
			}
		}
		restorations, touched, err := undoing.Restorations(live, clicks.WorldStage)
		if err != nil {
			b.Fatal(err)
		}
		if len(restorations) != tiles/50 || touched != tiles/50 {
			b.Fatal("expected both tiles of every spread by the player")
		}
	}
}
