package create_top_up_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Checkout interface {
	LiveMode() bool
	Create(context.Context, wallet.Checkout) (wallet.Page, error)
	Balance(context.Context, orders.AccountID) (int64, error)
}

type CreateTopUpHandler struct{ Checkout Checkout }

func (h CreateTopUpHandler) CreateTopUp(
	ctx context.Context, req *connect.Request[shopv1.CreateTopUpRequest],
) (*connect.Response[shopv1.WalletTopUp], error) {
	buyer, err := walletmessage.Buyer(ctx, h.Checkout != nil && h.Checkout.LiveMode() == req.Msg.GetLiveMode())
	if err != nil {
		return nil, err //nolint:wrapcheck // buyer refusal is already a Connect error.
	}
	source, err := orders.ParseSource(req.Msg.GetSource())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, orders.ErrInvalidSource)
	}
	method, ok := walletmessage.Method(req.Msg.GetMethod())
	if !ok {
		return nil, connect.NewError(connect.CodeInvalidArgument, wallet.ErrInvalid)
	}
	page, err := h.Checkout.Create(ctx, wallet.Checkout{
		RepairDay: req.Msg.GetRepairDay(),
		Buyer:     buyer, RequestID: req.Msg.GetOperationId(), SKU: req.Msg.GetSku(), Source: source,
		StartsNow: req.Msg.GetStartsNow(), Method: method, Country: walletmessage.Country(req.Header()),
		Quote: wallet.Quote{Quantity: req.Msg.GetQuantity(), Cents: req.Msg.GetExpectedCents()},
	})
	if err != nil {
		return nil, walletmessage.Refusal(err) //nolint:wrapcheck // maps the refusal.
	}
	balance, err := h.Checkout.Balance(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read balance after checkout: %w", err)
	}
	// Two tabs can share an open order. Acknowledge this tab's key, leaving the original on the receipt.
	answer := walletmessage.TopUp(page.Order, page.URL, balance)
	answer.OperationId = req.Msg.GetOperationId()
	return walletmessage.Private(answer), nil
}
