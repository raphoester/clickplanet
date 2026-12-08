package keep_tiles_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

type Offers interface {
	Pending(ctx context.Context, account moves.AccountID) (moves.Offer, int, error)
	Answer(ctx context.Context, offer moves.Offer, answer func(moves.Offer, time.Time) (moves.Offer, error)) error
}

type Allegiances interface {
	Release(ctx context.Context, account allegiances.Account) error
}

type In struct {
	Account moves.AccountID
	Flag    string
}

func New(offers Offers, allegiances Allegiances, teller moves.Teller) *UseCase {
	return &UseCase{offers: offers, allegiances: allegiances, teller: teller}
}

type UseCase struct {
	offers      Offers
	allegiances Allegiances
	teller      moves.Teller
}

// Execute keeps the tiles and the flag, and frees the account to change its flag once, with no wait.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	offer, _, err := u.offers.Pending(ctx, in.Account)
	if err != nil {
		return fmt.Errorf("%s: %w", in.Flag, err)
	}
	if !offer.Of(in.Flag) {
		return fmt.Errorf("%w: %s", moves.ErrNoOffer, in.Flag)
	}
	if err := u.allegiances.Release(ctx, allegiances.Account(in.Account.String())); err != nil {
		return fmt.Errorf("failed to free %s to change its flag: %w", in.Account, err)
	}
	if err := u.offers.Answer(ctx, offer, moves.Offer.KeptAt); err != nil {
		return fmt.Errorf("failed to keep the answer of %s: %w", in.Account, err)
	}
	u.teller.Answered(in.Account)
	return nil
}
