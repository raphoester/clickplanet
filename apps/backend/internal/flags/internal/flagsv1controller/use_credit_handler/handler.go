package use_credit_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/use_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in use_credit_usecase.In) error
}

func New(useCase UseCase) UseCreditHandler {
	return UseCreditHandler{useCase: useCase}
}

type UseCreditHandler struct {
	useCase UseCase
}

func (h UseCreditHandler) UseCredit(
	ctx context.Context,
	req *connect.Request[flagsv1.UseCreditRequest],
) (*connect.Response[flagsv1.UseCreditResponse], error) {
	target, err := grants.ParseTarget(req.Msg.GetTarget().GetSubmissionId(), req.Msg.GetTarget().GetFlag())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.useCase.Execute(ctx, use_credit_usecase.In{
		Account: cpctx.GetAccount(ctx), Linked: cpctx.GetLinked(ctx), Credit: req.Msg.GetCreditId(), Target: target,
	})
	switch {
	case errors.Is(err, credits.ErrInvalidCredit):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	// Another account's credit is none of the caller's.
	case errors.Is(err, credits.ErrUnknownCredit), errors.Is(err, credits.ErrNotYours):
		return nil, connect.NewError(connect.CodeNotFound, credits.ErrUnknownCredit)
	case errors.Is(err, submissions.ErrUnknownSubmission), errors.Is(err, catalog.ErrUnknownFlag):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, submissions.ErrGuest), errors.Is(err, submissions.ErrNotYours), errors.Is(err, catalog.ErrHeld):
		return nil, connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, credits.ErrUsed), errors.Is(err, grants.ErrWaitsForReview),
		errors.Is(err, submissions.ErrNotPayable), errors.Is(err, submissions.ErrPaidAlready),
		errors.Is(err, submissions.ErrNotApproved), errors.Is(err, catalog.ErrRemoved),
		errors.Is(err, catalog.ErrNameTaken), errors.Is(err, grants.ErrNotTheFlag):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.UseCreditResponse{}), nil
}
