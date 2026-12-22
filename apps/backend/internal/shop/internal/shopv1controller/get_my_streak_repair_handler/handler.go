package get_my_streak_repair_handler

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
	StreakRepair(context.Context, orders.AccountID) (wallet.StreakRepair, error)
}

type GetMyStreakRepairHandler struct{ Query Query }

func (h GetMyStreakRepairHandler) GetMyStreakRepair(
	ctx context.Context, _ *connect.Request[shopv1.GetMyStreakRepairRequest],
) (*connect.Response[shopv1.GetMyStreakRepairResponse], error) {
	buyer, err := walletmessage.Buyer(ctx, h.Query != nil)
	if err != nil {
		return nil, err //nolint:wrapcheck // buyer refusal is already a Connect error.
	}
	offer, err := h.Query.StreakRepair(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read streak repair: %w", err)
	}
	answer := &shopv1.GetMyStreakRepairResponse{LostOn: offer.LostOn, Days: offer.Days}
	if offer.LostOn != "" {
		answer.ExpiresAt = timestamppb.New(offer.ExpiresAt)
	}
	return walletmessage.Private(answer), nil
}
