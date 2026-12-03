package admin_grant_credit_handler

import (
	"context"
	"fmt"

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

func New(useCase UseCase, ids credits.IDProvider) GrantCreditHandler {
	return GrantCreditHandler{useCase: useCase, ids: ids}
}

// The operator's credit, under an id drawn for it.
type GrantCreditHandler struct {
	useCase UseCase
	ids     credits.IDProvider
}

func (h GrantCreditHandler) GrantCredit(
	ctx context.Context,
	req *connect.Request[flagsv1.AdminGrantCreditRequest],
) (*connect.Response[flagsv1.AdminGrantCreditResponse], error) {
	account, err := catalog.ParseAccountID(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	period, err := creditmessage.PeriodOf(req.Msg.GetPeriod())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	id, err := h.ids.NewID()
	if err != nil {
		return nil, fmt.Errorf("failed to draw the credit's id: %w", err)
	}
	if err := h.useCase.Execute(ctx, grant_credit_usecase.In{
		Credit: id, Account: account, Period: period, Source: credits.Operator,
	}); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.AdminGrantCreditResponse{CreditId: id.String()}), nil
}
