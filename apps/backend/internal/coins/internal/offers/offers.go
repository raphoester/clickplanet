package offers

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	ErrInvalidOffers = errors.New("these offers cannot be sold")
	ErrNotOnSale     = errors.New("no such offer on sale at this price")
	ErrLocked        = errors.New("the buyer's level has not unlocked this kind")
)

// Kind is a kind of charge, in planet's words: planet.v1.BonusKind without its prefix, in lower case.
type Kind string

func KindOf(theirs planetv1.BonusKind) (Kind, bool) {
	name, known := planetv1.BonusKind_name[int32(theirs)]
	if !known || theirs == planetv1.BonusKind_BONUS_KIND_UNSPECIFIED {
		return "", false
	}
	return Kind(strings.ToLower(strings.TrimPrefix(name, "BONUS_KIND_"))), true
}

func (k Kind) Theirs() planetv1.BonusKind {
	return planetv1.BonusKind(planetv1.BonusKind_value["BONUS_KIND_"+strings.ToUpper(string(k))])
}

type Offer struct {
	Kind     Kind
	Quantity uint32
	Price    uint64
}

// Offers are the bonuses on sale, in the order the page shows them.
type Offers []Offer

func OffersOf(listed []*coinsv1.BonusOffer) (Offers, error) {
	offers := make(Offers, 0, len(listed))
	seen := cpcolls.NewSet[Offer]()
	var refused []error
	for i, offer := range listed {
		kind, known := KindOf(offer.GetKind())
		if !known {
			refused = append(refused, fmt.Errorf("bonuses[%d].kind is %s", i, offer.GetKind()))
		}
		if offer.GetQuantity() == 0 {
			refused = append(refused, fmt.Errorf("bonuses[%d].quantity is 0", i))
		}
		if offer.GetPrice() == 0 {
			refused = append(refused, fmt.Errorf("bonuses[%d].price is 0", i))
		}
		pack := Offer{Kind: kind, Quantity: offer.GetQuantity()}
		if seen.Contains(pack) {
			refused = append(refused, fmt.Errorf("bonuses[%d] sells %d %s again", i, pack.Quantity, kind))
		}
		seen.Add(pack)
		offers = append(offers, Offer{Kind: kind, Quantity: offer.GetQuantity(), Price: offer.GetPrice()})
	}
	if err := errors.Join(refused...); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidOffers, err)
	}
	return offers, nil
}

func (o Offers) Snapshot() []*coinsv1.BonusOffer {
	listed := make([]*coinsv1.BonusOffer, 0, len(o))
	for _, offer := range o {
		listed = append(listed, &coinsv1.BonusOffer{Kind: offer.Kind.Theirs(), Quantity: offer.Quantity, Price: offer.Price})
	}
	return listed
}

// Sold is the offer the buyer asked, when it is on sale at the price the buyer saw and of a kind not locked for it.
func (o Offers) Sold(wanted Offer, locked []Kind) (Offer, error) {
	if slices.Contains(locked, wanted.Kind) {
		return Offer{}, fmt.Errorf("%w: %s", ErrLocked, wanted.Kind)
	}
	if !slices.Contains(o, wanted) {
		return Offer{}, fmt.Errorf("%w: %d %s for %d", ErrNotOnSale, wanted.Quantity, wanted.Kind, wanted.Price)
	}
	return wanted, nil
}

type Store interface {
	Offers(ctx context.Context) (Offers, error)
	Save(ctx context.Context, offers Offers) error
}
