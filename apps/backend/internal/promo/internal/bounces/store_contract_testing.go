//go:build testing

package bounces

import (
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var contractNoon = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func (s *StoreContractSuite) bounced(address string) bool {
	bounced, err := s.store.Bounced(s.T().Context(), Of(cpmailAddress(address)))
	s.Require().NoError(err)
	return bounced
}

func (s *StoreContractSuite) TestAnAddressBouncedIsKeptInAnyCaseUntilItsAccountIsForgotten() {
	ada, bob := AccountID{15: 1}, AccountID{15: 2}
	s.Require().NoError(s.store.Keep(s.T().Context(), "Ada@Example.com", ada, contractNoon))
	s.Require().NoError(s.store.Keep(s.T().Context(), "ada@example.com", bob, contractNoon), "kept again")
	s.Require().NoError(s.store.Keep(s.T().Context(), "bob@example.com", bob, contractNoon))

	s.True(s.bounced("ADA@example.COM"))
	s.False(s.bounced("cyd@example.com"))

	s.Require().NoError(s.store.Forget(s.T().Context(), ada))
	s.Require().NoError(s.store.Forget(s.T().Context(), ada), "forgotten twice")
	s.False(s.bounced("ada@example.com"), "the first account kept it, and took it with it")
	s.True(s.bounced("bob@example.com"))
}

func cpmailAddress(address string) cpmail.Address { return cpmail.Address(address) }
