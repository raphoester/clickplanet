package grant_freezes_handler_test

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
)

var ada = accounts.AccountID{15: 1}

type stubUseCase struct {
	granted grant_freezes_usecase.Granted
	err     error
	asked   *[]grant_freezes_usecase.In
}

func (s stubUseCase) Execute(_ context.Context, in grant_freezes_usecase.In) (grant_freezes_usecase.Granted, error) {
	*s.asked = append(*s.asked, in)
	return s.granted, s.err
}

func newStub(granted grant_freezes_usecase.Granted, err error) stubUseCase {
	return stubUseCase{granted: granted, err: err, asked: &[]grant_freezes_usecase.In{}}
}

func grant(t *testing.T, useCase stubUseCase, req *progressionv1.GrantFreezesRequest) (*connect.Response[progressionv1.GrantFreezesResponse], error) {
	t.Helper()

	return grant_freezes_handler.New(useCase).GrantFreezes(t.Context(), connect.NewRequest(req)) //nolint:wrapcheck // the tests read the error.
}

func holding(freezes uint32) stats.Stats {
	return stats.StatsSnapshot{FreezesHeld: freezes}.Restore()
}

func TestTheGrantIsTheOperatorsAndTheAnswerTellsTheFreezesHeldBeforeAndAfter(t *testing.T) {
	useCase := newStub(grant_freezes_usecase.Granted{Before: holding(1), After: holding(3)}, nil)

	res, err := grant(t, useCase, &progressionv1.GrantFreezesRequest{AccountId: ada.String(), Freezes: 2, GrantId: "gift", DryRun: true})

	require.NoError(t, err)
	assert.True(t, proto.Equal(&progressionv1.GrantFreezesResponse{HeldBefore: 1, HeldAfter: 3}, res.Msg), "%v", res.Msg)
	assert.Equal(t, []grant_freezes_usecase.In{
		{Account: ada, Grant: stats.FreezeGrant{ID: "operator:gift", Freezes: 2}, DryRun: true},
	}, *useCase.asked)
}

func TestABadRequestIsAnInvalidArgumentAndAsksNothing(t *testing.T) {
	for _, req := range []*progressionv1.GrantFreezesRequest{
		{AccountId: "ada", Freezes: 1, GrantId: "gift"},
		{AccountId: ada.String(), Freezes: 1},
	} {
		useCase := newStub(grant_freezes_usecase.Granted{}, nil)

		_, err := grant(t, useCase, req)

		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), "%v", req)
		assert.Empty(t, *useCase.asked)
	}
}

func TestEachRefusalHasItsCode(t *testing.T) {
	for err, code := range map[error]connect.Code{
		stats.ErrNoStats:                                connect.CodeNotFound,
		stats.ErrNoFreezes:                              connect.CodeInvalidArgument,
		stats.ErrGrantedAlready:                         connect.CodeAlreadyExists,
		fmt.Errorf("refused: %w", stats.ErrFreezesFull): connect.CodeFailedPrecondition,
	} {
		_, got := grant(t, newStub(grant_freezes_usecase.Granted{}, err), &progressionv1.GrantFreezesRequest{
			AccountId: ada.String(), Freezes: 1, GrantId: "gift",
		})

		assert.Equal(t, code, connect.CodeOf(got), "%v", err)
	}
}
