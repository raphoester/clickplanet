package purchases

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var (
	ErrInvalidRequest = errors.New("not a purchase request id")
	ErrDelivered      = errors.New("this purchase was delivered already")
	ErrKeptTooMany    = errors.New("no keeper keeps more than was bought")
	ErrAnother        = errors.New("this request bought something else")
	ErrNotNextLevel   = errors.New("only the next storage level can be bought once the previous one is delivered")
	ErrPartialLevel   = errors.New("a storage level must be delivered in full or refunded")
)

type RequestID uuid.UUID

func RequestIDOf(value string) (RequestID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return RequestID{}, fmt.Errorf("%w: %q", ErrInvalidRequest, value)
	}
	return RequestID(id), nil
}

// ID is a purchase's: its debit's in the ledger, and the grant's at planet.
type ID uuid.UUID

func (id ID) String() string { return uuid.UUID(id).String() }

var (
	purchases = uuid.MustParse("1d3b7e52-6c0f-4f8a-b2a9-5e4c3a1f8d60")
	refunds   = uuid.MustParse("9a6c2f14-3b7d-4e05-8f1a-c2d4e6b8a031")
)

// IDOf names the purchase by its buyer and the page's request id, so a request never names another account's purchase,
// nor a grant another module names at planet.
func IDOf(account wallets.AccountID, request RequestID) ID {
	name := make([]byte, 0, len(account)+len(request))
	name = append(name, account[:]...)
	name = append(name, request[:]...)
	return ID(uuid.NewSHA1(purchases, name))
}

type Purchase struct {
	id        ID
	account   wallets.AccountID
	offer     offers.Offer
	boughtAt  time.Time
	delivered bool
	kept      uint32
	refunded  uint64
}

type Snapshot struct {
	ID        ID
	Account   wallets.AccountID
	Offer     offers.Offer
	BoughtAt  time.Time
	Delivered bool
	Kept      uint32
	Refunded  uint64
}

func (s Snapshot) Restore() Purchase {
	return Purchase{
		id: s.ID, account: s.Account, offer: s.Offer, boughtAt: s.BoughtAt, delivered: s.Delivered, kept: s.Kept,
		refunded: s.Refunded,
	}
}

func (p Purchase) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: p.id, Account: p.account, Offer: p.offer, BoughtAt: p.boughtAt, Delivered: p.delivered, Kept: p.kept,
		Refunded: p.refunded,
	}
}

// Bought pays the offer from the wallet: its debit is named by the purchase.
func Bought(id ID, offer offers.Offer, wallet wallets.Wallet, at time.Time) (Purchase, wallets.Wallet, wallets.Entry, error) {
	paid, entry, err := wallet.Spent(wallets.EntryID(id), offer.Price, at)
	if err != nil {
		return Purchase{}, wallets.Wallet{}, wallets.Entry{}, err //nolint:wrapcheck // the wallet's sentinels are the caller's.
	}
	return Purchase{id: id, account: wallet.TakeSnapshot().Account, offer: offer, boughtAt: at}, paid, entry, nil
}

// Again is the purchase a request sent again names: the same offer, or ErrAnother.
func (p Purchase) Again(offer offers.Offer) error {
	if p.offer != offer {
		return fmt.Errorf("%w: %d %s", ErrAnother, p.offer.Quantity, p.offer.Item)
	}
	return nil
}

// Delivered is the purchase once its keeper answered what it kept: what it did not keep is paid back, rounded up for the
// buyer.
func (p Purchase) Delivered(kept uint32, wallet wallets.Wallet, at time.Time) (Purchase, wallets.Wallet, []wallets.Entry, error) {
	if p.delivered {
		return Purchase{}, wallets.Wallet{}, nil, ErrDelivered
	}
	if kept > p.offer.Quantity {
		return Purchase{}, wallets.Wallet{}, nil, fmt.Errorf("%w: %d of %d", ErrKeptTooMany, kept, p.offer.Quantity)
	}
	if p.offer.Item.Capacity() && kept != 0 && kept != p.offer.Quantity {
		return Purchase{}, wallets.Wallet{}, nil, fmt.Errorf("%w: %d of %d", ErrPartialLevel, kept, p.offer.Quantity)
	}
	delivered := p
	delivered.delivered, delivered.kept = true, kept
	if kept == p.offer.Quantity {
		return delivered, wallet, nil, nil
	}
	delivered.refunded = p.offer.Price - p.offer.Price*uint64(kept)/uint64(p.offer.Quantity)
	refunded, entry, err := wallet.Refunded(wallets.EntryID(uuid.NewSHA1(refunds, p.id[:])), delivered.refunded, at)
	if err != nil {
		return Purchase{}, wallets.Wallet{}, nil, err //nolint:wrapcheck // the wallet's sentinels are the caller's.
	}
	return delivered, refunded, []wallets.Entry{entry}, nil
}

// Told is the fact of the purchase, which the coins hear to hand its item to the module that keeps it.
func (p Purchase) Told() *coinsv1.OfferBought {
	return &coinsv1.OfferBought{
		PurchaseId: p.id.String(),
		AccountId:  uuid.UUID(p.account).String(),
		Offer:      p.offer.Snapshot(),
		BoughtAt:   timestamppb.New(p.boughtAt),
	}
}
