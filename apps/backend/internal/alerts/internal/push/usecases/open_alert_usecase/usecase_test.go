package open_alert_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/open_alert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

func TestTheFirstTapIsKept(t *testing.T) {
	store := push.NewInMemoryStore()
	send, err := push.SendSnapshot{
		ID: push.SendID{15: 1}, Account: push.AccountID{15: 1}, Device: push.DeviceAndroid, Ping: pings.PingID{15: 1}, SentAt: now,
	}.Restore()
	require.NoError(t, err)
	require.NoError(t, store.SaveSends(t.Context(), send))
	clock := cptime.NewFixedClock(now.Add(time.Minute))
	useCase := open_alert_usecase.New(clock, store, cpatomic.FakeTransactioner{})

	require.NoError(t, useCase.Execute(t.Context(), push.SendID{15: 1}))
	clock.Advance(time.Hour)
	require.NoError(t, useCase.Execute(t.Context(), push.SendID{15: 1}))

	assert.Equal(t, now.Add(time.Minute), store.Sends()[0].OpenedAt)
	require.ErrorIs(t, useCase.Execute(t.Context(), push.SendID{15: 2}), push.ErrNoSend)
}
