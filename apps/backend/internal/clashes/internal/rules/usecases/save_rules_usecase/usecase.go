package save_rules_usecase

import (
	"context"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules"
)

type Store interface {
	Save(ctx context.Context, rules clash.Rules) error
}

func New(store Store) *UseCase {
	return &UseCase{store: store}
}

// UseCase replaces the numbers the clashes play by. The next call reads them.
type UseCase struct {
	store Store
}

func (u *UseCase) Execute(ctx context.Context, in *clashesv1.Rules) error {
	kept, err := rules.RulesOf(in)
	if err != nil {
		return err //nolint:wrapcheck // it names every number that cannot play.
	}
	return u.store.Save(ctx, kept) //nolint:wrapcheck // the store says what it could not keep.
}
