package postgres_mission_store_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/postgres_mission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	missions.StoreContractSuite

	db *cppg.Postgres
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "missions", migrations.FS)
	store := postgres_mission_store.New(s.db)
	s.NewStore = func() missions.Store { return store }
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.StoreContractSuite.SetupTest()
}

func (s *testSuite) TestAMissionDrawnWhileTheSlateIsReadIsInIt() {
	account, at := missions.AccountID{15: 1}, time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	draw := func(number int) {
		s.Require().NoError(postgres_mission_store.New(s.db).Keep(s.T().Context(), account, missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{
				ID: missions.MissionID{15: byte(number)}, Order: missions.CatchBoxes{Goal: 3},
			},
			Number: number, DrawnAt: at,
		}))
	}
	draw(1)

	slate, err := postgres_mission_store.New(beforeList{Conn: s.db, do: func() { draw(2) }}).
		Slate(s.T().Context(), account, missions.Since(at))

	s.Require().NoError(err)
	s.Len(slate.Snapshot().Missions, 2)
	s.Equal(2, slate.Snapshot().Last)
}

type beforeList struct {
	cppg.Conn

	do func()
}

func (b beforeList) On(ctx context.Context) cppg.Querier {
	return beforeListQuerier{Querier: b.Conn.On(ctx), do: b.do}
}

type beforeListQuerier struct {
	cppg.Querier

	do func()
}

func (b beforeListQuerier) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	b.do()
	return b.Querier.QueryContext(ctx, query, args...) //nolint:wrapcheck // the store under test names it.
}
