package checkoutmessage

import (
	"errors"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_payables"
)

func Refusal(err error) error {
	var pending *create_checkout_usecase.InProgress
	switch {
	case errors.As(err, &pending):
		refusal := connect.NewError(connect.CodeAlreadyExists, pending)
		if detail, detailErr := connect.NewErrorDetail(&shopv1.CheckoutInProgress{CheckoutId: string(pending.ID)}); detailErr == nil {
			refusal.AddDetail(detail)
		}
		return refusal
	case errors.Is(err, orders.ErrGuest), errors.Is(err, rpc_payables.ErrNotYours):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, rpc_payables.ErrUnknown), errors.Is(err, create_checkout_usecase.ErrPrevious):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, create_checkout_usecase.ErrChoosing), errors.Is(err, plans.ErrOff),
		errors.Is(err, rpc_payables.ErrNotPayable), errors.Is(err, renewals.ErrRenewing):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, rpc_payables.ErrInvalidCredit), errors.Is(err, plans.ErrInvalidPlan),
		errors.Is(err, orders.ErrNoAgreement), errors.Is(err, orders.ErrInvalidSource):
		return connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return err
	}
}
