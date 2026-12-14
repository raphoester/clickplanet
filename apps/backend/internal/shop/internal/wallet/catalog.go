package wallet

import (
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/margins"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
)

type Quote struct {
	Quantity uint32
	Cents    uint32
}

const (
	maxQuantity      = 3000
	smallestQuantity = 15
)

// Packs are the list prices.
func Packs() []Quote {
	return []Quote{{50, 200}, {125, 400}, {350, 980}, {1000, 2400}, {maxQuantity, 6000}}
}

// Price is a list price: it interpolates within one tier and rounds the total up once, to a whole cent.
func Price(quantity uint32) (Quote, error) {
	return Tariff{}.Price(quantity)
}

// Pricing is the list, the sale the operator set and the rule no charge may break.
type Pricing struct {
	sale packsale.Sale
	rule margins.Rule
}

// NewPricing refuses a list or a sale under which a pack or the smallest shortfall would leave no money.
func NewPricing(sale packsale.Sale, rule margins.Rule) (Pricing, error) {
	p := Pricing{sale: sale, rule: rule}
	tariffs := []Tariff{p.tariff(packsale.Sale{})}
	if sale.On() {
		tariffs = append(tariffs, p.tariff(sale))
	}
	for _, t := range tariffs {
		charges := []Quote{}
		for _, pack := range t.Packs() {
			charges = append(charges, pack.Quote)
		}
		smallest, err := t.Price(t.Smallest())
		if err != nil {
			return Pricing{}, err
		}
		for _, charge := range append(charges, smallest) {
			if !rule.Allows(charge.Cents) {
				return Pricing{}, fmt.Errorf("%w: %d Shekels for %d cents at %d%% off leave no money after VAT and fees",
					ErrInvalid, charge.Quantity, charge.Cents, t.sale.PercentOff())
			}
		}
	}
	return p, nil
}

func (p Pricing) tariff(sale packsale.Sale) Tariff {
	return Tariff{sale: sale, floor: p.rule.Floor()}
}

// At is what a top-up agreed at that moment costs.
func (p Pricing) At(now time.Time) Tariff {
	return p.tariff(p.sale.At(now))
}

// Tariff is the price of every quantity at one moment: the list, or the sale's while it runs. No charge is under
// its floor. The zero Tariff is the list with no floor.
type Tariff struct {
	sale  packsale.Sale
	floor uint32
}

type Pack struct {
	Quote
	// Zero outside a sale.
	ListCents uint32
}

func (t Tariff) Sale() packsale.Sale { return t.sale }

func (t Tariff) Packs() []Pack {
	packs := []Pack{}
	for _, list := range Packs() {
		pack := Pack{Quote: Quote{list.Quantity, t.sale.Price(list.Cents)}}
		if t.sale.On() {
			pack.ListCents = list.Cents
		}
		packs = append(packs, pack)
	}
	return packs
}

func (t Tariff) quotes() []Quote {
	quotes := []Quote{}
	for _, pack := range t.Packs() {
		quotes = append(quotes, pack.Quote)
	}
	return quotes
}

// Price interpolates between this tariff's pack points, starting at zero, and rounds the total up once, to a whole
// cent. A sale's shortfall so never costs more than the sale's next pack.
func (t Tariff) Price(quantity uint32) (Quote, error) {
	if quantity < smallestQuantity || quantity%5 != 0 {
		return Quote{}, ErrInvalid
	}
	var low Quote
	for _, high := range t.quotes() {
		if quantity <= high.Quantity {
			width := high.Quantity - low.Quantity
			cents := low.Cents + ((quantity-low.Quantity)*(high.Cents-low.Cents)+width-1)/width
			return Quote{quantity, cents}, nil
		}
		low = high
	}
	return Quote{}, ErrInvalid
}

// Smallest is the fewest Shekels a shortfall buys: 15, or more while 15 would cost less than the floor. The buyer
// then gets every Shekel the charge pays for at this tariff's rate.
func (t Tariff) Smallest() uint32 {
	for quantity := uint32(smallestQuantity); quantity < maxQuantity; quantity += 5 {
		if price, err := t.Price(quantity); err == nil && price.Cents >= t.floor {
			return quantity
		}
	}
	return maxQuantity
}

// Covers checks an exact shortfall while holding the buyer lock. Reversals can
// leave an odd or negative balance, so round up to the next five units.
func (t Tariff) Covers(q Quote, cost uint32, balance int64) bool {
	if balance >= int64(cost) || balance < int64(cost)-maxQuantity {
		return false
	}
	return q.Quantity == max(t.Smallest(), (uint32(int64(cost)-balance)+4)/5*5)
}

// terms are what an order keeps of a sale: the list price it was cut from, and the cut.
func (t Tariff) terms(quantity uint32) (listCents, percentOff uint32) {
	if !t.sale.On() {
		return 0, 0
	}
	list, err := Price(quantity)
	if err != nil {
		return 0, 0
	}
	return list.Cents, t.sale.PercentOff()
}

func (t Tariff) offers(q Quote) bool {
	return slices.Contains(t.quotes(), q)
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

// Tariff is the price of a top-up agreed now.
func (s *Service) Tariff() Tariff {
	return s.pricing.At(s.clock.Now())
}
