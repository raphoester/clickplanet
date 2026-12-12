package get_my_top_up_handler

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
	Order(context.Context, orders.AccountID, wallet.ID) (wallet.TopUp, error)
	Balance(context.Context, orders.AccountID) (int64, error)
}

type GetMyTopUpHandler struct{ Query Query }

func (h GetMyTopUpHandler) GetMyTopUp(
	ctx context.Context, req *connect.Request[shopv1.GetMyTopUpRequest],
) (*connect.Response[shopv1.WalletTopUp], error) {
	buyer, err := walletmessage.Buyer(ctx, h.Query != nil)
	if err != nil {
		return nil, err //nolint:wrapcheck // buyer refusal is already a Connect error.
	}
	if orders.ParseCheckoutID(req.Msg.GetId()) == "" {
		return nil, connect.NewError(connect.CodeNotFound, wallet.ErrUnknown)
	}
	order, err := h.Query.Order(ctx, buyer, wallet.ID(req.Msg.GetId()))
	if err != nil {
		return nil, walletmessage.Refusal(err) //nolint:wrapcheck // maps the refusal.
	}
	balance, err := h.Query.Balance(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read balance after confirmation: %w", err)
	}
	return walletmessage.Private(walletmessage.TopUp(order, "", balance)), nil
}
