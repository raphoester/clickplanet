//go:build testing

package flagmissions

import (
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/days"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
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
	contractAt  = time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	contractDay = days.TestingDayAt(contractAt)
)

func (s *StoreContractSuite) keep(day days.Day, flag string, drawn Day) DaySnapshot {
	kept, err := s.store.KeepDay(s.T().Context(), day, flag, drawn)
	s.Require().NoError(err)
	return kept.Snapshot()
}

func (s *StoreContractSuite) day(day days.Day, flag string) DaySnapshot {
	read, err := s.store.Day(s.T().Context(), day, flag)
	s.Require().NoError(err)
	return read.Snapshot()
}

func (s *StoreContractSuite) drawn(id byte, order Order) Day {
	return Day{mission: &MissionSnapshot{ID: MissionID{15: id}, Order: order, Points: 2}}
}

func (s *StoreContractSuite) TestNoDayWasDrawnForADayAndFlagNeverKept() {
	_, err := s.store.Day(s.T().Context(), contractDay, "fr")

	s.ErrorIs(err, ErrNoDay)
}

func (s *StoreContractSuite) TestADayKeepsItsMissionOfEachKind() {
	for n, order := range []Order{TakeIn{Ground: "br", Goal: 300}, BreakShields{Flag: "dz", Goal: 150}} {
		flag := []string{"fr", "de"}[n]
		drawn := s.drawn(byte(n+1), order)

		s.Equal(drawn.Snapshot(), s.keep(contractDay, flag, drawn), flag)
		s.Equal(drawn.Snapshot(), s.day(contractDay, flag), flag)
	}
}

func (s *StoreContractSuite) TestADayWithNoMissionIsKept() {
	s.Equal(DaySnapshot{}, s.keep(contractDay, "fr", Day{}))
	s.Equal(DaySnapshot{}, s.day(contractDay, "fr"))
}

func (s *StoreContractSuite) TestTheFirstDayKeptForADayAndFlagWins() {
	first := s.drawn(1, TakeIn{Ground: "br", Goal: 300})
	s.keep(contractDay, "fr", first)

	s.Equal(first.Snapshot(), s.keep(contractDay, "fr", s.drawn(2, BreakShields{Flag: "dz", Goal: 150})))
}

func (s *StoreContractSuite) TestADayKeptWithNoMissionTakesTheFirstMissionKeptAfterAndKeepsItsCounts() {
	s.keep(contractDay, "fr", Day{})
	s.Require().NoError(s.store.ChangeDay(s.T().Context(), contractDay, "fr", func(Day) Day {
		return Day{
			takes: 7, takesBelow: missions.LedgerMark{Position: 8, Index: 1}, strikes: 2,
			strikesBelow: missions.LedgerMark{Position: 9, Index: 2},
		}
	}))
	conquest := s.drawn(1, TakeIn{Ground: "br", Goal: 300})
	want := DaySnapshot{
		Mission: conquest.Snapshot().Mission, Takes: 7, TakesBelow: missions.LedgerMark{Position: 8, Index: 1}, Strikes: 2,
		StrikesBelow: missions.LedgerMark{Position: 9, Index: 2},
	}

	s.Equal(want, s.keep(contractDay, "fr", conquest))
	s.Equal(want, s.keep(contractDay, "fr", s.drawn(2, BreakShields{Flag: "dz", Goal: 150})), "the first mission kept wins")
	s.Equal(want, s.day(contractDay, "fr"))
}

func (s *StoreContractSuite) TestDaysAreKeptByDayAndFlag() {
	s.keep(contractDay, "fr", s.drawn(1, TakeIn{Ground: "br", Goal: 300}))

	_, err := s.store.Day(s.T().Context(), contractDay, "de")
	s.ErrorIs(err, ErrNoDay)
	_, err = s.store.Day(s.T().Context(), days.TestingDayAt(contractAt.Add(-24*time.Hour)), "fr")
	s.ErrorIs(err, ErrNoDay)
}

func (s *StoreContractSuite) TestAChangeIsKept() {
	s.keep(contractDay, "fr", s.drawn(1, TakeIn{Ground: "br", Goal: 300}))
	changed := DaySnapshot{
		Mission:  &MissionSnapshot{ID: MissionID{15: 1}, Order: TakeIn{Ground: "br", Goal: 300}, Points: 2},
		Progress: 300, Done: true, Takes: 1_200, TakesFromFlags: 900, TakesBelow: missions.LedgerMark{Position: 99, Index: 3},
		Strikes: 40, StrikesBelow: missions.LedgerMark{Position: 120, Index: 2},
	}

	s.Require().NoError(s.store.ChangeDay(s.T().Context(), contractDay, "fr", func(Day) Day {
		day, err := DayOf(changed)
		s.Require().NoError(err)
		return day
	}))

	s.Equal(changed, s.day(contractDay, "fr"))
}

func (s *StoreContractSuite) TestAChangeOfADayWithNoMissionKeepsItsCounts() {
	s.keep(contractDay, "fr", Day{})

	s.Require().NoError(s.store.ChangeDay(s.T().Context(), contractDay, "fr", func(Day) Day {
		return Day{takes: 7, takesBelow: missions.LedgerMark{Position: 8}}
	}))

	s.Equal(DaySnapshot{Takes: 7, TakesBelow: missions.LedgerMark{Position: 8}}, s.day(contractDay, "fr"))
}

func (s *StoreContractSuite) TestADayThatCountsNoTakesFromFlagsIsKept() {
	uncounted := Day{takes: 40, takesFromFlagsUncounted: true}
	s.Equal(uncounted.Snapshot(), s.keep(contractDay, "fr", uncounted))

	s.Require().NoError(s.store.ChangeDay(s.T().Context(), contractDay, "fr", func(Day) Day {
		return Day{takes: 41, takesFromFlagsUncounted: true}
	}))
	s.Equal(DaySnapshot{Takes: 41, TakesFromFlagsUncounted: true}, s.day(contractDay, "fr"))

	s.Require().NoError(s.store.ChangeDay(s.T().Context(), contractDay, "fr", func(Day) Day {
		return Day{takes: 42}
	}))
	s.Equal(DaySnapshot{Takes: 42}, s.day(contractDay, "fr"), "a count of none is a count")
}

func (s *StoreContractSuite) TestADayNeverKeptCannotChange() {
	err := s.store.ChangeDay(s.T().Context(), contractDay, "fr", func(day Day) Day { return day })

	s.ErrorIs(err, ErrNoDay)
}
