package offer_move_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

type Offers interface {
	Pending(ctx context.Context, account moves.AccountID) (moves.Offer, int, error)
}

type In struct {
	Account moves.AccountID
	Flag    string
	At      time.Time
}

func New(store moves.Store, offers Offers, teller moves.Teller) *UseCase {
	return &UseCase{store: store, offers: offers, teller: teller}
}

type UseCase struct {
	store  moves.Store
	offers Offers
	teller moves.Teller
}

// Execute offers the account a move to the flag it now holds, once per flag, and tells its pages when the offer is the
// one it must answer now.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	if err := u.store.Change(ctx, in.Account, in.Flag, func(offer moves.Offer) (moves.Offer, error) {
		return offer.Offered(in.Account, in.Flag, in.At), nil
	}); err != nil {
		return fmt.Errorf("failed to offer %s a move to %s: %w", in.Account, in.Flag, err)
	}
	pending, tiles, err := u.offers.Pending(ctx, in.Account)
	switch {
	case errors.Is(err, moves.ErrNoOffer):
		return nil
	case err != nil:
		return fmt.Errorf("failed to read the offer %s waits on: %w", in.Account, err)
	case pending.Of(in.Flag):
		u.teller.Offered(in.Account, in.Flag, tiles)
	}
	return nil
}
