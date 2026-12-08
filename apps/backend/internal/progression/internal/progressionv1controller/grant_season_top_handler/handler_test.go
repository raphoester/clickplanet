package grant_season_top_handler_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/grant_season_top_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase"
)

var ada = accounts.AccountID{15: 1}

type stubUseCase struct {
	granted grant_season_top_usecase.Granted
	err     error
	asked   *[]grant_season_top_usecase.In
}

func (s stubUseCase) Execute(_ context.Context, in grant_season_top_usecase.In) (grant_season_top_usecase.Granted, error) {
	*s.asked = append(*s.asked, in)
	return s.granted, s.err
}

func newStub(granted grant_season_top_usecase.Granted, err error) stubUseCase {
	return stubUseCase{granted: granted, err: err, asked: &[]grant_season_top_usecase.In{}}
}

func grant(t *testing.T, useCase stubUseCase, req *progressionv1.GrantSeasonTopRequest) (*connect.Response[progressionv1.GrantSeasonTopResponse], error) {
	t.Helper()

	return grant_season_top_handler.New(useCase).GrantSeasonTop(t.Context(), connect.NewRequest(req)) //nolint:wrapcheck // the tests read the error.
}

func TestTheAnswerIsTheTitleAsTheCardShowsItAndWhetherItWasGiven(t *testing.T) {
	top, err := titles.SeasonTopOf(1, 3)
	require.NoError(t, err)
	useCase := newStub(grant_season_top_usecase.Granted{Title: titles.StandingAlone(top), Granted: true}, nil)

	res, err := grant(t, useCase, &progressionv1.GrantSeasonTopRequest{Season: 1, Place: 3, AccountId: ada.String(), DryRun: true})

	require.NoError(t, err)
	assert.True(t, proto.Equal(&progressionv1.GrantSeasonTopResponse{
		Title:   &progressionv1.Title{Id: "season_1_top_3", Name: "Season 1 Top 3", Feat: "Ranked 3rd of all players in Season 1"},
		Granted: true,
	}, res.Msg), res.Msg)
	assert.Equal(t, []grant_season_top_usecase.In{{Season: 1, Place: 3, Account: ada, DryRun: true}}, *useCase.asked)
}

func TestAMalformedAccountIsInvalidAndAsksNothing(t *testing.T) {
	useCase := newStub(grant_season_top_usecase.Granted{}, nil)

	_, err := grant(t, useCase, &progressionv1.GrantSeasonTopRequest{Season: 1, Place: 1, AccountId: "ada"})

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, *useCase.asked)
}

func TestEachRefusalHasItsCode(t *testing.T) {
	for want, cause := range map[connect.Code]error{
		connect.CodeInvalidArgument:    titles.ErrNoTopPlace,
		connect.CodeFailedPrecondition: grant_season_top_usecase.ErrNotAPlayer,
		connect.CodeUnknown:            errors.New("postgres is down"),
	} {
		_, err := grant(t, newStub(grant_season_top_usecase.Granted{}, cause), &progressionv1.GrantSeasonTopRequest{
			Season: 1, Place: 1, AccountId: ada.String(),
		})

		assert.Equal(t, want, connect.CodeOf(err), cause.Error())
	}
}
