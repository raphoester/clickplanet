package save_rules_usecase

import (
	"context"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules"
)

type Store interface {
	Save(ctx context.Context, rules lobby.Rules) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

// UseCase replaces the numbers the lobbies play by. The next call reads them.
type UseCase struct {
	store Store
}

func (u *UseCase) Execute(ctx context.Context, in *lobbiesv1.Rules) error {
	kept, err := rules.RulesOf(in)
	if err != nil {
		return err //nolint:wrapcheck // it names every number that cannot play.
	}
	return u.store.Save(ctx, kept) //nolint:wrapcheck // the store says what it could not keep.
}
