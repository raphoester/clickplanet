package change_clash_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

type Rules interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

func New(clashes clashtx.Runner, rules Rules) *UseCase {
	return &UseCase{clashes: clashes, rules: rules}
}

type UseCase struct {
	clashes clashtx.Runner
	rules   Rules
}

func (u *UseCase) Execute(ctx context.Context, by clash.AccountID, id clash.ID, game clash.Game, teamSize uint32) error {
	rules, err := u.rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Change(by, game, teamSize, rules) }) //nolint:wrapcheck // the clash says why.
}
