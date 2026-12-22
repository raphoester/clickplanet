package cosmetics

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

type (
	ProductID string
	ItemID    string
	Slot      string
)

const (
	Nameplate Slot = "nameplate"
	Frame     Slot = "frame"
	EmotePack Slot = "emote_pack"
	Badge     Slot = "badge"
	Effect    Slot = "effect"
)

func (s Slot) Valid() bool {
	return s == Frame || s == EmotePack || s == Badge || s == Effect
}

type Item struct {
	ItemID ItemID `json:"item_id"`
	Slot   Slot   `json:"slot"`
}

type Offer struct {
	ProductID  ProductID
	Items      []Item
	WalletOnly bool // Amount and currency are reference values. The wallet charges Shekels.
	PriceID    plans.PriceID
	Amount     uint32
	Currency   string
	Country    string
	Season     string
	StartsAt   time.Time
	EndsAt     time.Time
}

// SameTerms compares what a buyer would receive and pay. Presentation order and attribution do not change the deal.
// PostgreSQL stores the sale bounds at microsecond precision.
func (o Offer) SameTerms(other Offer) bool {
	if o.ProductID != other.ProductID || o.WalletOnly != other.WalletOnly || o.PriceID != other.PriceID ||
		o.Amount != other.Amount || o.Currency != other.Currency || o.Country != other.Country || o.Season != other.Season ||
		!o.StartsAt.Round(time.Microsecond).Equal(other.StartsAt.Round(time.Microsecond)) ||
		!o.EndsAt.Round(time.Microsecond).Equal(other.EndsAt.Round(time.Microsecond)) || len(o.Items) != len(other.Items) {
		return false
	}
	items := cpcolls.NewSet(o.Items...)
	for _, item := range other.Items {
		if !items.Contains(item) {
			return false
		}
	}
	return true
}

var (
	identifier     = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	currency       = regexp.MustCompile(`^[a-z]{3}$`)
	country        = regexp.MustCompile(`^[a-z]{2}$`)
	ErrUnavailable = errors.New("cosmetic is not on sale")
)

type Catalog struct {
	LiveMode      bool
	WalletEnabled bool
	offers        []Offer
}

func NewCatalog(offers []Offer) (Catalog, error) {
	if len(offers) == 0 {
		return Catalog{}, errors.New("no cosmetic offers configured")
	}
	products := cpcolls.NewSet[ProductID]()
	prices := cpcolls.NewSet[plans.PriceID]()
	slots := map[ItemID]Slot{}
	for _, o := range offers {
		if !identifier.MatchString(string(o.ProductID)) || products.Contains(o.ProductID) || len(o.Items) == 0 {
			return Catalog{}, fmt.Errorf("invalid, duplicate or empty cosmetic product %q", o.ProductID)
		}
		products.Add(o.ProductID)
		if o.Amount == 0 || !currency.MatchString(o.Currency) {
			return Catalog{}, fmt.Errorf("invalid amount or currency for %s", o.ProductID)
		}
		if o.WalletOnly {
			if o.PriceID != "" {
				return Catalog{}, fmt.Errorf("wallet-only product %s cannot have a Stripe price", o.ProductID)
			}
		} else {
			if _, err := plans.ParsePriceID(o.PriceID.String()); err != nil || prices.Contains(o.PriceID) {
				return Catalog{}, fmt.Errorf("invalid or duplicate price for %s", o.ProductID)
			}
			prices.Add(o.PriceID)
		}
		if (o.Country != "" && !country.MatchString(o.Country)) || (o.Season != "" && !identifier.MatchString(o.Season)) ||
			(!o.EndsAt.IsZero() && !o.EndsAt.After(o.StartsAt)) {
			return Catalog{}, fmt.Errorf("invalid country, season or sale period for %s", o.ProductID)
		}
		ids := cpcolls.NewSet[ItemID]()
		for _, i := range o.Items {
			if !identifier.MatchString(string(i.ItemID)) || !i.Slot.Valid() || ids.Contains(i.ItemID) ||
				(slots[i.ItemID] != "" && slots[i.ItemID] != i.Slot) {
				return Catalog{}, fmt.Errorf("invalid or inconsistent item %q in %s", i.ItemID, o.ProductID)
			}
			ids.Add(i.ItemID)
			slots[i.ItemID] = i.Slot
		}
	}
	return Catalog{offers: offers}, nil
}

func (c Catalog) Offers(at time.Time) []Offer {
	offers := make([]Offer, 0, len(c.offers))
	for _, o := range c.offers {
		if o.WalletOnly && !c.WalletEnabled {
			continue
		}
		if !at.Before(o.StartsAt) && (o.EndsAt.IsZero() || at.Before(o.EndsAt)) {
			offers = append(offers, o)
		}
	}
	return offers
}
