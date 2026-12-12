package reverts_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_reverts_handler/reverts_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/postgres_revert_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite
	db    *cppg.Postgres
	store *postgres_revert_store.Store
	query *reverts_query.PostgresQuery
}

var at = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

const guest = "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "planet", migrations.FS)
	s.store = postgres_revert_store.New(s.db)
	s.query = reverts_query.NewPostgresQuery(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) ask(n byte, caller ledger.Caller, by reverts.Operator, asked time.Time) reverts.ID {
	id := reverts.ID{0: 1, 15: n}
	s.Require().NoError(s.store.Add(s.T().Context(), reverts.Asked(id, caller, n%2 == 0, by, asked)))
	return id
}

func (s *testSuite) reverts(caller ledger.Caller) []*planetv1.Revert {
	answer, err := s.query.Reverts(s.T().Context(), caller)
	s.Require().NoError(err)
	return answer.GetReverts()
}

func (s *testSuite) TestAPlayersRevertsComeNewestFirstWithWhoAskedThem() {
	operator := cpsession.AccountID{0: 2, 15: 9}
	first := s.ask(1, ledger.Caller{Account: guest}, reverts.OperatorOf(operator, ""), at)
	second := s.ask(2, ledger.Caller{Account: guest}, reverts.OperatorOf(cpsession.NoAccount, ""), at.Add(time.Minute))
	s.ask(3, ledger.Caller{Scope: "9.9.9.9"}, reverts.OperatorOf(operator, "Claude"), at)
	taken, found, err := s.store.Claim(s.T().Context(), at.Add(time.Second))
	s.Require().NoError(err)
	s.Require().True(found)
	s.Require().Equal(first, taken.TakeSnapshot().ID)
	result, err := taken.Done(reverts.Counts{Touched: 40, Held: 31, Restored: 30, Shields: 12}, at.Add(2*time.Minute))
	s.Require().NoError(err)
	_, err = s.store.Finish(s.T().Context(), result)
	s.Require().NoError(err)

	got := s.reverts(ledger.Caller{Account: guest})

	s.Require().Len(got, 2)
	s.True(proto.Equal(&planetv1.Revert{
		RevertId: second.String(), AccountId: guest, DryRun: true, State: planetv1.RevertState_REVERT_STATE_WAITING,
		AskedAt: timestamppb.New(at.Add(time.Minute)), ChangedAt: timestamppb.New(at.Add(time.Minute)),
	}, got[0]), "asked on the console: nobody; %v", got[0])
	s.True(proto.Equal(&planetv1.Revert{
		RevertId: first.String(), AccountId: guest, State: planetv1.RevertState_REVERT_STATE_DONE,
		AskedAt: timestamppb.New(at), ChangedAt: timestamppb.New(at.Add(2 * time.Minute)),
		OperatorAccountId: operator.String(), Touched: 40, Held: 31, Restored: 30, Shields: 12,
	}, got[1]), "%v", got[1])
}

func (s *testSuite) TestAScopesRevertsAreNotItsAccounts() {
	s.ask(1, ledger.Caller{Scope: "9.9.9.9"}, reverts.OperatorOf(cpsession.NoAccount, "Claude"), at)
	s.ask(2, ledger.Caller{Account: guest}, reverts.OperatorOf(cpsession.NoAccount, ""), at)

	got := s.reverts(ledger.Caller{Scope: "9.9.9.9"})

	s.Require().Len(got, 1)
	s.Equal("9.9.9.9", got[0].GetScope())
	s.Empty(got[0].GetAccountId())
	s.Equal("Claude", got[0].GetClient())
	s.Empty(s.reverts(ledger.Caller{Scope: "8.8.8.8"}))
}

func (s *testSuite) TestOnlyTheLastTwentyAreShown() {
	for n := range byte(25) {
		s.ask(n, ledger.Caller{Account: guest}, reverts.OperatorOf(cpsession.NoAccount, ""), at.Add(time.Duration(n)*time.Minute))
	}

	got := s.reverts(ledger.Caller{Account: guest})

	s.Require().Len(got, 20)
	s.Equal(reverts.ID{0: 1, 15: 24}.String(), got[0].GetRevertId())
	s.Equal(reverts.ID{0: 1, 15: 5}.String(), got[19].GetRevertId())
}

func (s *testSuite) TestARevertThatNamesNobodyIsNobodysRevert() {
	s.ask(1, ledger.Caller{Account: guest}, reverts.OperatorOf(cpsession.NoAccount, ""), at)
	account, err := ledger.AccountIDOf(guest)
	s.Require().NoError(err)
	s.Require().NoError(s.store.Forget(s.T().Context(), account))

	s.Empty(s.reverts(ledger.Caller{Account: guest}))
}
