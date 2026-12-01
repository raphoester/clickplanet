package leave_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence/inmemory_visit_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence/usecases/leave_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ada = players.AccountID{15: 1}
)

type fakeLastSeen struct {
	left map[players.AccountID]time.Time
	err  error
}

func (f *fakeLastSeen) Left(_ context.Context, account players.AccountID, at time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.left[account] = at
	return nil
}

func visited() *inmemory_visit_storage.Storage {
	visits := inmemory_visit_storage.New(cptime.NewFixedClock(now))
	visits.Record(presence.NewVisit(ada, players.NamedPlayer(players.ProfileSnapshot{Name: "Ada_L"}.Restore()), "aaaaaa", "fr", now))
	return visits
}

func TestTheAccountLeavesTheRosterAndIsKeptAsLeftNow(t *testing.T) {
	visits, lastSeen := visited(), &fakeLastSeen{left: map[players.AccountID]time.Time{}}

	err := leave_usecase.New(visits, lastSeen, cptime.NewFixedClock(now)).Execute(t.Context(), ada)

	require.NoError(t, err)
	assert.Empty(t, visits.Visits())
	assert.Equal(t, map[players.AccountID]time.Time{ada: now}, lastSeen.left)
}

func TestAFailureToKeepTheLeaveIsAnErrorButTheRosterLetsItGo(t *testing.T) {
	visits := visited()

	err := leave_usecase.New(visits, &fakeLastSeen{err: errors.New("postgres is down")}, cptime.NewFixedClock(now)).Execute(t.Context(), ada)

	require.Error(t, err)
	assert.Empty(t, visits.Visits())
}
