package record_stats_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var (
	at  = time.Date(2026, 9, 17, 23, 59, 0, 0, time.UTC)
	ada = accounts.AccountID{15: 1}
)

func TestEachChangeIsRecordedAndSaysTheStatsChanged(t *testing.T) {
	store := inmemory_stats_store.New()
	events := cpredis.NewRecordedEvents()
	useCase := record_stats_usecase.New(store, events, cpatomic.FakeTransactioner{}, &stats.ToldCoins{})

	require.NoError(t, useCase.Execute(t.Context(), record_stats_usecase.In{Account: ada, Change: stats.TakeAt(0, 0, at)}))
	require.NoError(t, useCase.Execute(t.Context(), record_stats_usecase.In{Account: ada, Change: stats.BombAt(1, 0)}))

	counted, err := store.Stats(t.Context(), ada)
	require.NoError(t, err)
	assert.Equal(t, stats.NewStats(ada).WithTake(0, 0, at).WithBomb(1, 0), counted)
	require.Len(t, events.Published(), 2)
	assert.True(t, proto.Equal(&progressionv1.StatsChanged{AccountId: ada.String()}, events.Published()[1]))
}

func TestTheCoinsAreToldTheDaysPlayedOnlyWhenADayIsAdded(t *testing.T) {
	store := inmemory_stats_store.New()
	coins := &stats.ToldCoins{}
	useCase := record_stats_usecase.New(store, cpredis.NewRecordedEvents(), cpatomic.FakeTransactioner{}, coins)

	require.NoError(t, useCase.Execute(t.Context(), record_stats_usecase.In{Account: ada, Change: stats.TakeAt(0, 0, at)}))
	require.NoError(t, useCase.Execute(t.Context(), record_stats_usecase.In{Account: ada, Change: stats.TakeAt(1, 0, at)}))
	require.NoError(t, useCase.Execute(t.Context(), record_stats_usecase.In{Account: ada, Change: stats.BombAt(1, 0)}))
	require.NoError(t, useCase.Execute(t.Context(), record_stats_usecase.In{
		Account: ada, Change: stats.TakeAt(2, 0, at.Add(24*time.Hour)),
	}))

	assert.Equal(t, []uint64{1, 2}, coins.Told(), "the first take of each day")
}
