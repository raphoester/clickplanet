package revert_player_handler_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/revert_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type stubUseCase struct {
	in  ask_revert_usecase.In
	err error
}

func (s *stubUseCase) Execute(_ context.Context, in ask_revert_usecase.In) (reverts.Revert, error) {
	s.in = in
	return reverts.Asked(reverts.ID{0: 7}, ledger.Caller{Scope: in.Scope}, in.DryRun, in.By, time.Now()), s.err
}

func revert(ctx context.Context, useCase *stubUseCase) (*planetv1.RevertPlayerResponse, error) {
	res, err := revert_player_handler.New(useCase).RevertPlayer(ctx,
		connect.NewRequest(&planetv1.RevertPlayerRequest{Scope: "9.9.9.9", DryRun: true}))
	if err != nil {
		return nil, fmt.Errorf("revert refused: %w", err)
	}

	return res.Msg, nil
}

func TestTheAskIsKeptWithWhoAskedItAndItsIDComesBack(t *testing.T) {
	useCase := &stubUseCase{}
	operator := cpsession.AccountID{0: 1}
	ctx := cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(operator, "Claude"))

	res, err := revert(ctx, useCase)
	require.NoError(t, err)

	assert.Equal(t, ask_revert_usecase.In{Scope: "9.9.9.9", DryRun: true, By: reverts.OperatorOf(operator, "Claude")}, useCase.in)
	assert.Equal(t, reverts.ID{0: 7}.String(), res.GetRevertId())
}

func TestAnAskOnTheConsoleHasNobody(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := revert(t.Context(), useCase)
	require.NoError(t, err)

	assert.Equal(t, reverts.OperatorOf(cpsession.NoAccount, ""), useCase.in.By)
}

func TestAnInvalidScopeIsInvalidArgument(t *testing.T) {
	_, err := revert(t.Context(), &stubUseCase{err: fmt.Errorf("%w: %q", ledger.ErrInvalidScope, "bot")})
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
