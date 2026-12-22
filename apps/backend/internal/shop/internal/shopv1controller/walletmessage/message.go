package walletmessage

import (
	"context"
	"errors"
	"net/http"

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

// Cloudflare overwrites this header on every request, and the origin takes traffic from Cloudflare only.
func Country(header http.Header) wallet.Country {
	return wallet.CountryOf(header.Get("Cf-Ipcountry"))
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

var methods = map[wallet.Method]shopv1.WalletPaymentMethod{
	wallet.Card:        shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD,
	wallet.Paysafecard: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD,
	wallet.PhoneCredit: shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PHONE_CREDIT,
	wallet.Epin:        shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_EPIN,
}

// An old page sends no method: it pays by card.
func Method(p shopv1.WalletPaymentMethod) (wallet.Method, bool) {
	if p == shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_UNSPECIFIED {
		return wallet.Card, true
	}
	for method, value := range methods {
		if value == p {
			return method, true
		}
	}
	return "", false
}

func MethodProto(m wallet.Method) shopv1.WalletPaymentMethod {
	return methods[m]
}

func Methods(list []wallet.Method) []shopv1.WalletPaymentMethod {
	out := make([]shopv1.WalletPaymentMethod, 0, len(list))
	for _, m := range list {
		out = append(out, MethodProto(m))
	}
	return out
}

func TopUp(order wallet.TopUp, url string, balance int64) *shopv1.WalletTopUp {
	var revoked uint32
	if order.State == wallet.Paid || order.State == wallet.Reversed {
		revoked = order.Quote.Quantity - order.NetCredited()
	}
	return &shopv1.WalletTopUp{
		RepairDay: order.RepairDay,
		Id:        string(order.ID), OperationId: order.RequestID, Quantity: order.Quote.Quantity, Cents: order.Quote.Cents,
		Sku: order.SKU, State: State(order.State), Url: url, Balance: balance, LiveMode: order.LiveMode,
		RefundedCents: order.RefundedCents, RevokedShekels: revoked, Method: MethodProto(order.Method),
	}
}

func Spend(receipt wallet.Receipt, balance int64) *shopv1.WalletSpend {
	answer := &shopv1.WalletSpend{
		RepairDay: receipt.RepairDay,
		Id:        string(receipt.ID), OperationId: receipt.RequestID, Sku: receipt.SKU, Cost: receipt.Cost,
		State: State(receipt.State), Balance: balance, LiveMode: receipt.LiveMode,
	}
	if id := receipt.Target.Submission(); id != "" {
		answer.Target = &shopv1.WalletSpend_SubmissionId{SubmissionId: id}
	} else if flag := receipt.Target.Flag(); flag != "" {
		answer.Target = &shopv1.WalletSpend_Flag{Flag: flag}
	}
	return answer
}
