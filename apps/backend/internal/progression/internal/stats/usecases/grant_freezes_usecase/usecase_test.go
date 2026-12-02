package grant_freezes_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var (
	ada  = accounts.AccountID{15: 1}
	noon = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	gift = stats.FreezeGrant{ID: "operator:gift", Freezes: 2}
)

type fixture struct {
	stats   *inmemory_stats_store.Store
	events  *cpredis.RecordedEvents
	useCase *grant_freezes_usecase.UseCase
}

func setUp(t *testing.T) fixture {
	t.Helper()

	store, events := inmemory_stats_store.New(), cpredis.NewRecordedEvents()
	require.NoError(t, store.Record(t.Context(), ada, stats.TakeAt(0, 0, noon)))
	return fixture{
		stats:   store,
		events:  events,
		useCase: grant_freezes_usecase.New(store, record_stats_usecase.New(store, events, cpatomic.FakeTransactioner{}, &stats.ToldCoins{}), func() stats.FreezeRules { return stats.FreezeRules{Held: 3} }),
	}
}

func (f fixture) held(t *testing.T) uint32 {
	t.Helper()

	counted, err := f.stats.Stats(t.Context(), ada)
	require.NoError(t, err)
	return counted.FreezesHeld()
}

func TestAGrantIsKeptAndTold(t *testing.T) {
	f := setUp(t)

	granted, err := f.useCase.Execute(t.Context(), grant_freezes_usecase.In{Account: ada, Grant: gift})

	require.NoError(t, err)
	assert.Equal(t, uint32(0), granted.Before.FreezesHeld())
	assert.Equal(t, uint32(2), granted.After.FreezesHeld())
	assert.Equal(t, uint32(2), f.held(t))
	require.Len(t, f.events.Published(), 1)
	assert.True(t, proto.Equal(&progressionv1.StatsChanged{AccountId: ada.String()}, f.events.Published()[0]))
}

func TestADryRunAnswersTheGrantAndKeepsNothing(t *testing.T) {
	f := setUp(t)

	granted, err := f.useCase.Execute(t.Context(), grant_freezes_usecase.In{Account: ada, Grant: gift, DryRun: true})

	require.NoError(t, err)
	assert.Equal(t, uint32(2), granted.After.FreezesHeld())
	assert.Zero(t, f.held(t))
	assert.Empty(t, f.events.Published())
}

func TestAGrantToldTwiceGivesItsFreezesOnce(t *testing.T) {
	f := setUp(t)
	_, err := f.useCase.Execute(t.Context(), grant_freezes_usecase.In{Account: ada, Grant: gift})
	require.NoError(t, err)

	_, err = f.useCase.Execute(t.Context(), grant_freezes_usecase.In{Account: ada, Grant: gift})

	require.ErrorIs(t, err, stats.ErrGrantedAlready)
	assert.Equal(t, uint32(2), f.held(t))
}

func TestAGrantPastTheRulesIsRefusedAndKeepsNothing(t *testing.T) {
	f := setUp(t)

	_, err := f.useCase.Execute(t.Context(), grant_freezes_usecase.In{
		Account: ada, Grant: stats.FreezeGrant{ID: "operator:many", Freezes: 4},
	})

	require.ErrorIs(t, err, stats.ErrFreezesFull)
	assert.Zero(t, f.held(t))
}

func TestAnAccountWithNoStatsIsRefused(t *testing.T) {
	f := setUp(t)

	_, err := f.useCase.Execute(t.Context(), grant_freezes_usecase.In{Account: accounts.AccountID{15: 9}, Grant: gift})

	require.ErrorIs(t, err, stats.ErrNoStats)
}
