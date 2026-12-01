package move_tiles_usecase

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

type Mover interface {
	Move(ctx context.Context, account moves.AccountID, flag string) (int, error)
}

type Allegiances interface {
	Move(ctx context.Context, account allegiances.Account, flag string) error
}

type In struct {
	Account moves.AccountID
	Flag    string
}

func New(offers Offers, mover Mover, allegiances Allegiances, teller moves.Teller) *UseCase {
	return &UseCase{offers: offers, mover: mover, allegiances: allegiances, teller: teller}
}

type UseCase struct {
	offers      Offers
	mover       Mover
	allegiances Allegiances
	teller      moves.Teller
}

// Execute moves every tile the account holds to the flag of its offer, on a context its caller cannot cut: a move cut
// in half would leave the offer waiting with half the tiles moved. Answers the tiles moved.
func (u *UseCase) Execute(ctx context.Context, in In) (int, error) {
	offer, _, err := u.offers.Pending(ctx, in.Account)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", in.Flag, err)
	}
	if !offer.Of(in.Flag) {
		return 0, fmt.Errorf("%w: %s", moves.ErrNoOffer, in.Flag)
	}
	ctx = context.WithoutCancel(ctx)
	moved, err := u.mover.Move(ctx, in.Account, in.Flag)
	if err != nil {
		return moved, fmt.Errorf("failed to move the tiles of %s to %s: %w", in.Account, in.Flag, err)
	}
	if err := u.allegiances.Move(ctx, allegiances.Account(in.Account.String()), in.Flag); err != nil {
		return moved, fmt.Errorf("failed to switch %s to %s: %w", in.Account, in.Flag, err)
	}
	if err := u.offers.Answer(ctx, offer, moves.Offer.MovedAt); err != nil {
		return moved, fmt.Errorf("failed to keep the move of %s: %w", in.Account, err)
	}
	u.teller.Answered(in.Account)
	return moved, nil
}
