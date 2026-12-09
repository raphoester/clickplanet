package match

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

// The cut's worst case: France holds every tile of the largest board, d79, but the other nation's capital, and a loss
// walks it whole and cuts nothing.
func BenchmarkTheCutWalksTheLargestBoardWhole(b *testing.B) {
	board, err := cpboards.Named(cpboards.Files(), "d79")
	require.NoError(b, err)
	g, err := ground.Load(board)
	require.NoError(b, err)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	r := rules.Rules{
		Seats: 2, SeatsPerNation: 1, Length: 10 * time.Minute, Countdown: time.Minute, ClicksPerSec: 100, ClickBurst: 1000, EnemyClickCost: 1,
		Bots: rules.Normal, NearKm: 1500, CapitalsApart: 6, Loot: rules.TheLoot(), Size: rules.Huge, KnockOut: rules.Blank,
		CapitalShields: g.CapitalShields(),
	}
	m, err := New(ID(uuid.New()), g, r, Player{Guest: "guest-1", Name: "Guest 1"}, "fr", now)
	require.NoError(b, err)
	require.True(b, m.Tick(now.Add(time.Minute), rand.New(rand.NewPCG(1, 2))).Started) //nolint:gosec // bots.
	var all []ground.Tile
	for tile := ground.Tile(1); uint32(tile) <= g.Tiles(); tile++ {
		if tile != m.nations[1].Capital {
			all = append(all, tile)
		}
	}
	m.Hold(0, all...)
	m.cutFrom(0)
	held := m.tiles[0]

	for b.Loop() {
		m.cutFrom(0)
	}

	require.Equal(b, held, m.tiles[0])
	b.ReportMetric(float64(held), "tiles")
}
