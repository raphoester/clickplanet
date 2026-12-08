package payroll_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/inmemory_mission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/payroll"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type accounts struct {
	linked bool
	asked  int
}

func (a *accounts) Linked(context.Context, missions.AccountID) (bool, error) {
	a.asked++
	return a.linked, nil
}

var (
	now = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	ada = missions.AccountID{15: 1}
)

// The account's mission of this number, drawn an hour before now, done at done unless zero.
func keep(t *testing.T, store *inmemory_mission_store.Store, number int, done time.Time, paid bool) {
	t.Helper()

	progress := uint32(0)
	if !done.IsZero() {
		progress = 3
	}
	require.NoError(t, store.Keep(t.Context(), ada, missions.DrawnSnapshot{
		Mission: missions.MissionSnapshot{ID: missions.MissionID{15: byte(number)}, Order: missions.CatchBoxes{Goal: 3}}, //nolint:gosec // a few numbers.
		Number:  number, DrawnAt: now.Add(-time.Hour), Progress: progress, DoneAt: done, Paid: paid,
	}))
}

func pay(t *testing.T, paying payroll.Payroll, at time.Time) error {
	t.Helper()

	return cpatomic.FakeTransactioner{}.InTx(t.Context(), func(ctx context.Context) error {
		return paying.Pay(ctx, ada, at)
	})
}

func paidOf(t *testing.T, store *inmemory_mission_store.Store) []bool {
	t.Helper()

	slate, err := store.Slate(t.Context(), ada, time.Time{})
	require.NoError(t, err)
	kept := slate.Snapshot().Missions
	paid := make([]bool, 0, len(kept))
	for _, each := range kept {
		paid = append(paid, each.Paid)
	}
	return paid
}

func TestASignedInAccountIsPaidEachMissionDoneOnceAndGrantedNoCharge(t *testing.T) {
	store, outbox := inmemory_mission_store.New(), &cpatomic.FakeOutbox{}
	keep(t, store, 1, now, false)
	keep(t, store, 2, time.Time{}, false)
	paying := payroll.New(store, &accounts{linked: true}, outbox)

	require.NoError(t, pay(t, paying, now))
	require.NoError(t, pay(t, paying, now))

	require.Len(t, outbox.Recorded(), 1, "a mission pays XP, which progression counts: no planet.v1.GrantCharges")
	assert.True(t, proto.Equal(&missionsv1.MissionsPaid{AccountId: ada.String(), PaidInAll: 1}, outbox.Recorded()[0]))
	assert.Equal(t, []bool{true, false}, paidOf(t, store))
}

func TestTheMissionsPaidCountEveryMissionOfTheAccount(t *testing.T) {
	store, outbox := inmemory_mission_store.New(), &cpatomic.FakeOutbox{}
	keep(t, store, 1, now.Add(-time.Hour), true)
	keep(t, store, 2, now.Add(-time.Hour), true)
	keep(t, store, 3, now, false)

	require.NoError(t, pay(t, payroll.New(store, &accounts{linked: true}, outbox), now))

	assert.True(t, proto.Equal(&missionsv1.MissionsPaid{AccountId: ada.String(), PaidInAll: 3}, outbox.Recorded()[0]))
}

func TestAGuestIsNotPaidYet(t *testing.T) {
	store, outbox := inmemory_mission_store.New(), &cpatomic.FakeOutbox{}
	keep(t, store, 1, now, false)

	require.NoError(t, pay(t, payroll.New(store, &accounts{linked: false}, outbox), now))

	assert.Empty(t, outbox.Recorded())
	assert.Equal(t, []bool{false}, paidOf(t, store), "it is paid when it signs in")
}

func TestAMissionDoneTwoDaysBeforeIsPaidNoMore(t *testing.T) {
	store, outbox := inmemory_mission_store.New(), &cpatomic.FakeOutbox{}
	keep(t, store, 1, now, false)

	require.NoError(t, pay(t, payroll.New(store, &accounts{linked: true}, outbox), now.Add(missions.Lapse+missions.Window)))

	assert.Empty(t, outbox.Recorded())
}

func TestWithNothingDonePlayerIsNotAsked(t *testing.T) {
	asked, store, outbox := &accounts{linked: true}, inmemory_mission_store.New(), &cpatomic.FakeOutbox{}
	keep(t, store, 1, time.Time{}, false)

	require.NoError(t, pay(t, payroll.New(store, asked, outbox), now))

	assert.Zero(t, asked.asked)
	assert.Empty(t, outbox.Recorded())
}
