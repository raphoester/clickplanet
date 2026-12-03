package flagtime

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var (
	ErrDelivered  = errors.New("this flag time purchase was delivered already")
	ErrAnother    = errors.New("this request bought something else")
	ErrNoPurchase = errors.New("no such flag time purchase")
)

// ID is a flag time purchase's: its debit's in the ledger, and its credit's at the flags module (coins:<id>).
type ID uuid.UUID

func (id ID) String() string { return uuid.UUID(id).String() }

var (
	bought   = uuid.MustParse("4f2b8d61-7a3c-4e9f-a015-6c8e2d4b7f93")
	refunded = uuid.MustParse("b83e1c47-2d6a-4f50-9c7e-1a5f3b8d2e64")
)

// IDOf names the purchase by its buyer and the page's request id, in a space of its own: never a bonus purchase's.
func IDOf(account wallets.AccountID, request purchases.RequestID) ID {
	name := make([]byte, 0, len(account)+len(request))
	name = append(name, account[:]...)
	name = append(name, request[:]...)
	return ID(uuid.NewSHA1(bought, name))
}

// Purchase is flag time paid in coins, from its debit to the flags module's answer: held, or refused and paid back.
type Purchase struct {
	id        ID
	account   wallets.AccountID
	offer     Offer
	boughtAt  time.Time
	delivered bool
	refunded  bool
}

type Snapshot struct {
	ID        ID
	Account   wallets.AccountID
	Offer     Offer
	BoughtAt  time.Time
	Delivered bool
	Refunded  bool
}

func (s Snapshot) Restore() Purchase {
	return Purchase{
		id: s.ID, account: s.Account, offer: s.Offer, boughtAt: s.BoughtAt, delivered: s.Delivered, refunded: s.Refunded,
	}
}

func (p Purchase) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: p.id, Account: p.account, Offer: p.offer, BoughtAt: p.boughtAt, Delivered: p.delivered, Refunded: p.refunded,
	}
}

// Bought pays the offer from the wallet: its debit is named by the purchase.
func Bought(id ID, offer Offer, wallet wallets.Wallet, at time.Time) (Purchase, wallets.Wallet, wallets.Entry, error) {
	paid, entry, err := wallet.Spent(wallets.EntryID(id), offer.Price, at)
	if err != nil {
		return Purchase{}, wallets.Wallet{}, wallets.Entry{}, err //nolint:wrapcheck // the wallet's sentinels are the caller's.
	}
	return Purchase{id: id, account: wallet.TakeSnapshot().Account, offer: offer, boughtAt: at}, paid, entry, nil
}

// Again is the purchase a request sent again names: the same offer, or ErrAnother.
func (p Purchase) Again(offer Offer) error {
	if p.offer != offer {
		return fmt.Errorf("%w: a %s", ErrAnother, p.offer.Period)
	}
	return nil
}

// Held is the purchase once the flags module holds its time for the account.
func (p Purchase) Held() (Purchase, error) {
	if p.delivered {
		return Purchase{}, ErrDelivered
	}
	p.delivered = true
	return p, nil
}

// Refused is the purchase the flags module refused for good, its price paid back.
func (p Purchase) Refused(wallet wallets.Wallet, at time.Time) (Purchase, wallets.Wallet, wallets.Entry, error) {
	if p.delivered {
		return Purchase{}, wallets.Wallet{}, wallets.Entry{}, ErrDelivered
	}
	back, entry, err := wallet.Refunded(wallets.EntryID(uuid.NewSHA1(refunded, p.id[:])), p.offer.Price, at)
	if err != nil {
		return Purchase{}, wallets.Wallet{}, wallets.Entry{}, err //nolint:wrapcheck // the wallet's sentinels are the caller's.
	}
	p.delivered, p.refunded = true, true
	return p, back, entry, nil
}

// Told is the fact of the purchase, which the coins hear to ask the flags module to hold it.
func (p Purchase) Told() *coinsv1.FlagTimeBought {
	return &coinsv1.FlagTimeBought{
		PurchaseId: p.id.String(),
		AccountId:  uuid.UUID(p.account).String(),
		Period:     p.offer.Period.Theirs(),
		BoughtAt:   timestamppb.New(p.boughtAt),
	}
}
