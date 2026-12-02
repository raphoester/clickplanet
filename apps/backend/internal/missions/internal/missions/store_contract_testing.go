//go:build testing

package missions

import (
	"time"

	"github.com/stretchr/testify/suite"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
	store    Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var (
	contractAt    = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	contractRules = Rules{MaxDonePerDay: 5, Open: 3}
)

func (s *StoreContractSuite) account(n byte) AccountID {
	return AccountID{15: n}
}

func everyKind() []Order {
	return []Order{
		TakeFor{Flag: "fr", Goal: 120},
		TakeFrom{Flag: "dz", Goal: 80},
		TakeIn{Ground: "br", Goal: 300},
		TakeFromIn{Flag: "dz", Ground: "br", Goal: 40},
		CatchBoxes{Goal: 3},
		AnswerQuizzes{Goal: 2},
		BombIn{Ground: "br", Goal: 1},
		ShieldTiles{Shields: 10, Goal: 2},
		FortifyTiles{Goal: 20},
	}
}

func (s *StoreContractSuite) keep(account byte, number int, order Order, at time.Time) MissionID {
	id := MissionID{14: account, 15: byte(number)} //nolint:gosec // a few numbers in a test.
	s.Require().NoError(s.store.Keep(s.T().Context(), s.account(account), DrawnSnapshot{
		Mission: MissionSnapshot{ID: id, Order: order}, Number: number, DrawnAt: at,
	}))
	return id
}

func (s *StoreContractSuite) slate(account byte, since time.Time) SlateSnapshot {
	slate, err := s.store.Slate(s.T().Context(), s.account(account), since)
	s.Require().NoError(err)
	return slate.Snapshot()
}

func (s *StoreContractSuite) change(account byte, change func(Slate) Slate) {
	s.Require().NoError(s.store.ChangeSlate(s.T().Context(), s.account(account), Since(contractAt), change))
}

func (s *StoreContractSuite) TestAnAccountNeverDrawnHasAnEmptySlate() {
	s.Equal(SlateSnapshot{Missions: []DrawnSnapshot{}}, s.slate(1, Since(contractAt)))
}

func (s *StoreContractSuite) TestEveryKindKeptReadsBackInTheOrderDrawn() {
	want := make([]DrawnSnapshot, 0, len(everyKind()))
	for n, order := range everyKind() {
		id := s.keep(1, n+1, order, contractAt.Add(time.Duration(n)*time.Minute))
		want = append(want, DrawnSnapshot{
			Mission: MissionSnapshot{ID: id, Order: order}, Number: n + 1, DrawnAt: contractAt.Add(time.Duration(n) * time.Minute),
		})
	}

	s.Equal(SlateSnapshot{Missions: want, Last: len(want)}, s.slate(1, Since(contractAt)))
}

func (s *StoreContractSuite) TestTheFirstMissionKeptUnderANumberWins() {
	first := s.keep(1, 1, TakeFor{Flag: "fr", Goal: 120}, contractAt)
	s.Require().NoError(s.store.Keep(s.T().Context(), s.account(1), DrawnSnapshot{
		Mission: MissionSnapshot{ID: MissionID{15: 99}, Order: CatchBoxes{Goal: 3}}, Number: 1, DrawnAt: contractAt,
	}))

	kept := s.slate(1, Since(contractAt))
	s.Require().Len(kept.Missions, 1)
	s.Equal(first, kept.Missions[0].Mission.ID)
}

func (s *StoreContractSuite) TestASlateReadsTheMissionsDrawnSinceAndKnowsTheLastNumberEver() {
	s.keep(1, 1, TakeFor{Flag: "fr", Goal: 120}, contractAt.Add(-72*time.Hour))
	recent := s.keep(1, 2, CatchBoxes{Goal: 3}, contractAt)

	kept := s.slate(1, Since(contractAt))

	s.Equal(2, kept.Last)
	s.Require().Len(kept.Missions, 1)
	s.Equal(recent, kept.Missions[0].Mission.ID)
}

func (s *StoreContractSuite) TestChangesToASlateAddUp() {
	s.keep(1, 1, TakeFor{Flag: "fr", Goal: 2}, contractAt)
	s.keep(1, 2, CatchBoxes{Goal: 3}, contractAt)

	s.change(1, func(slate Slate) Slate {
		return slate.WithFact(Take{Flag: "fr", Position: 1}, contractAt.Add(time.Minute), contractRules)
	})
	s.change(1, func(slate Slate) Slate {
		return slate.WithFact(Take{Flag: "fr", Position: 2}, contractAt.Add(2*time.Minute), contractRules)
	})
	s.change(1, func(slate Slate) Slate {
		paid, _ := slate.WithPayments()
		return paid
	})

	kept := s.slate(1, Since(contractAt))
	s.Equal(uint32(2), kept.Missions[0].Progress)
	s.Equal(contractAt.Add(2*time.Minute), kept.Missions[0].DoneAt)
	s.True(kept.Missions[0].Paid)
	s.Equal(DrawnSnapshot{Mission: kept.Missions[1].Mission, Number: 2, DrawnAt: contractAt}, kept.Missions[1], "the other moved not")
}

func (s *StoreContractSuite) TestEveryMarkOfWhatWasCountedIsKept() {
	s.keep(1, 1, TakeFor{Flag: "fr", Goal: 9}, contractAt)
	s.keep(1, 2, CatchBoxes{Goal: 9}, contractAt)
	s.keep(1, 3, AnswerQuizzes{Goal: 9}, contractAt)
	s.keep(1, 4, BombIn{Ground: "br", Goal: 9}, contractAt)
	s.keep(1, 5, ShieldTiles{Shields: 10, Goal: 9}, contractAt)
	s.keep(1, 6, FortifyTiles{Goal: 90}, contractAt)
	rules := Rules{MaxDonePerDay: 5, Open: 6}
	at := contractAt.Add(time.Minute)

	for _, fact := range []Fact{
		Take{Flag: "fr", Position: 7, Index: 2},
		BombLanded{Ground: "br", Position: 8},
		ShieldPlaced{Shields: 10, Position: 9},
		Fortified{Tiles: 20, Position: 10},
		BoxCaught{At: at},
		RightAnswer{At: at},
	} {
		s.change(1, func(slate Slate) Slate { return slate.WithFact(fact, at, rules) })
	}

	s.Equal(Counted{
		TakesBelow: LedgerMark{Position: 7, Index: 3}, BombsBelow: 9, ShieldsBelow: 10, FortifiesBelow: 11,
		BoxesUntil: at, AnswersUntil: at,
	}, s.slate(1, Since(contractAt)).Counted)
}

func (s *StoreContractSuite) TestEachAccountHasItsOwnMissions() {
	s.keep(1, 1, TakeFor{Flag: "fr", Goal: 2}, contractAt)
	s.change(1, func(slate Slate) Slate {
		return slate.WithFact(Take{Flag: "fr", Position: 1}, contractAt, contractRules)
	})

	s.Equal(SlateSnapshot{Missions: []DrawnSnapshot{}}, s.slate(2, Since(contractAt)))
}

func (s *StoreContractSuite) finish(account byte, number int, order Order) {
	s.keep(account, number, order, contractAt)
	s.change(account, func(slate Slate) Slate {
		snapshot := slate.Snapshot()
		for n, each := range snapshot.Missions {
			if each.Number == number {
				snapshot.Missions[n].Progress = order.goal()
				snapshot.Missions[n].DoneAt = contractAt
			}
		}
		finished, err := SlateOf(snapshot)
		s.Require().NoError(err)
		return finished
	})
}

func (s *StoreContractSuite) TestTheMissionsPaidAddUp() {
	s.finish(1, 1, TakeFor{Flag: "fr", Goal: 120})
	s.finish(1, 2, CatchBoxes{Goal: 3})
	s.keep(1, 3, AnswerQuizzes{Goal: 2}, contractAt)
	s.change(1, func(slate Slate) Slate {
		paid, _ := slate.WithPayments()
		return paid
	})

	paid, err := s.store.PaidInAll(s.T().Context(), s.account(1))
	s.Require().NoError(err)
	s.Equal(uint64(2), paid)
}

func (s *StoreContractSuite) TestTheMissionsDoneAreCountedByKindWithTheirGoalsPaidOrNot() {
	for n, order := range everyKind() {
		s.finish(1, n+1, order)
	}
	s.keep(1, len(everyKind())+1, TakeFor{Flag: "fr", Goal: 500}, contractAt)

	done, err := s.store.DoneBy(s.T().Context(), s.account(1))
	s.Require().NoError(err)
	want := NothingDone()
	for _, order := range everyKind() {
		want = want.With(MissionSnapshot{Order: order})
	}
	s.Equal(want, done)
}

func (s *StoreContractSuite) TestAnAccountWithNoMissionDoneHasDoneNothing() {
	s.keep(1, 1, TakeFor{Flag: "fr", Goal: 120}, contractAt)

	done, err := s.store.DoneBy(s.T().Context(), s.account(1))
	s.Require().NoError(err)
	s.Equal(NothingDone(), done)
}

func (s *StoreContractSuite) TestTheAccountsWithAMissionDoneArePagedInOrderWithTheirTotals() {
	s.finish(3, 1, CatchBoxes{Goal: 3})
	s.finish(1, 1, TakeFor{Flag: "fr", Goal: 120})
	s.keep(2, 1, TakeFor{Flag: "fr", Goal: 120}, contractAt)

	page, err := s.store.DoneAfter(s.T().Context(), AccountID{}, 1)
	s.Require().NoError(err)
	s.Equal([]AccountDone{{Account: s.account(1), Done: NothingDone().With(MissionSnapshot{Order: TakeFor{Flag: "fr", Goal: 120}})}}, page)

	page, err = s.store.DoneAfter(s.T().Context(), s.account(1), 10)
	s.Require().NoError(err)
	s.Equal([]AccountDone{{Account: s.account(3), Done: NothingDone().With(MissionSnapshot{Order: CatchBoxes{Goal: 3}})}}, page)
}

func (s *StoreContractSuite) TestDeletingAnAccountForgetsItsMissions() {
	s.finish(1, 1, TakeFor{Flag: "fr", Goal: 120})
	s.keep(2, 1, TakeFor{Flag: "fr", Goal: 120}, contractAt)

	s.Require().NoError(s.store.DeleteAccount(s.T().Context(), s.account(1)))

	s.Equal(SlateSnapshot{Missions: []DrawnSnapshot{}}, s.slate(1, Since(contractAt)))
	s.Len(s.slate(2, Since(contractAt)).Missions, 1)
}
