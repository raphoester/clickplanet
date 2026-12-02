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
	ErrNoItem        = errors.New("an offer of no item")
	ErrNotOnSale     = errors.New("no such offer on sale at this price")
	ErrLocked        = errors.New("the buyer has not unlocked this kind")
)

// Item is what an offer sells: a kind of charge in planet's words (planet.v1.BonusKind without its prefix, in lower
// case), or a streak freeze.
type Item string

const StreakFreeze Item = "streak_freeze"

func ChargeOf(theirs planetv1.BonusKind) (Item, bool) {
	name, known := planetv1.BonusKind_name[int32(theirs)]
	if !known || theirs == planetv1.BonusKind_BONUS_KIND_UNSPECIFIED {
		return "", false
	}
	return Item(strings.ToLower(strings.TrimPrefix(name, "BONUS_KIND_"))), true
}

// Charge is true for a kind of charge, which planet's wallet keeps and a level unlocks.
func (i Item) Charge() bool { return i != StreakFreeze }

func (i Item) Theirs() planetv1.BonusKind {
	return planetv1.BonusKind(planetv1.BonusKind_value["BONUS_KIND_"+strings.ToUpper(string(i))])
}

type Offer struct {
	Item     Item
	Quantity uint32
	Price    uint64
}

// OfferOf reads one offer, and names what is wrong with it at its place in the list.
func OfferOf(listed *coinsv1.Offer, at string) (Offer, error) {
	offer := Offer{Price: listed.GetPrice()}
	var (
		refused []error
		path    string
	)
	switch item := listed.GetItem().(type) {
	case *coinsv1.Offer_Charges:
		path = at + ".charges"
		charge, known := ChargeOf(item.Charges.GetKind())
		if !known {
			refused = append(refused, fmt.Errorf("%s.kind is %s", path, item.Charges.GetKind()))
		}
		offer.Item, offer.Quantity = charge, item.Charges.GetQuantity()
	case *coinsv1.Offer_StreakFreezes:
		path = at + ".streak_freezes"
		offer.Item, offer.Quantity = StreakFreeze, item.StreakFreezes.GetQuantity()
	case nil:
		return Offer{}, fmt.Errorf("%w: %s", ErrNoItem, at)
	default:
		return Offer{}, fmt.Errorf("%w: %s is %T", ErrNoItem, at, item)
	}
	if offer.Quantity == 0 {
		refused = append(refused, fmt.Errorf("%s.quantity is 0", path))
	}
	if offer.Price == 0 {
		refused = append(refused, fmt.Errorf("%s.price is 0", at))
	}
	return offer, errors.Join(refused...)
}

func (o Offer) Snapshot() *coinsv1.Offer {
	if o.Item == StreakFreeze {
		return &coinsv1.Offer{
			Item: &coinsv1.Offer_StreakFreezes{StreakFreezes: &coinsv1.StreakFreezes{Quantity: o.Quantity}}, Price: o.Price,
		}
	}
	return &coinsv1.Offer{
		Item: &coinsv1.Offer_Charges{Charges: &coinsv1.Charges{Kind: o.Item.Theirs(), Quantity: o.Quantity}}, Price: o.Price,
	}
}

// Offers are what is on sale, in the order the shop shows them.
type Offers []Offer

func OffersOf(listed []*coinsv1.Offer) (Offers, error) {
	offers := make(Offers, 0, len(listed))
	seen := cpcolls.NewSet[Offer]()
	var refused []error
	for i, listed := range listed {
		at := fmt.Sprintf("offers[%d]", i)
		offer, err := OfferOf(listed, at)
		if err != nil {
			refused = append(refused, err)
		}
		if errors.Is(err, ErrNoItem) {
			continue
		}
		pack := Offer{Item: offer.Item, Quantity: offer.Quantity}
		if seen.Contains(pack) {
			refused = append(refused, fmt.Errorf("%s sells %d %s again", at, pack.Quantity, pack.Item))
		}
		seen.Add(pack)
		offers = append(offers, offer)
	}
	if err := errors.Join(refused...); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidOffers, err)
	}
	return offers, nil
}

func (o Offers) Snapshot() []*coinsv1.Offer {
	listed := make([]*coinsv1.Offer, 0, len(o))
	for _, offer := range o {
		listed = append(listed, offer.Snapshot())
	}
	return listed
}

// Sold is the offer the buyer asked, when it is on sale at the price the buyer saw and, for a charge, of a kind it
// unlocked. A freeze needs no level.
func (o Offers) Sold(wanted Offer, unlocked []Item) (Offer, error) {
	if wanted.Item.Charge() && !slices.Contains(unlocked, wanted.Item) {
		return Offer{}, fmt.Errorf("%w: %s", ErrLocked, wanted.Item)
	}
	if !slices.Contains(o, wanted) {
		return Offer{}, fmt.Errorf("%w: %d %s for %d", ErrNotOnSale, wanted.Quantity, wanted.Item, wanted.Price)
	}
	return wanted, nil
}

type Store interface {
	Offers(ctx context.Context) (Offers, error)
	Save(ctx context.Context, offers Offers) error
}
