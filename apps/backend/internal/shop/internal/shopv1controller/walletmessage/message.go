package walletmessage

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

func Buyer(ctx context.Context, available bool) (orders.AccountID, error) {
	buyer, err := orders.BuyerOf(cpctx.GetAccount(ctx), cpctx.GetLinked(ctx))
	if err != nil {
		return orders.AccountID{}, connect.NewError(connect.CodePermissionDenied, orders.ErrGuest)
	}
	if !available {
		return orders.AccountID{}, connect.NewError(connect.CodeFailedPrecondition, wallet.ErrUnavailable)
	}
	return buyer, nil
}

func Refusal(err error) error {
	switch {
	case errors.Is(err, wallet.ErrInvalid), errors.Is(err, orders.ErrInvalidTarget):
		return connect.NewError(connect.CodeInvalidArgument, wallet.ErrInvalid)
	case errors.Is(err, wallet.ErrConsent):
		return connect.NewError(connect.CodeInvalidArgument, wallet.ErrConsent)
	case errors.Is(err, wallet.ErrUnknown):
		return connect.NewError(connect.CodeNotFound, wallet.ErrUnknown)
	case errors.Is(err, wallet.ErrMismatch):
		return connect.NewError(connect.CodeAlreadyExists, wallet.ErrMismatch)
	case errors.Is(err, cosmetics.ErrOwned):
		return connect.NewError(connect.CodeAlreadyExists, cosmetics.ErrOwned)
	case errors.Is(err, wallet.ErrInsufficient):
		return connect.NewError(connect.CodeFailedPrecondition, wallet.ErrInsufficient)
	case errors.Is(err, wallet.ErrUnavailable), errors.Is(err, cosmetics.ErrReserved):
		return connect.NewError(connect.CodeFailedPrecondition, wallet.ErrUnavailable)
	default:
		return err
	}
}

func Private[T any](message *T) *connect.Response[T] {
	response := connect.NewResponse(message)
	response.Header().Set("Cache-Control", "private, no-store")
	return response
}

var states = map[wallet.State]shopv1.WalletState{
	wallet.Pending:    shopv1.WalletState_WALLET_STATE_PENDING,
	wallet.Processing: shopv1.WalletState_WALLET_STATE_PROCESSING,
	wallet.Paid:       shopv1.WalletState_WALLET_STATE_PAID,
	wallet.Expired:    shopv1.WalletState_WALLET_STATE_EXPIRED,
	wallet.Failed:     shopv1.WalletState_WALLET_STATE_FAILED,
	wallet.Reversed:   shopv1.WalletState_WALLET_STATE_REVERSED,
	wallet.Delivered:  shopv1.WalletState_WALLET_STATE_DELIVERED,
	wallet.Refunded:   shopv1.WalletState_WALLET_STATE_REFUNDED,
}

func State(s wallet.State) shopv1.WalletState {
	return states[s]
}

func TopUp(order wallet.TopUp, url string, balance int64) *shopv1.WalletTopUp {
	var revoked uint32
	if order.State == wallet.Paid || order.State == wallet.Reversed {
		revoked = order.Quote.Quantity - order.NetCredited()
	}
	return &shopv1.WalletTopUp{
		Id: string(order.ID), OperationId: order.RequestID, Quantity: order.Quote.Quantity, Cents: order.Quote.Cents,
		Sku: order.SKU, State: State(order.State), Url: url, Balance: balance, LiveMode: order.LiveMode,
		RefundedCents: order.RefundedCents, RevokedShekels: revoked,
	}
}

func Spend(receipt wallet.Receipt, balance int64) *shopv1.WalletSpend {
	answer := &shopv1.WalletSpend{
		Id: string(receipt.ID), OperationId: receipt.RequestID, Sku: receipt.SKU, Cost: receipt.Cost,
		State: State(receipt.State), Balance: balance, LiveMode: receipt.LiveMode,
	}
	if id := receipt.Target.Submission(); id != "" {
		answer.Target = &shopv1.WalletSpend_SubmissionId{SubmissionId: id}
	} else if flag := receipt.Target.Flag(); flag != "" {
		answer.Target = &shopv1.WalletSpend_Flag{Flag: flag}
	}
	return answer
}
