package profile_query_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/postgres_language_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players/postgres_player_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/get_profile_handler/profile_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/inprocess_rename_rule"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/playerread"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db      *cppg.Postgres
	players *postgres_player_store.Store
}

var (
	ada = players.AccountID{15: 1}
	at  = time.Date(2026, 9, 17, 12, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "player", migrations.FS)
	s.players = postgres_player_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) profile(account players.AccountID) *playerv1.GetProfileResponse {
	answer, err := profile_query.NewPostgresQuery(s.db, inprocess_rename_rule.New()).Profile(s.T().Context(), account)
	s.Require().NoError(err)
	return answer
}

func (s *testSuite) TestAnAccountThatNeverChoseANameHasAnEmptyOne() {
	answer := s.profile(ada)

	s.Equal(ada.String(), answer.GetProfile().GetAccountId())
	s.Empty(answer.GetProfile().GetName())
	s.Equal(playerv1.NameColor_NAME_COLOR_UNSPECIFIED, answer.GetColor())
}

func (s *testSuite) TestTheChosenNameAndColorAreAnswered() {
	s.Require().NoError(s.players.SaveProfile(s.T().Context(), players.NewProfile(ada, "Ada_L", at)))
	s.Require().NoError(s.players.SaveColor(s.T().Context(), ada, players.Color(playerv1.NameColor_NAME_COLOR_TEAL)))

	answer := s.profile(ada)

	s.Equal("Ada_L", answer.GetProfile().GetName())
	s.Equal(playerv1.NameColor_NAME_COLOR_TEAL, answer.GetColor())
}

func (s *testSuite) TestTheLanguageKeptIsAnsweredAndNoneIsUnset() {
	s.Nil(s.profile(ada).GetLanguage())

	told, err := languages.Snapshot{Tag: "pt-BR", Picked: true, ToldAt: at}.Restore()
	s.Require().NoError(err)
	s.Require().NoError(postgres_language_store.New(s.db).Change(s.T().Context(), ada,
		func(kept languages.Language) languages.Language { return kept.Told(told) }))

	answer := s.profile(ada)

	s.Equal("pt-BR", answer.GetLanguage().GetTag())
	s.True(answer.GetLanguage().GetPicked())
	s.Empty(answer.GetProfile().GetName(), "an account with no username keeps one too")
}

func (s *testSuite) TestANameThePlayerNeverChoseIsRenamableAtAnyTime() {
	s.Require().NoError(s.players.SaveProfile(s.T().Context(), players.NewProfile(ada, "BraveFox42", at)))

	s.Zero(s.profile(ada).GetProfile().GetRenamableAtUnixMs())
}

func (s *testSuite) TestAChosenNameIsRenamableWhenSetNameSaidItIs() {
	chosen, err := players.Unnamed(ada).Renamed("Ada_L", at)
	s.Require().NoError(err)
	s.Require().NoError(s.players.SaveProfile(s.T().Context(), chosen))

	answer := s.profile(ada)

	s.Equal(at.Add(7*24*time.Hour).UnixMilli(), answer.GetProfile().GetRenamableAtUnixMs())
}

func (s *testSuite) TestAColorTheProtoDoesNotNameIsAnError() {
	s.Require().NoError(s.players.SaveProfile(s.T().Context(), players.NewProfile(ada, "Ada_L", at)))
	s.Require().NoError(s.players.SaveColor(s.T().Context(), ada, 99))

	_, err := profile_query.NewPostgresQuery(s.db, inprocess_rename_rule.New()).Profile(s.T().Context(), ada)

	s.ErrorIs(err, playerread.ErrUnknownColor)
}

func (s *testSuite) TestAFailedReadIsAnError() {
	ctx, cancel := context.WithCancel(s.T().Context())
	cancel()

	_, err := profile_query.NewPostgresQuery(s.db, inprocess_rename_rule.New()).Profile(ctx, ada)

	s.Error(err, "not an empty profile")
}
