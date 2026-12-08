package languages_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/postgres_language_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/get_languages_handler/languages_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db *cppg.Postgres
}

var (
	ada    = players.AccountID{15: 1}
	bob    = players.AccountID{15: 2}
	guest  = players.AccountID{15: 3}
	monday = time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "player", migrations.FS)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) tell(account players.AccountID, tag languages.Tag, picked bool) {
	told, err := languages.Snapshot{Tag: tag, Picked: picked, ToldAt: monday}.Restore()
	s.Require().NoError(err)
	s.Require().NoError(postgres_language_store.New(s.db).Change(s.T().Context(), account,
		func(kept languages.Language) languages.Language { return kept.Told(told) }))
}

func (s *testSuite) TestEachAccountThatKeepsOneIsAnsweredOnceInTheOrderAsked() {
	s.tell(ada, "fr", true)
	s.tell(bob, "zh-Hans", false)

	answer, err := languages_query.NewPostgresQuery(s.db).Languages(s.T().Context(), []players.AccountID{bob, guest, ada, bob})

	s.Require().NoError(err)
	s.Equal([]*playerv1.AccountLanguage{
		{AccountId: bob.String(), Language: &playerv1.Language{Tag: "zh-Hans"}},
		{AccountId: ada.String(), Language: &playerv1.Language{Tag: "fr", Picked: true}},
	}, answer.GetLanguages())
}

func (s *testSuite) TestNoAccountAskedIsAnEmptyAnswer() {
	answer, err := languages_query.NewPostgresQuery(s.db).Languages(s.T().Context(), []players.AccountID{})

	s.Require().NoError(err)
	s.Empty(answer.GetLanguages())
}
