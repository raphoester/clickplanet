package keep_tiles_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type In struct {
	Account moves.AccountID
	Flag    string
}

func New(store moves.Store, clock cptime.Clock, teller moves.Teller) *UseCase {
	return &UseCase{store: store, clock: clock, teller: teller}
}

type UseCase struct {
	store  moves.Store
	clock  cptime.Clock
	teller moves.Teller
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	if err := u.store.Dismiss(ctx, in.Account, in.Flag, u.clock.Now()); err != nil {
		return fmt.Errorf("failed to dismiss the offer for %s: %w", in.Flag, err)
	}
	u.teller.Changed(in.Account)
	return nil
}
