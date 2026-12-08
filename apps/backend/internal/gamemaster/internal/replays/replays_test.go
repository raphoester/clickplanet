package replays_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
)

var (
	seasonZeroEnds  = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)
	seasonOneStarts = seasonZeroEnds.Add(16 * time.Hour)
	seasonOneEnds   = seasonOneStarts.Add(28 * 24 * time.Hour)
)

func TestEachPartOfASealedSeasonIsDueOnceOldestFirst(t *testing.T) {
	sealed := []season.Window{
		{Number: 0, StartsAt: season.Origin, EndsAt: seasonZeroEnds, Finale: season.Finale{
			Length: 2 * time.Hour, Set: "rush", Times: schedule.Times(3),
		}},
		{Number: 1, StartsAt: seasonOneStarts, EndsAt: seasonOneEnds},
	}

	due := replays.DueOf(sealed, []replays.Part{{Season: 0}})

	assert.Equal(t, []replays.Due{
		{
			Part:   replays.Part{Season: 0, Finale: true},
			Frames: replays.Frames{Since: seasonZeroEnds.Add(-2 * time.Hour), Until: seasonZeroEnds, Step: 10 * time.Second},
		},
		{
			Part:   replays.Part{Season: 1},
			Frames: replays.Frames{Since: seasonOneStarts, Until: seasonOneEnds, Step: 30 * time.Minute},
		},
	}, due, "a season with no finale has none to build, and a part built is not built again")
}
