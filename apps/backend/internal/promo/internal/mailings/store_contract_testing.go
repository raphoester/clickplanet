//go:build testing

package mailings

import (
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
	// Keeps the sequence a mailing is of, where the store needs it kept.
	Keep func(sequences.Sequence)

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var (
	contractNoon = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	contractAda  = AccountID{15: 1}
	contractBob  = AccountID{15: 2}
)

func (s *StoreContractSuite) sequence(id byte, account AccountID, scenario scenarios.Name) sequences.Sequence {
	sequence := sequences.Start(sequences.SequenceID{15: id}, account, scenario, contractNoon, contractNoon)
	s.Keep(sequence)
	return sequence
}

func (s *StoreContractSuite) mailing(id byte, of sequences.Sequence, at time.Time) Mailing {
	return New(MailID{15: id}, of, scenarios.One, scenarios.English,
		[]audiences.Item{audiences.NewItem("s-1", "Kurdistan", "", "", contractNoon)}, at)
}

func (s *StoreContractSuite) TestAStepIsKeptOnce() {
	sequence := s.sequence(1, contractAda, "flag-waiting")

	kept, err := s.store.Keep(s.T().Context(), s.mailing(1, sequence, contractNoon))
	s.Require().NoError(err)
	s.True(kept)
	kept, err = s.store.Keep(s.T().Context(), s.mailing(2, sequence, contractNoon.Add(time.Minute)))
	s.Require().NoError(err)
	s.False(kept, "its sequence's step went already: never twice")

	kept, err = s.store.Keep(s.T().Context(),
		s.mailing(3, sequence.Moved(contractNoon.Add(time.Hour), 2), contractNoon.Add(time.Hour)))
	s.Require().NoError(err)
	s.True(kept, "its next step")
}

func (s *StoreContractSuite) TestTheCapReadsEachAccountsLatestMailOfAnyScenario() {
	ada, again, bob := s.sequence(1, contractAda, "flag-waiting"), s.sequence(2, contractAda, "flag-waiting-again"),
		s.sequence(3, contractBob, "flag-waiting")
	for id, mailing := range map[byte]Mailing{
		1: s.mailing(1, ada, contractNoon.Add(-30*time.Hour)),
		2: s.mailing(2, again, contractNoon.Add(-2*time.Hour)),
		3: s.mailing(3, bob, contractNoon.Add(-25*time.Hour)),
	} {
		_, err := s.store.Keep(s.T().Context(), mailing)
		s.Require().NoError(err, id)
	}

	latest, err := s.store.LatestSince(s.T().Context(), contractNoon.Add(-24*time.Hour))
	s.Require().NoError(err)
	s.Require().Len(latest, 1, "bob's is older than the cap's window")
	s.True(latest[contractAda].Equal(contractNoon.Add(-2 * time.Hour)))

	byEntry, err := s.store.LatestByEntry(s.T().Context())
	s.Require().NoError(err)
	s.Len(byEntry, 3)
	s.True(byEntry[sequences.Entry{Account: contractAda, Scenario: "flag-waiting"}].Equal(contractNoon.Add(-30 * time.Hour)))
}

func (s *StoreContractSuite) TestAForgottenAccountLeavesNoMail() {
	ada, bob := s.sequence(1, contractAda, "flag-waiting"), s.sequence(2, contractBob, "flag-waiting")
	for _, mailing := range []Mailing{s.mailing(1, ada, contractNoon), s.mailing(2, bob, contractNoon)} {
		_, err := s.store.Keep(s.T().Context(), mailing)
		s.Require().NoError(err)
	}

	s.Require().NoError(s.store.Forget(s.T().Context(), contractAda))
	s.Require().NoError(s.store.Forget(s.T().Context(), contractAda), "forgotten twice")

	latest, err := s.store.LatestByEntry(s.T().Context())
	s.Require().NoError(err)
	s.Equal([]sequences.Entry{{Account: contractBob, Scenario: "flag-waiting"}}, keysOf(latest))
}

func keysOf(latest map[sequences.Entry]time.Time) []sequences.Entry {
	entries := make([]sequences.Entry, 0, len(latest))
	for entry := range latest {
		entries = append(entries, entry)
	}
	return entries
}
