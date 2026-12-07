//go:build testing

package arenas

import (
	"time"

	"github.com/stretchr/testify/suite"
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
	contractOpenedAt = time.Date(2026, 11, 10, 21, 0, 3, 123456000, time.UTC)
	contractEndsAt   = time.Date(2026, 11, 10, 23, 0, 0, 0, time.UTC)
)

func (s *StoreContractSuite) opening(id ID) Opening {
	return Opening{ID: id, EndsAt: contractEndsAt, OpenedAt: contractOpenedAt, Freeze: 8500 * time.Millisecond}
}

func (s *StoreContractSuite) find(id ID) Arena {
	arena, err := s.store.Find(s.T().Context(), id)
	s.Require().NoError(err)
	return arena
}

func (s *StoreContractSuite) sameOpening(want, got Opening) {
	s.Equal(want.ID, got.ID)
	s.True(want.EndsAt.Equal(got.EndsAt), "ends at: want %s, got %s", want.EndsAt, got.EndsAt)
	s.True(want.OpenedAt.Equal(got.OpenedAt), "opened at: want %s, got %s", want.OpenedAt, got.OpenedAt)
	s.Equal(want.Freeze, got.Freeze)
}

func (s *StoreContractSuite) TestAnArenaNeverKeptNeverOpened() {
	s.Equal(Arena{ID: "battle"}, s.find("battle"))
	playing, err := s.store.Playing(s.T().Context())
	s.Require().NoError(err)
	s.False(playing.Opened)
}

func (s *StoreContractSuite) TestAnArenaOpenIsPlayingWithItsOpening() {
	s.Require().NoError(s.store.Open(s.T().Context(), s.opening("battle")))

	found := s.find("battle")
	s.True(found.Opened)
	s.False(found.Closed)
	s.sameOpening(s.opening("battle"), found.Opening)
	playing, err := s.store.Playing(s.T().Context())
	s.Require().NoError(err)
	s.True(playing.Opened)
	s.sameOpening(s.opening("battle"), playing.Opening)
}

func (s *StoreContractSuite) TestAClosedArenaPlaysNoMore() {
	ctx := s.T().Context()
	s.Require().NoError(s.store.Open(ctx, s.opening("battle")))

	s.Require().NoError(s.store.Close(ctx, Closing{ID: "battle", ClosedAt: contractEndsAt.Add(3 * time.Second)}))

	found := s.find("battle")
	s.True(found.Opened)
	s.True(found.Closed)
	playing, err := s.store.Playing(ctx)
	s.Require().NoError(err)
	s.False(playing.Opened, "no arena is open once it closed")
}

func (s *StoreContractSuite) TestAnArenaNeverOpenedCloses() {
	s.Require().NoError(s.store.Close(s.T().Context(), Closing{ID: "battle", ClosedAt: contractEndsAt}))

	s.Equal(Arena{ID: "battle", Closed: true}, s.find("battle"))
}

func (s *StoreContractSuite) TestTheStretchesAreEachArenaThatOpenedByOpen() {
	ctx := s.T().Context()
	later := s.opening("later")
	later.OpenedAt = contractOpenedAt.Add(time.Hour)
	s.Require().NoError(s.store.Open(ctx, later))
	s.Require().NoError(s.store.Open(ctx, s.opening("battle")))
	closedAt := contractEndsAt.Add(3*time.Second + 400*time.Millisecond)
	s.Require().NoError(s.store.Close(ctx, Closing{ID: "battle", ClosedAt: closedAt}))
	s.Require().NoError(s.store.Close(ctx, Closing{ID: "never", ClosedAt: contractEndsAt}))

	stretches, err := s.store.Stretches(ctx)
	s.Require().NoError(err)

	s.Require().Len(stretches, 2, "an arena that never opened played no stretch")
	s.Equal(ID("battle"), stretches[0].ID)
	s.True(contractOpenedAt.Equal(stretches[0].OpenedAt))
	s.True(stretches[0].Closed)
	s.True(closedAt.Equal(stretches[0].ClosedAt))
	s.Equal(ID("later"), stretches[1].ID)
	s.True(later.OpenedAt.Equal(stretches[1].OpenedAt))
	s.False(stretches[1].Closed, "an arena still open has no close yet")
}

func (s *StoreContractSuite) TestAFinishedArenaStaysFinishedAndPlaying() {
	ctx := s.T().Context()
	s.Require().NoError(s.store.Open(ctx, s.opening("battle")))
	finishing := Finishing{ID: "battle", FinishedAt: contractOpenedAt.Add(time.Hour)}

	s.Require().NoError(s.store.Finish(ctx, finishing))
	s.Require().NoError(s.store.Finish(ctx, Finishing{ID: "battle", FinishedAt: contractOpenedAt.Add(2 * time.Hour)}),
		"a finish kept already changes nothing")

	found := s.find("battle")
	s.True(found.Finished)
	s.False(found.Closed)
	playing, err := s.store.Playing(ctx)
	s.Require().NoError(err)
	s.Equal(ID("battle"), playing.ID)
	s.True(playing.Finished, "a boot reads it finished")
	s.sameOpening(s.opening("battle"), playing.Opening)
}

func (s *StoreContractSuite) TestAnArenaNotFinishedSaysSo() {
	s.Require().NoError(s.store.Open(s.T().Context(), s.opening("battle")))

	s.False(s.find("battle").Finished)
}

func (s *StoreContractSuite) TestAMovedEndIsReadBack() {
	ctx := s.T().Context()
	s.Require().NoError(s.store.Open(ctx, s.opening("battle")))
	s.Require().NoError(s.store.Finish(ctx, Finishing{ID: "battle", FinishedAt: contractOpenedAt.Add(time.Hour)}))
	sooner := contractEndsAt.Add(-time.Hour + 30*time.Second)

	s.Require().NoError(s.store.MoveEnd(ctx, Moving{ID: "battle", EndsAt: sooner}))

	moved := s.opening("battle")
	moved.EndsAt = sooner
	s.sameOpening(moved, s.find("battle").Opening)
	playing, err := s.store.Playing(ctx)
	s.Require().NoError(err)
	s.sameOpening(moved, playing.Opening)
	s.True(playing.Finished, "a boot reads it moved and finished")
}
