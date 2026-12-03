//go:build testing

package credits

import (
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

// StoreContractSuite is what every Store keeps.
type StoreContractSuite struct {
	suite.Suite
	NewStore func() Store

	store Store
}

var (
	ada       = catalog.AccountID(uuid.MustParse("0b9a7c3e-2d1f-4a6b-8c5d-3e2f1a0b9c8d"))
	grantedAt = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
)

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

func (s *StoreContractSuite) TestACreditNeverKeptIsUnknown() {
	_, err := s.store.Credit(s.T().Context(), "coins:never")
	s.Require().ErrorIs(err, ErrUnknownCredit)
}

func (s *StoreContractSuite) TestACreditIsKeptHeldThenUsed() {
	held, err := Granted("coins:1", ada, grants.Month, Coins, grantedAt)
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), held))

	kept, err := s.store.Credit(s.T().Context(), "coins:1")
	s.Require().NoError(err)
	s.Equal(held.TakeSnapshot(), kept.TakeSnapshot())

	used, _, err := kept.Spent(ada, grants.FlagTarget("r-k3p9x2ma0b"), grantedAt.Add(time.Hour))
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), used))

	kept, err = s.store.Credit(s.T().Context(), "coins:1")
	s.Require().NoError(err)
	s.Equal(used.TakeSnapshot(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestEverySourceAndPeriodIsKept() {
	for i, source := range []Source{Coins, Operator} {
		for j, period := range []grants.Period{grants.Week, grants.Month, grants.Year} {
			id := CreditID(string(source) + ":" + string(period))
			credit, err := Granted(id, ada, period, source, grantedAt.Add(time.Duration(i*3+j)*time.Minute))
			s.Require().NoError(err)
			s.Require().NoError(s.store.Save(s.T().Context(), credit))
			kept, err := s.store.Credit(s.T().Context(), id)
			s.Require().NoError(err)
			s.Equal(credit.TakeSnapshot(), kept.TakeSnapshot())
		}
	}
}
