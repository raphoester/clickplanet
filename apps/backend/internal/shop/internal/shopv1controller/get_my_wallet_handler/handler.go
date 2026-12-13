package get_my_wallet_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Query interface {
	LiveMode() bool
	Balance(context.Context, orders.AccountID) (int64, error)
	Activity(context.Context, orders.AccountID) ([]wallet.Activity, error)
}

type GetMyWalletHandler struct{ Query Query }

func (h GetMyWalletHandler) GetMyWallet(
	ctx context.Context, _ *connect.Request[shopv1.GetMyWalletRequest],
) (*connect.Response[shopv1.GetMyWalletResponse], error) {
	buyer, err := walletmessage.Buyer(ctx, h.Query != nil)
	if err != nil {
		return nil, err //nolint:wrapcheck // buyer refusal is already a Connect error.
	}
	activity, err := h.Query.Activity(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read wallet activity: %w", err)
	}
	balance, err := h.Query.Balance(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read wallet balance: %w", err)
	}
	answer := &shopv1.GetMyWalletResponse{Balance: balance, LiveMode: h.Query.LiveMode()}
	for _, entry := range activity {
		answer.Activity = append(answer.Activity, &shopv1.WalletActivity{
			Id: string(entry.ID), OperationId: entry.RequestID, Sku: entry.SKU, Delta: entry.Delta,
			Cents: entry.Cents, State: walletmessage.State(entry.State), At: timestamppb.New(entry.At),
			RefundedCents: entry.RefundedCents, RevokedShekels: entry.RevokedShekels, ReturnedShekels: entry.ReturnedShekels,
		})
	}
	return walletmessage.Private(answer), nil
}
