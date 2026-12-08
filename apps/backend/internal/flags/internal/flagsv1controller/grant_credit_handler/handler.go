package grant_credit_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/creditmessage"
)

type UseCase interface {
	Execute(ctx context.Context, in grant_credit_usecase.In) error
}

func New(useCase UseCase) GrantCreditHandler {
	return GrantCreditHandler{useCase: useCase}
}

// Another module's credit, under the id it chose.
type GrantCreditHandler struct {
	useCase UseCase
}

func (h GrantCreditHandler) GrantCredit(
	ctx context.Context,
	req *connect.Request[flagsv1.GrantCreditRequest],
) (*connect.Response[flagsv1.GrantCreditResponse], error) {
	in, err := inOf(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = h.useCase.Execute(ctx, in)
	switch {
	case errors.Is(err, credits.ErrGrantedOther):
		return nil, connect.NewError(connect.CodeAlreadyExists, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.GrantCreditResponse{}), nil
}

func inOf(msg *flagsv1.GrantCreditRequest) (grant_credit_usecase.In, error) {
	id, err := credits.ParseCreditID(msg.GetCreditId())
	if err != nil {
		return grant_credit_usecase.In{}, err //nolint:wrapcheck // the parse names it.
	}
	account, err := catalog.ParseAccountID(msg.GetAccountId())
	if err != nil {
		return grant_credit_usecase.In{}, err //nolint:wrapcheck // the parse names it.
	}
	period, err := creditmessage.PeriodOf(msg.GetPeriod())
	if err != nil {
		return grant_credit_usecase.In{}, err //nolint:wrapcheck // the parse names it.
	}
	source, err := creditmessage.SourceOf(msg.GetSource())
	if err != nil {
		return grant_credit_usecase.In{}, err //nolint:wrapcheck // the parse names it.
	}
	return grant_credit_usecase.In{Credit: id, Account: account, Period: period, Source: source}, nil
}
