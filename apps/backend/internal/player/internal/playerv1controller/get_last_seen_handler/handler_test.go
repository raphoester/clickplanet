package get_last_seen_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/get_last_seen_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence/inmemory_visit_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type lastSeen map[players.AccountID]time.Time

func (s lastSeen) LastSeenAt(_ context.Context, account players.AccountID) (time.Time, error) {
	return s[account], nil
}

func TestLastSeenUsesTheVisitWhilePresentAndTheProjectionAfterward(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	ada, guest := players.AccountID{15: 1}, players.AccountID{15: 2}
	kept := now.Add(-time.Hour)
	visits := inmemory_visit_storage.New(cptime.NewFixedClock(now))
	handler := get_last_seen_handler.New(visits, lastSeen{ada: kept})
	visits.Record(presence.NewVisit(guest, players.GuestPlayer("a1b2c3"), "", "vn", now))

	read := func(account players.AccountID) *playerv1.GetLastSeenResponse {
		res, err := handler.GetLastSeen(t.Context(), connect.NewRequest(&playerv1.GetLastSeenRequest{AccountId: account.String()}))
		require.NoError(t, err)
		return res.Msg
	}
	assert.Equal(t, now, read(guest).GetLastSeenAt().AsTime())
	assert.Equal(t, kept, read(ada).GetLastSeenAt().AsTime())
	visits.Forget(guest)
	assert.Nil(t, read(guest).GetLastSeenAt())
}
