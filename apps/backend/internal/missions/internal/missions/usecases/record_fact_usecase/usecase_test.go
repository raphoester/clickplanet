package record_fact_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/inmemory_mission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/payroll"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/record_fact_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type countingPlanet struct {
	asked int
}

func (p *countingPlanet) World(context.Context) (missions.World, error) {
	p.asked++
	return missions.World{Territories: []missions.Territory{{Flag: "dz", Tiles: 9_000}}}, nil
}

type pledged string

func (p pledged) FlagOf(context.Context, missions.AccountID) (string, error) { return string(p), nil }

type recordingPayroll struct {
	paid []missions.AccountID
}

func (p *recordingPayroll) Pay(_ context.Context, account missions.AccountID, _ time.Time) error {
	p.paid = append(p.paid, account)
	return nil
}

type failingPayroll struct{}

func (failingPayroll) Pay(context.Context, missions.AccountID, time.Time) error {
	return errors.New("player is down")
}

type signedIn bool

func (s signedIn) Linked(context.Context, missions.AccountID) (bool, error) { return bool(s), nil }

type recordingStreams struct {
	woken []missions.AccountID
}

func (s *recordingStreams) Publish(account missions.AccountID) {
	s.woken = append(s.woken, account)
}

type countingTransactioner struct {
	opened int
}

func (c *countingTransactioner) InTx(ctx context.Context, do func(ctx context.Context) error) error {
	c.opened++
	return cpatomic.FakeTransactioner{}.InTx(ctx, do) //nolint:wrapcheck // a fake.
}

var (
	at    = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	ada   = missions.AccountID{15: 1}
	grace = missions.AccountID{15: 2}
	on    = missions.Rules{MaxDonePerDay: 5, Open: 1}
	off   = missions.Rules{Off: true, MaxDonePerDay: 5, Open: 1}
	bank  = missions.TakeFor{Flag: "fr", Goal: 3}
)

// A store where the account has the bank open, drawn an hour before at.
func storeWithBank(t *testing.T, accounts ...missions.AccountID) *inmemory_mission_store.Store {
	t.Helper()

	store := inmemory_mission_store.New()
	for _, account := range accounts {
		require.NoError(t, store.Keep(t.Context(), account, missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: missions.MissionID{14: account[15], 15: 1}, Order: bank}, Number: 1,
			DrawnAt: at.Add(-time.Hour),
		}))
	}
	return store
}

type setUp struct {
	store        *inmemory_mission_store.Store
	planet       *countingPlanet
	outbox       *cpatomic.FakeOutbox
	streams      *recordingStreams
	transactions *countingTransactioner
	payroll      record_fact_usecase.Payroll
	rules        missions.Rules
}

func (s setUp) useCase() *record_fact_usecase.UseCase {
	rules := func() missions.Rules { return s.rules }
	return record_fact_usecase.New(missions.NewBriefing(s.store, s.planet, pledged("fr"), rules), s.store, s.store, rules,
		s.transactions, s.outbox, s.payroll, s.streams)
}

func newSetUp(t *testing.T, accounts ...missions.AccountID) setUp {
	t.Helper()

	return setUp{
		store: storeWithBank(t, accounts...), planet: &countingPlanet{}, outbox: &cpatomic.FakeOutbox{},
		streams: &recordingStreams{}, transactions: &countingTransactioner{}, payroll: &recordingPayroll{}, rules: on,
	}
}

func take(account missions.AccountID, position uint64, index uint32) record_fact_usecase.In {
	return record_fact_usecase.In{Account: account, At: at, Fact: missions.Take{Flag: "fr", Position: position, Index: index}}
}

func first(t *testing.T, store *inmemory_mission_store.Store, account missions.AccountID) missions.DrawnSnapshot {
	t.Helper()

	slate, err := store.Slate(t.Context(), account, missions.Since(at))
	require.NoError(t, err)
	return slate.Snapshot().Missions[0]
}

func doneTold(outbox *cpatomic.FakeOutbox) []*missionsv1.MissionsDone {
	var told []*missionsv1.MissionsDone
	for _, recorded := range outbox.Recorded() {
		if done, ok := recorded.(*missionsv1.MissionsDone); ok {
			told = append(told, done)
		}
	}
	return told
}

func TestATakeCountsOnTheMissionsOpenThenAndKeepsItsMark(t *testing.T) {
	s := newSetUp(t, ada)

	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 41, 0)))

	assert.Equal(t, uint32(1), first(t, s.store, ada).Progress)
	slate, err := s.store.Slate(t.Context(), ada, missions.Since(at))
	require.NoError(t, err)
	assert.Equal(t, missions.LedgerMark{Position: 41, Index: 1}, slate.Snapshot().Counted.TakesBelow)
	assert.Zero(t, s.planet.asked, "the slate is full: nothing is drawn")
}

func TestASpreadCountsEachTileItTookOnce(t *testing.T) {
	s := newSetUp(t, ada)

	for range 2 {
		for index := range uint32(2) {
			require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 41, index)))
		}
	}

	assert.Equal(t, uint32(2), first(t, s.store, ada).Progress, "one ledger event, two takes, told twice")
}

func TestABatchCountsEachAccountsTakesInOneTransactionAndWakesEachOnce(t *testing.T) {
	s := newSetUp(t, ada, grace)

	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 1, 0), take(grace, 1, 1), take(ada, 2, 0)))

	assert.Equal(t, 2, s.transactions.opened)
	assert.Equal(t, uint32(2), first(t, s.store, ada).Progress)
	assert.Equal(t, uint32(1), first(t, s.store, grace).Progress)
	assert.Equal(t, []missions.AccountID{ada, grace}, s.streams.woken)
}

func TestWhileTheRulesAreOffAFactCountsNothingAndNothingIsDrawn(t *testing.T) {
	s := newSetUp(t)
	s.rules = off

	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 1, 0)))

	assert.Zero(t, s.planet.asked)
	slate, err := s.store.Slate(t.Context(), ada, missions.Since(at))
	require.NoError(t, err)
	assert.Empty(t, slate.Snapshot().Missions)
}

func TestAFactOfAnAccountWithNoMissionOpenDrawsOne(t *testing.T) {
	s := newSetUp(t)

	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 1, 0)))

	assert.Equal(t, 1, s.planet.asked)
	assert.Equal(t, at, first(t, s.store, ada).DrawnAt)
}

func TestTheFactThatFinishesAMissionTellsWhatTheAccountHasDoneInAllAndPays(t *testing.T) {
	s := newSetUp(t, ada)
	payments := &recordingPayroll{}
	s.payroll = payments

	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 1, 0), take(ada, 2, 0)))
	require.Empty(t, doneTold(s.outbox), "one short of the bank")
	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 3, 0)))
	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 4, 0)))

	require.Len(t, doneTold(s.outbox), 1, "the take that finished the bank told it, the next nothing")
	assert.True(t, proto.Equal(&missionsv1.MissionsDone{AccountId: ada.String(), DoneInAll: 1, ByKind: []*missionsv1.KindDone{
		{Kind: missionsv1.MissionKind_MISSION_KIND_TAKE_FOR, Done: 1, Goals: 3},
	}}, doneTold(s.outbox)[0]), doneTold(s.outbox)[0])
	assert.Equal(t, []missions.AccountID{ada}, payments.paid)
	assert.Equal(t, 1, s.planet.asked, "the next take drew the next mission")
}

func TestAMissionFinishedMidBatchIsToldOnce(t *testing.T) {
	s := newSetUp(t, ada)
	batch := []record_fact_usecase.In{take(ada, 1, 0), take(ada, 2, 0), take(ada, 3, 0), take(ada, 4, 0)}

	require.NoError(t, s.useCase().Execute(t.Context(), batch...))
	require.NoError(t, s.useCase().Execute(t.Context(), batch...))

	assert.Len(t, doneTold(s.outbox), 1, "the batch told again finished nothing")
}

func TestAGuestIsToldItsMissionsDoneAndIsNotPaid(t *testing.T) {
	s := newSetUp(t, grace)
	s.payroll = payroll.New(s.store, signedIn(false), s.outbox)

	require.NoError(t, s.useCase().Execute(t.Context(), take(grace, 1, 0), take(grace, 2, 0), take(grace, 3, 0)))

	require.Len(t, s.outbox.Recorded(), 1, "no MissionsPaid: a guest is paid once it signs in")
	assert.Equal(t, uint64(1), doneTold(s.outbox)[0].GetDoneInAll())
}

func TestASignedInAccountIsToldItsMissionsDoneThenPaid(t *testing.T) {
	s := newSetUp(t, ada)
	s.payroll = payroll.New(s.store, signedIn(true), s.outbox)

	require.NoError(t, s.useCase().Execute(t.Context(), take(ada, 1, 0), take(ada, 2, 0), take(ada, 3, 0)))

	recorded := s.outbox.Recorded()
	require.Len(t, recorded, 2)
	assert.IsType(t, &missionsv1.MissionsDone{}, recorded[0])
	assert.True(t, proto.Equal(&missionsv1.MissionsPaid{AccountId: ada.String(), PaidInAll: 1}, recorded[1]))
}

func TestAPaymentThatFailsTellsNothing(t *testing.T) {
	s := newSetUp(t, ada)
	s.payroll = failingPayroll{}

	require.Error(t, s.useCase().Execute(t.Context(), take(ada, 1, 0), take(ada, 2, 0), take(ada, 3, 0)))

	assert.Empty(t, s.outbox.Recorded(), "the fact is told again, and tells it then")
}
