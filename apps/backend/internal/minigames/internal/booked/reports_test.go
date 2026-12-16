package booked_test

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

func TestOneReportPerSeatAcrossTheEndOfAMatch(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	setup := setupOf(match)
	setup.Teams[0].Players = append(setup.Teams[0].Players, cleo)
	require.NoError(t, f.booked.Book(t.Context(), records.Planes, setup))
	stats := booked.MatchStats{PlayedSeconds: 30, HiddenSeconds: 2}

	require.Eventually(t, func() bool {
		seat, err := f.booked.Report(match, ada, stats)
		return err == nil && seat == (booked.Seat{Game: records.Planes, Country: "fr"})
	}, time.Second, time.Millisecond*10)
	_, err := f.booked.Report(match, minigame.AccountID{15: 4}, stats)
	require.ErrorIs(t, err, booked.ErrNoReport)
	_, err = f.booked.Report(minigame.NewMatchID(), bob, stats)
	require.ErrorIs(t, err, booked.ErrNoReport)

	close(f.release)
	require.Eventually(t, func() bool { return f.shelf.written(match) }, time.Second, 10*time.Millisecond)
	f.clock.Advance(59 * time.Second)
	_, err = f.booked.Report(match, ada, stats)
	require.ErrorIs(t, err, booked.ErrNoReport)

	const calls = 16
	var group sync.WaitGroup
	results := make(chan booked.Seat, calls)
	for range calls {
		group.Go(func() {
			if seat, err := f.booked.Report(match, bob, stats); err == nil {
				results <- seat
			}
		})
	}
	group.Wait()
	require.Len(t, results, 1)
	assert.Equal(t, booked.Seat{Game: records.Planes, Country: "de"}, <-results)

	f.clock.Advance(time.Second)
	_, err = f.booked.Report(match, cleo, stats)
	require.ErrorIs(t, err, booked.ErrNoReport)
}

func TestInvalidStatsCannotSpendASeat(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), records.Planes, setupOf(match)))
	close(f.release)
	require.Eventually(t, func() bool { return f.shelf.written(match) }, time.Second, 10*time.Millisecond)
	for _, stats := range []booked.MatchStats{
		{RTTP50Ms: 200, RTTP95Ms: 1},
		{RTTP95Ms: math.MaxUint32},
		{TickGapP50Ms: 20},
		{TickGapP95Ms: 25},
		{TickGapMaxMs: math.MaxUint32},
		{TickGapsOver100Ms: math.MaxUint32},
		{TickGapsOver250Ms: 1},
		{Corrections: math.MaxUint32},
		{Knocks: math.MaxUint32},
		{CorrectionP50Tiles: -1},
		{CorrectionP50Tiles: math.NaN()},
		{CorrectionP50Tiles: 1, CorrectionP95Tiles: 0.9, CorrectionMaxTiles: 2},
		{CorrectionP95Tiles: -1},
		{CorrectionMaxTiles: math.Inf(1)},
		{CorrectionP95Tiles: math.NaN()},
		{CorrectionMaxTiles: math.NaN()},
		{ExtrapolatedShare: math.NaN()},
		{ExtrapolatedShare: 1.01},
		{FrozenShare: math.Inf(-1)},
		{FrozenShare: 2},
		{FPSP50: 1001},
		{FPSP5: 1},
		{FramesOver50Ms: math.MaxUint32},
		{PlayedSeconds: 301},
		{PlayedSeconds: math.NaN()},
		{HiddenSeconds: 1},
		{HiddenSeconds: math.NaN()},
	} {
		_, err := f.booked.Report(match, ada, stats)
		require.ErrorIs(t, err, booked.ErrInvalidStats, "%+v", stats)
	}
	_, err := f.booked.Report(match, ada, booked.MatchStats{PlayedSeconds: 120})
	require.NoError(t, err)
}

func TestAStoppedBookingCannotReport(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), records.Planes, setupOf(match)))
	require.Eventually(t, func() bool {
		_, err := f.booked.Report(match, ada, booked.MatchStats{})
		return err == nil
	}, time.Second, 10*time.Millisecond)
	f.booked.Stop(match)
	_, err := f.booked.Report(match, bob, booked.MatchStats{})
	require.ErrorIs(t, err, booked.ErrNoReport)
}
