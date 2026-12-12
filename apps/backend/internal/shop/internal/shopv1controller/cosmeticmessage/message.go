package cosmeticmessage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

func Buyer(ctx context.Context) (orders.AccountID, error) {
	return orders.BuyerOf(cpctx.GetAccount(ctx), cpctx.GetLinked(ctx)) //nolint:wrapcheck // the caller maps guest errors.
}

var slots = map[cosmetics.Slot]shopv1.CosmeticSlot{
	cosmetics.Nameplate: shopv1.CosmeticSlot_COSMETIC_SLOT_NAMEPLATE,
	cosmetics.Frame:     shopv1.CosmeticSlot_COSMETIC_SLOT_FRAME,
	cosmetics.EmotePack: shopv1.CosmeticSlot_COSMETIC_SLOT_EMOTE_PACK,
	cosmetics.Badge:     shopv1.CosmeticSlot_COSMETIC_SLOT_BADGE,
	cosmetics.Effect:    shopv1.CosmeticSlot_COSMETIC_SLOT_EFFECT,
}

func Slot(value shopv1.CosmeticSlot) cosmetics.Slot {
	for slot, v := range slots {
		if v == value {
			return slot
		}
	}
	return ""
}

func Item(i cosmetics.Item) (*shopv1.CosmeticItem, error) {
	slot, ok := slots[i.Slot]
	if !ok {
		return nil, fmt.Errorf("unknown cosmetic slot %q", i.Slot)
	}
	return &shopv1.CosmeticItem{ItemId: string(i.ItemID), Slot: slot}, nil
}

func Offer(o cosmetics.Offer, live bool) (*shopv1.CosmeticOffer, error) {
	offer := &shopv1.CosmeticOffer{LiveMode: live, ProductId: string(o.ProductID), Amount: o.Amount, Currency: o.Currency, Country: o.Country, Season: o.Season}
	if !o.StartsAt.IsZero() {
		offer.StartsAt = timestamppb.New(o.StartsAt)
	}
	if !o.EndsAt.IsZero() {
		offer.EndsAt = timestamppb.New(o.EndsAt)
	}
	for _, i := range o.Items {
		item, err := Item(i)
		if err != nil {
			return nil, err
		}
		offer.Items = append(offer.Items, item)
	}
	return offer, nil
}

var states = map[cosmetics.State]shopv1.CosmeticOrderState{
	cosmetics.Pending:    shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_PENDING,
	cosmetics.Processing: shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_PROCESSING,
	cosmetics.Paid:       shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_PAID,
	cosmetics.Failed:     shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_FAILED,
	cosmetics.Expired:    shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_EXPIRED,
	cosmetics.Reversed:   shopv1.CosmeticOrderState_COSMETIC_ORDER_STATE_REVERSED,
}

// Append the items to read, either the checkout snapshot or the current grants.
const Columns = `o.id, o.state, o.product_id, o.amount, o.currency, o.country, o.season, o.starts_at, o.ends_at, o.checkout_live`

func Order(row interface{ Scan(...any) error }, extra ...any) (*shopv1.CosmeticOrder, error) {
	var order shopv1.CosmeticOrder
	var offer cosmetics.Offer
	var state cosmetics.State
	var starts, ends sql.NullTime
	var items []byte
	var live bool
	fields := make([]any, 0, 11+len(extra))
	fields = append(fields, &order.OrderId, &state, &offer.ProductID, &offer.Amount, &offer.Currency,
		&offer.Country, &offer.Season, &starts, &ends, &live, &items)
	if err := row.Scan(append(fields, extra...)...); err != nil {
		return nil, fmt.Errorf("read cosmetic order: %w", err)
	}
	if err := json.Unmarshal(items, &offer.Items); err != nil {
		return nil, fmt.Errorf("read cosmetic snapshot: %w", err)
	}
	offer.StartsAt, offer.EndsAt = starts.Time, ends.Time
	var err error
	order.Offer, err = Offer(offer, live)
	if err != nil {
		return nil, err
	}
	var ok bool
	order.State, ok = states[state]
	if !ok {
		return nil, fmt.Errorf("unknown cosmetic order state %q", state)
	}
	return &order, nil
}
