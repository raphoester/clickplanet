package equip_cosmetic_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type Collection interface {
	Equip(context.Context, orders.AccountID, cosmetics.Slot, cosmetics.ItemID) error
}

type EquipCosmeticHandler struct{ Collection Collection }

func (h EquipCosmeticHandler) EquipCosmetic(
	ctx context.Context,
	req *connect.Request[shopv1.EquipCosmeticRequest],
) (*connect.Response[shopv1.EquipCosmeticResponse], error) {
	buyer, err := cosmeticmessage.Buyer(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodePermissionDenied, orders.ErrGuest)
	}
	slot := cosmeticmessage.Slot(req.Msg.GetSlot())
	item := cosmetics.ItemID(req.Msg.GetItemId())
	// Older clients can still set or clear the one frame through the former nameplate slot.
	if slot == cosmetics.Nameplate {
		slot = cosmetics.Frame
		if item == "nameplate.pl" {
			item = "frame.pl"
		}
	}
	if !slot.Valid() {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("unknown cosmetic slot"))
	}
	err = h.Collection.Equip(ctx, buyer, slot, item)
	if errors.Is(err, cosmetics.ErrNotOwned) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, cosmetics.ErrNotOwned)
	}
	if err != nil {
		return nil, fmt.Errorf("equip cosmetic: %w", err)
	}
	return connect.NewResponse(&shopv1.EquipCosmeticResponse{}), nil
}
