package kick_player_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

func New(clashes clashtx.Runner) *UseCase {
	return &UseCase{clashes: clashes}
}

// UseCase: the organiser sends a player out of its clash for good.
type UseCase struct {
	clashes clashtx.Runner
}

func (u *UseCase) Execute(ctx context.Context, by clash.AccountID, id clash.ID, account clash.AccountID) error {
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Kick(by, account) }) //nolint:wrapcheck // the clash says why.
}
