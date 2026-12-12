package offer_move_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

type In struct {
	Account moves.AccountID
	Flag    string
	At      time.Time
}

func New(store moves.Store, teller moves.Teller) *UseCase {
	return &UseCase{store: store, teller: teller}
}

type UseCase struct {
	store  moves.Store
	teller moves.Teller
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	changed, err := u.store.Offer(ctx, in.Account, in.Flag, in.At)
	if err != nil {
		return fmt.Errorf("failed to offer %s a move to %s: %w", in.Account, in.Flag, err)
	}
	if changed {
		u.teller.Changed(in.Account)
	}
	return nil
}

// FlagHeld and FlagOpened travel on separate streams. If Held arrived first, its
// prompt was invisible until the catalog learned about this flag.
func (u *UseCase) Opened(ctx context.Context, flag string) error {
	accounts, err := u.store.Offered(ctx, flag)
	if err != nil {
		return fmt.Errorf("could not read prompts for %s: %w", flag, err)
	}
	for _, account := range accounts {
		u.teller.Changed(account)
	}
	return nil
}
