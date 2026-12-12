package get_my_spend_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Query interface {
	Receipt(context.Context, orders.AccountID, string) (wallet.Receipt, error)
	Balance(context.Context, orders.AccountID) (int64, error)
}

type GetMySpendHandler struct{ Query Query }

func (h GetMySpendHandler) GetMySpend(
	ctx context.Context, req *connect.Request[shopv1.GetMySpendRequest],
) (*connect.Response[shopv1.WalletSpend], error) {
	buyer, err := walletmessage.Buyer(ctx, h.Query != nil)
	if err != nil {
		return nil, err //nolint:wrapcheck // buyer refusal is already a Connect error.
	}
	receipt, err := h.Query.Receipt(ctx, buyer, req.Msg.GetOperationId())
	if err != nil {
		return nil, walletmessage.Refusal(err) //nolint:wrapcheck // maps the refusal.
	}
	balance, err := h.Query.Balance(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read balance after purchase: %w", err)
	}
	return walletmessage.Private(walletmessage.Spend(receipt, balance)), nil
}
