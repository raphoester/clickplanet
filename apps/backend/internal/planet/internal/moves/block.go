package moves

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

var ErrWaits = errors.New("the account answers its offer to move its tiles before it changes the map")

// Refusal is a write refused while the account's offer waits: the page shows it.
type Refusal struct {
	Flag string
}

func (r Refusal) Error() string { return ErrWaits.Error() + ": " + r.Flag }

func (r Refusal) Unwrap() error { return ErrWaits }

type Plays interface {
	Played(ctx context.Context, payer clicks.Payer, asked string) (string, error)
}

func NewBlock(offers Offers, plays Plays) Block {
	return Block{offers: offers, plays: plays}
}

// Block refuses every write of the map of an account whose offer waits, then asks whether it plays for the flag.
type Block struct {
	offers Offers
	plays  Plays
}

func (b Block) Played(ctx context.Context, payer clicks.Payer, asked string) (string, error) {
	if err := b.Refusal(ctx, payer); err != nil {
		return "", err
	}
	return b.plays.Played(ctx, payer, asked) //nolint:wrapcheck // the allegiances name it.
}

// Refusal is nil for a guest, which no payment made a holder, and when the offers cannot be read: nobody is stopped on
// a read that failed.
func (b Block) Refusal(ctx context.Context, payer clicks.Payer) error {
	if !payer.Linked {
		return nil
	}
	account, err := AccountIDOf(payer.Account)
	if err != nil {
		return nil //nolint:nilerr // no account, no offer.
	}
	offer, _, err := b.offers.Pending(ctx, account)
	if err != nil {
		return nil //nolint:nilerr // none waits, or none could be read.
	}
	return Refusal{Flag: offer.flag}
}
