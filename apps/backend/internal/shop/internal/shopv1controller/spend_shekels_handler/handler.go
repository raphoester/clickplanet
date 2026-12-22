package spend_shekels_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Purchases interface {
	LiveMode() bool
	Spend(context.Context, wallet.Purchase) (wallet.Receipt, error)
	Balance(context.Context, orders.AccountID) (int64, error)
}

type SpendShekelsHandler struct{ Purchases Purchases }

func (h SpendShekelsHandler) SpendShekels(
	ctx context.Context, req *connect.Request[shopv1.SpendShekelsRequest],
) (*connect.Response[shopv1.WalletSpend], error) {
	buyer, err := walletmessage.Buyer(ctx, h.Purchases != nil && h.Purchases.LiveMode() == req.Msg.GetLiveMode())
	if err != nil {
		return nil, err //nolint:wrapcheck // buyer refusal is already a Connect error.
	}
	var target orders.Target
	if req.Msg.GetTarget() != nil {
		target, err = orders.ParseTarget(req.Msg.GetSubmissionId(), req.Msg.GetFlag())
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, orders.ErrInvalidTarget)
		}
	}
	receipt, err := h.Purchases.Spend(ctx, wallet.Purchase{
		Buyer: buyer, RequestID: req.Msg.GetOperationId(), SKU: req.Msg.GetSku(), Cost: req.Msg.GetExpectedShekels(),
		Target: target, StartsNow: req.Msg.GetStartsNow(), RepairDay: req.Msg.GetRepairDay(),
	})
	if err != nil {
		return nil, walletmessage.Refusal(err) //nolint:wrapcheck // maps the refusal.
	}
	balance, err := h.Purchases.Balance(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read balance after spend: %w", err)
	}
	return walletmessage.Private(walletmessage.Spend(receipt, balance)), nil
}
