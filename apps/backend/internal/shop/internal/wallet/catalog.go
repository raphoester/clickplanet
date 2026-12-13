package wallet

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
)

type Quote struct {
	Quantity uint32
	Cents    uint32
}

const maxQuantity = 3000

func Packs() []Quote {
	return []Quote{{50, 200}, {125, 400}, {350, 980}, {1000, 2400}, {maxQuantity, 6000}}
}

// Price interpolates within one tier and rounds the total up once, to a whole cent.
func Price(quantity uint32) (Quote, error) {
	if quantity < 15 || quantity%5 != 0 {
		return Quote{}, ErrInvalid
	}
	var low Quote
	for _, high := range Packs() {
		if quantity <= high.Quantity {
			width := high.Quantity - low.Quantity
			cents := low.Cents + ((quantity-low.Quantity)*(high.Cents-low.Cents)+width-1)/width
			return Quote{quantity, cents}, nil
		}
		low = high
	}
	return Quote{}, ErrInvalid
}

// Covers checks an exact shortfall while holding the buyer lock. Reversals can
// leave an odd or negative balance, so round up to the next five units.
func (q Quote) Covers(cost uint32, balance int64) bool {
	if balance >= int64(cost) || balance < int64(cost)-maxQuantity {
		return false
	}
	return q.Quantity == max(15, (uint32(int64(cost)-balance)+4)/5*5)
}

type Offer struct {
	SKU   string
	Cost  uint32
	Items []cosmetics.Item
}

func (s *Service) Offers() []Offer {
	if s.catalog.LiveMode != s.live {
		return nil
	}
	offers := []Offer{
		{SKU: "freeze", Cost: 5},
		{SKU: "flag.week", Cost: 125},
		{SKU: "flag.month", Cost: 350},
		{SKU: "flag.year", Cost: 3000},
	}
	for _, o := range s.catalog.Offers(s.clock.Now()) {
		var cost uint32
		switch o.ProductID {
		case "pack.pl", "pack.pw":
			cost = 125
		case "emotes.rivals":
			cost = 50
		default:
			if len(o.Items) != 1 || o.Items[0].Slot != cosmetics.Frame {
				continue
			}
			cost = 75
		}
		offers = append(offers, Offer{SKU: string(o.ProductID), Cost: cost, Items: slices.Clone(o.Items)})
	}
	return offers
}

func (s *Service) offer(sku string) Offer {
	for _, o := range s.Offers() {
		if o.SKU == sku {
			return o
		}
	}
	return Offer{}
}
