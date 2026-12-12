package internal_grant_freezes_handler_test

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
)

var ada = accounts.AccountID{15: 1}

type stubUseCase struct {
	err   error
	asked *[]grant_freezes_usecase.In
}

func (s stubUseCase) Execute(_ context.Context, in grant_freezes_usecase.In) (grant_freezes_usecase.Granted, error) {
	*s.asked = append(*s.asked, in)
	return grant_freezes_usecase.Granted{}, s.err
}

func grant(t *testing.T, err error) (*connect.Response[progressionv1.InternalGrantFreezesResponse], []grant_freezes_usecase.In, error) {
	t.Helper()

	asked := &[]grant_freezes_usecase.In{}
	res, callErr := internal_grant_freezes_handler.New(stubUseCase{err: err, asked: asked}).GrantFreezes(t.Context(),
		connect.NewRequest(&progressionv1.InternalGrantFreezesRequest{GrantId: "p1", AccountId: ada.String(), Freezes: 1}))
	return res, *asked, callErr //nolint:wrapcheck // the tests read the error.
}

func TestAGrantIsTheCoinsAndAnswersTheFreezesKept(t *testing.T) {
	res, asked, err := grant(t, nil)

	require.NoError(t, err)
	assert.Equal(t, uint32(1), res.Msg.GetKept())
	assert.Equal(t, []grant_freezes_usecase.In{{Account: ada, Grant: stats.FreezeGrant{ID: "coins:p1", Freezes: 1}}}, asked)
}

func TestAPaidGrantGivesOnlyOneFreezeAndKeepsItsNamespace(t *testing.T) {
	var asked []grant_freezes_usecase.In
	h := internal_grant_freezes_handler.New(stubUseCase{asked: &asked})
	for _, quantity := range []uint32{0, 1, 2} {
		res, err := h.GrantFreezes(t.Context(), connect.NewRequest(&progressionv1.InternalGrantFreezesRequest{
			GrantId: "shekels:p1", AccountId: ada.String(), Freezes: quantity,
		}))
		if quantity != 1 {
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, uint32(1), res.Msg.GetKept())
	}
	assert.Equal(t, []grant_freezes_usecase.In{{Account: ada, Grant: stats.FreezeGrant{ID: "shekels:p1", Freezes: 1}}}, asked)
}

func TestAGrantGivenBeforeAnswersTheSame(t *testing.T) {
	res, _, err := grant(t, fmt.Errorf("refused: %w", stats.ErrGrantedAlready))

	require.NoError(t, err)
	assert.Equal(t, uint32(1), res.Msg.GetKept())
}

func TestAnAccountAtTheMostFreezesHeldKeepsNone(t *testing.T) {
	res, _, err := grant(t, fmt.Errorf("refused: %w", stats.ErrFreezesFull))

	require.NoError(t, err)
	assert.Zero(t, res.Msg.GetKept())
}

func TestAnAccountWithNoStatsIsAFailedPrecondition(t *testing.T) {
	_, _, err := grant(t, fmt.Errorf("refused: %w", stats.ErrNoStats))

	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
}
