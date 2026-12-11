package forget_reverts_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
)

type Store interface {
	Forget(ctx context.Context, account reverts.AccountID) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

// UseCase takes a deleted account off the reverts: the player reverted, and the operator who asked one.
type UseCase struct {
	store Store
}

func (u *UseCase) Execute(ctx context.Context, account reverts.AccountID) error {
	return u.store.Forget(ctx, account) //nolint:wrapcheck // the store names what failed.
}
