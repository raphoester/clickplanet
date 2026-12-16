package jury

import (
	"context"
	"testing"
	"time"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/detect"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/warnings"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubBanner struct{}

type fixedWatchdog struct {
	name    string
	verdict detect.Verdict
}

func (w *fixedWatchdog) Name() string { return w.name }

func (w *fixedWatchdog) Enabled() bool { return true }

func (w *fixedWatchdog) Attempted(detect.Click) {}

func (w *fixedWatchdog) Watch(detect.Click) (detect.Verdict, detect.Evidence) {
	return w.verdict, detect.Evidence{}
}

func (w *fixedWatchdog) Committed(detect.Click) {}

func (stubBanner) Flag(context.Context, bans.Caller, *antibotv1.BanCause) (bans.Sentence, bool, error) {
	return bans.Sentence{Flags: 1}, true, nil
}

func (stubBanner) Pardoned(context.Context, bans.Caller) (bool, error) { return false, nil }

func (stubBanner) Flagged(context.Context) (int, error) { return 0, nil }

func (stubBanner) Enforcing() bool { return true }

func stubWarner(clock cptime.Clock) *warnings.Book {
	return warnings.NewBook(stubBanner{}, clock, warnings.NewMemoryStore(), &warnings.MemoryFeed{})
}

func inspect(t *testing.T, j *Jury, click detect.Click) {
	t.Helper()
	require.NoError(t, j.Inspect(t.Context(), click))
}

func TestSweepForgetsIdleCallers(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC))

	j := New(Config{TrackWindow: time.Minute}, shipped, stubBanner{}, stubWarner(clock), &MemoryTurns{}, clock, Hooks{})

	inspect(t, j, detect.Click{Scope: "caller", Tile: 1, Country: "FR", At: clock.Now()})
	require.True(t, j.Examine("caller", "", false).Tracked)

	clock.Advance(2 * time.Hour)
	j.sweep()

	assert.False(t, j.Examine("caller", "", false).Tracked, "without this the map keeps an entry for every caller that ever clicked")
}

func TestTheCountryTallyIsCapped(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC))

	j := New(Config{}, shipped, stubBanner{}, stubWarner(clock), &MemoryTurns{}, clock, Hooks{})

	for i := range 100 {
		inspect(t, j, detect.Click{
			Scope:   "spreader",
			Tile:    uint32(i),
			Country: string(rune('A'+i%26)) + string(rune('A'+i/26)),
			At:      clock.Now(),
		})
	}

	assert.LessOrEqual(t, len(j.callers["spreader"].countries), maxTrackedCountries,
		"a client must not be able to spend memory by cycling through country codes")
}

func TestOnlyTheLastFewTilesAreKept(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC))

	j := New(Config{}, shipped, stubBanner{}, stubWarner(clock), &MemoryTurns{}, clock, Hooks{})

	for i := range uint32(100) {
		inspect(t, j, detect.Click{Scope: "caller", Tile: i, Country: "FR", At: clock.Now()})
	}

	assert.Len(t, j.callers["caller"].tiles, keptTiles)
}

func TestTheSweepReportsWhoIsStanding(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC))

	standing := map[string]int{}

	unsure := &fixedWatchdog{name: "unsure", verdict: detect.Suspect}
	sure := &fixedWatchdog{name: "sure", verdict: detect.Clear}

	j := New(Config{TrackWindow: time.Hour}, shipped, stubBanner{}, stubWarner(clock), &MemoryTurns{}, clock, Hooks{
		OnStanding: func(watchdog string, level detect.Verdict, callers int) {
			standing[watchdog+" "+level.String()] = callers
		},
	}, unsure, sure)

	inspect(t, j, detect.Click{Scope: "stale", At: clock.Now()})
	clock.Advance(20 * time.Minute)

	inspect(t, j, detect.Click{Scope: "first", At: clock.Now()})
	inspect(t, j, detect.Click{Scope: "second", At: clock.Now()})

	sure.verdict = detect.Certain
	inspect(t, j, detect.Click{Scope: "third", At: clock.Now()})

	j.sweep()

	assert.Equal(t, map[string]int{
		"unsure suspect": 3,
		"unsure certain": 0,
		"sure suspect":   1,
		"sure certain":   1,
	}, standing, "every watchdog and level, zero included, or a gauge never falls back")
}
