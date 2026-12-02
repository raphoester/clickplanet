package use_credit_handler_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/use_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/use_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type answering struct {
	err error
	in  use_credit_usecase.In
}

func (a *answering) Execute(_ context.Context, in use_credit_usecase.In) error {
	a.in = in
	return a.err
}

func request(target *flagsv1.TimeTarget) *connect.Request[flagsv1.UseCreditRequest] {
	return connect.NewRequest(&flagsv1.UseCreditRequest{CreditId: "coins:1", Target: target})
}

var onFlag = &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: "r-k3p9x2ma0b"}}

func TestTheCallersCreditGoesToTheTarget(t *testing.T) {
	useCase := &answering{}
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), "00000000-0000-0000-0000-000000000001"))

	_, err := use_credit_handler.New(useCase).UseCredit(ctx, request(onFlag))

	require.NoError(t, err)
	assert.Equal(t, use_credit_usecase.In{
		Account: "00000000-0000-0000-0000-000000000001", Linked: true, Credit: "coins:1",
		Target: grants.FlagTarget("r-k3p9x2ma0b"),
	}, useCase.in)
}

func TestNoTargetIsInvalid(t *testing.T) {
	_, err := use_credit_handler.New(&answering{}).UseCredit(t.Context(), request(&flagsv1.TimeTarget{}))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestEachRefusalHasItsCode(t *testing.T) {
	for err, code := range map[error]connect.Code{
		credits.ErrInvalidCredit:         connect.CodeInvalidArgument,
		credits.ErrUnknownCredit:         connect.CodeNotFound,
		credits.ErrNotYours:              connect.CodeNotFound,
		submissions.ErrUnknownSubmission: connect.CodeNotFound,
		catalog.ErrUnknownFlag:           connect.CodeNotFound,
		submissions.ErrGuest:             connect.CodePermissionDenied,
		submissions.ErrNotYours:          connect.CodePermissionDenied,
		catalog.ErrHeld:                  connect.CodePermissionDenied,
		credits.ErrUsed:                  connect.CodeFailedPrecondition,
		grants.ErrWaitsForReview:         connect.CodeFailedPrecondition,
		submissions.ErrNotPayable:        connect.CodeFailedPrecondition,
		submissions.ErrPaidAlready:       connect.CodeFailedPrecondition,
		submissions.ErrNotApproved:       connect.CodeFailedPrecondition,
		catalog.ErrRemoved:               connect.CodeFailedPrecondition,
		catalog.ErrNameTaken:             connect.CodeFailedPrecondition,
		grants.ErrNotTheFlag:             connect.CodeFailedPrecondition,
		errors.New("postgres is down"):   connect.CodeUnknown,
	} {
		_, got := use_credit_handler.New(&answering{err: fmt.Errorf("wrapped: %w", err)}).
			UseCredit(t.Context(), request(onFlag))
		assert.Equal(t, code, connect.CodeOf(got), "%v", err)
	}
}
