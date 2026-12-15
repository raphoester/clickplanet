package packsale_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
)

var (
	starts = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	ends   = time.Date(2026, 12, 27, 22, 59, 0, 0, time.UTC)
)

func christmas() packsale.Snapshot {
	return packsale.Snapshot{Name: packsale.Christmas, PercentOff: 30, From: starts, Until: ends}
}

func TestASaleRunsFromItsStartUntilItsEnd(t *testing.T) {
	sale, err := christmas().Restore()
	require.NoError(t, err)

	assert.False(t, sale.Runs(starts.Add(-time.Second)))
	assert.True(t, sale.Runs(starts))
	assert.True(t, sale.Runs(ends.Add(-time.Second)))
	assert.False(t, sale.Runs(ends))
	assert.Equal(t, sale, sale.At(starts))
	assert.Equal(t, packsale.Sale{}, sale.At(ends))
	assert.Equal(t, christmas(), sale.TakeSnapshot())
}

func TestTheZeroSaleNeverRunsAndKeepsTheListPrice(t *testing.T) {
	assert.False(t, packsale.Sale{}.Runs(starts))
	assert.Equal(t, uint32(980), packsale.Sale{}.Price(980))
}

func TestASalePriceRoundsUpOnceToAWholeCent(t *testing.T) {
	sale, err := packsale.Snapshot{Name: packsale.Plain, PercentOff: 33, From: starts, Until: ends}.Restore()
	require.NoError(t, err)
	assert.Equal(t, uint32(134), sale.Price(200))
	assert.Equal(t, uint32(657), sale.Price(980), "656.6 is paid as 657")
	half, err := packsale.Snapshot{Name: packsale.BlackFriday, PercentOff: 50, From: starts, Until: ends}.Restore()
	require.NoError(t, err)
	assert.Equal(t, uint32(3000), half.Price(6000))
}

func TestASaleOfNoKnownNameNoPercentOrNoTimeIsRefused(t *testing.T) {
	for name, change := range map[string]func(*packsale.Snapshot){
		"no name":        func(s *packsale.Snapshot) { s.Name = "" },
		"another name":   func(s *packsale.Snapshot) { s.Name = "halloween" },
		"nothing off":    func(s *packsale.Snapshot) { s.PercentOff = 0 },
		"all off":        func(s *packsale.Snapshot) { s.PercentOff = 100 },
		"no start":       func(s *packsale.Snapshot) { s.From = time.Time{} },
		"an end before":  func(s *packsale.Snapshot) { s.Until = starts.Add(-time.Hour) },
		"no time at all": func(s *packsale.Snapshot) { s.Until = starts },
	} {
		t.Run(name, func(t *testing.T) {
			snapshot := christmas()
			change(&snapshot)
			_, err := snapshot.Restore()
			require.ErrorIs(t, err, packsale.ErrInvalid)
		})
	}
}
