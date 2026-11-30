//go:build testing

package fronts

import (
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type StoreContractSuite struct {
	suite.Suite
	NewStore func() Store

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var (
	contractStart = time.Date(2026, 11, 30, 12, 0, 0, 123_000_000, time.UTC)
	ada           = accounts.AccountID{15: 1}
	bob           = accounts.AccountID{15: 2}
)

func took(position Position, index uint32, at time.Time, flag Country, from ...Country) Taken {
	return Taken{Part: Part{Position: position, Index: index}, At: at, Takes: takesOf(flag, from...)}
}

func takesOf(flag Country, from ...Country) Takes {
	tiles := map[Country]uint32{}
	for _, previous := range from {
		tiles[previous]++
	}
	return Takes{Flag: flag, From: tiles}
}

func (s *StoreContractSuite) record(account accounts.AccountID, change Change) {
	s.Require().NoError(s.store.Record(s.T().Context(), account, change))
}

func (s *StoreContractSuite) front(account accounts.AccountID) Front {
	read, err := s.store.Fronts(s.T().Context(), []accounts.AccountID{account})
	s.Require().NoError(err)
	s.Require().Len(read, 1)
	return read[0]
}

func (s *StoreContractSuite) tiles(account accounts.AccountID) map[Country]Tiles {
	return s.front(account).TakeSnapshot().Tiles
}

func (s *StoreContractSuite) TestAnAccountItKeepsNothingOfIsANewFront() {
	read, err := s.store.Fronts(s.T().Context(), []accounts.AccountID{ada, bob})

	s.Require().NoError(err)
	s.Equal([]Snapshot{NewFront(ada).TakeSnapshot(), NewFront(bob).TakeSnapshot()},
		[]Snapshot{read[0].TakeSnapshot(), read[1].TakeSnapshot()})
}

func (s *StoreContractSuite) TestEachTakeIsKeptForItsAccountWithWhatItCounted() {
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de", Nobody)))
	s.record(bob, Counting(took(41, 0, contractStart, "de", "fr")))

	s.Equal(Snapshot{
		Account:   ada,
		Tiles:     map[Country]Tiles{"fr": {For: 2}, "de": {Against: 1}},
		Heard:     true,
		HeardFrom: 40,
		Settled:   contractStart.Add(-Window),
		Counted:   map[Part]time.Time{},
		Forgotten: cpcolls.NewSet[Position](),
	}, s.front(ada).TakeSnapshot(), "the parts counted are the store's to read for a change, not the front's")
	s.Equal(map[Country]Tiles{"de": {For: 1}, "fr": {Against: 1}}, s.tiles(bob))
}

func (s *StoreContractSuite) TestAPartToldAgainInAnotherChangeIsNotCountedTwice() {
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de"), took(40, 4096, contractStart, "fr", "de")))
	s.record(ada, Counting(took(40, 4096, contractStart, "fr", "de")))
	s.record(ada, Counting(took(39, 0, contractStart, "fr", "de"), took(40, 0, contractStart, "fr", "de")))

	s.Equal(map[Country]Tiles{"fr": {For: 3}, "de": {Against: 3}}, s.tiles(ada), "the late one counts, the ones told again do not")
	s.Equal(Bound{Before: 39}, s.front(ada).Bound())
}

func (s *StoreContractSuite) TestAnEventForgottenIsTakenOffOnceWhetherToldBeforeOrAfterItsTakes() {
	forgotten := Forgotten{Position: 40, Takes: takesOf("fr", "de", "de")}
	s.record(ada, Forgetting(forgotten))
	s.Equal(map[Country]Tiles{"fr": {For: -2}, "de": {Against: -2}}, s.tiles(ada))

	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de", "de")))
	s.record(ada, Forgetting(forgotten))
	s.Equal(map[Country]Tiles{"fr": {}, "de": {}}, s.tiles(ada))

	s.record(bob, Counting(took(41, 0, contractStart, "fr", "de")))
	s.record(bob, Forgetting(Forgotten{Position: 41, Takes: takesOf("fr", "de")}))
	s.record(bob, Forgetting(Forgotten{Position: 41, Takes: takesOf("fr", "de")}))
	s.Equal(map[Country]Tiles{"fr": {}, "de": {}}, s.tiles(bob))
}

func (s *StoreContractSuite) TestAPartCountedBeforeTheSettledTimeIsNotKeptAndNotCountedAgain() {
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de")))
	s.record(ada, Counting(took(90, 0, contractStart.Add(Window+time.Hour), "fr", "de")))

	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de"), took(41, 0, contractStart.Add(30*time.Minute), "fr", "de")))

	s.Equal(map[Country]Tiles{"fr": {For: 2}, "de": {Against: 2}}, s.tiles(ada),
		"a take later than the window is counted already, or lost by the bus")
}

func (s *StoreContractSuite) TestTheLedgerFillsTheTakesBeforeTheFirstHeardOnce() {
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de")))
	s.Equal(Bound{Before: 40}, s.front(ada).Bound())

	fill := Filling(40, []Takes{takesOf("fr", "de", "de", Nobody), takesOf("it", "fr")}, []Forgotten{})
	s.record(ada, fill)
	s.record(ada, fill)
	s.record(ada, Counting(took(12, 0, contractStart.Add(-time.Hour), "fr", "de")))

	front := s.front(ada)
	s.False(front.Unfilled())
	s.Equal(map[Country]Tiles{"fr": {For: 4, Against: 1}, "de": {Against: 3}, "it": {For: 1}}, front.TakeSnapshot().Tiles,
		"a take below the bound is the ledger's")
}

func (s *StoreContractSuite) TestAFillBelowATakeCountedWhileTheLedgerWasReadChangesNothing() {
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de")))

	err := s.store.Record(s.T().Context(), ada, Filling(50, []Takes{takesOf("fr", "de")}, []Forgotten{}))

	s.Require().ErrorIs(err, ErrHeardBelow)
	s.True(s.front(ada).Unfilled())
	s.Equal(map[Country]Tiles{"fr": {For: 1}, "de": {Against: 1}}, s.tiles(ada))
}

func (s *StoreContractSuite) TestAFillTakesEachForgottenEventOffOnce() {
	toldBefore := Forgotten{Position: 3, Takes: takesOf("fr", "de")}
	s.record(ada, Forgetting(toldBefore))
	never := Forgotten{Position: 5, Takes: takesOf("fr", "pl")}

	s.record(ada, Filling(9, []Takes{takesOf("fr", "de", "pl", "es")}, []Forgotten{toldBefore, never}))
	s.record(ada, Forgetting(never))

	s.Equal(map[Country]Tiles{"fr": {For: 1}, "de": {}, "pl": {}, "es": {Against: 1}}, s.tiles(ada))
}

func (s *StoreContractSuite) TestAForgottenAccountIsANewFrontAgain() {
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de")))
	s.record(ada, Forgetting(Forgotten{Position: 41, Takes: takesOf("fr", "de")}))
	s.record(bob, Counting(took(42, 0, contractStart, "de", "fr")))

	s.Require().NoError(s.store.Forget(s.T().Context(), ada))
	s.Require().NoError(s.store.Forget(s.T().Context(), ada), "twice is not an error")

	s.Equal(NewFront(ada).TakeSnapshot(), s.front(ada).TakeSnapshot())
	s.record(ada, Counting(took(40, 0, contractStart, "fr", "de")))
	s.Equal(map[Country]Tiles{"fr": {For: 1}, "de": {Against: 1}}, s.tiles(ada), "nothing it counted is kept")
	s.Equal(map[Country]Tiles{"de": {For: 1}, "fr": {Against: 1}}, s.tiles(bob))
}
