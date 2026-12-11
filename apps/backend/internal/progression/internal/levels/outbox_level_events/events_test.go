package outbox_level_events_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/outbox_level_events"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/postgres_level_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada    = accounts.AccountID{15: 1}
	monday = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
)

func TestWhatALevelUnlocksIsToldInPlanetsWords(t *testing.T) {
	outbox := &cpatomic.FakeOutbox{}

	require.NoError(t, cpatomic.FakeTransactioner{}.InTx(t.Context(), func(ctx context.Context) error {
		return outbox_level_events.New(outbox).RecordUnlocks(ctx, ada, []levels.Kind{"enclose_clicks", "bomb"}, monday)
	}))

	require.Len(t, outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&progressionv1.KindsUnlocked{
		AccountId: ada.String(),
		Kinds:     []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS, planetv1.BonusKind_BONUS_KIND_BOMB},
		DecidedAt: timestamppb.New(monday),
	}, outbox.Recorded()[0]))
}

func TestARaiseIsToldWithItsLevelAndWhatItUnlocks(t *testing.T) {
	outbox := &cpatomic.FakeOutbox{}

	require.NoError(t, cpatomic.FakeTransactioner{}.InTx(t.Context(), func(ctx context.Context) error {
		return outbox_level_events.New(outbox).RecordRaise(ctx, ada, 5, []levels.Kind{"enclose_clicks"}, monday)
	}))

	require.Len(t, outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&progressionv1.LevelRaised{
		AccountId: ada.String(),
		Level:     5,
		Unlocked:  []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS},
		RaisedAt:  timestamppb.New(monday),
	}, outbox.Recorded()[0]))
}

func TestAKindPlanetDoesNotNameIsRefused(t *testing.T) {
	err := cpatomic.FakeTransactioner{}.InTx(t.Context(), func(ctx context.Context) error {
		return outbox_level_events.New(&cpatomic.FakeOutbox{}).RecordUnlocks(ctx, ada, []levels.Kind{"bounty"}, monday)
	})

	require.Error(t, err)
}

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(postgresSuite))
}

type postgresSuite struct {
	suite.Suite

	db *cppg.Postgres
}

func (s *postgresSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
}

func (s *postgresSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *postgresSuite) outboxRows() int {
	var rows int
	s.Require().NoError(s.db.On(s.T().Context()).QueryRowContext(s.T().Context(), `SELECT count(*) FROM outbox`).Scan(&rows))
	return rows
}

func (s *postgresSuite) TestARaiseAndItsFactsAreKeptTogether() {
	book := levels.NewBook(s.db, postgres_level_store.New(s.db), outbox_level_events.New(cpoutbox.New(s.db)))

	_, err := book.Raise(s.T().Context(), ada, 5, monday)
	s.Require().NoError(err)

	kept, err := postgres_level_store.New(s.db).Levels(s.T().Context(), []accounts.AccountID{ada})
	s.Require().NoError(err)
	s.Equal(levels.ByAccount{ada: 5}, kept)
	s.Equal(2, s.outboxRows(), "its unlocks and its raise")
}

type failing struct {
	inner levels.Events
}

func (f failing) RecordUnlocks(ctx context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error {
	return f.inner.RecordUnlocks(ctx, account, kinds, at) //nolint:wrapcheck // the test reads it.
}

func (f failing) RecordRaise(ctx context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind, at time.Time) error {
	if err := f.inner.RecordRaise(ctx, account, level, unlocked, at); err != nil {
		return err //nolint:wrapcheck // the test reads it.
	}
	return errors.New("the raise failed after it was recorded")
}

func (s *postgresSuite) TestARaiseWhoseFactFailsIsNotKept() {
	book := levels.NewBook(s.db, postgres_level_store.New(s.db), failing{inner: outbox_level_events.New(cpoutbox.New(s.db))})

	_, err := book.Raise(s.T().Context(), ada, 5, monday)
	s.Require().Error(err)

	kept, err := postgres_level_store.New(s.db).Levels(s.T().Context(), []accounts.AccountID{ada})
	s.Require().NoError(err)
	s.Empty(kept)
	s.Zero(s.outboxRows())
}
