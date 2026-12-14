package leave_clash_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(clashes clashtx.Runner, clock cptime.Clock) *UseCase {
	return &UseCase{clashes: clashes, clock: clock}
}

// UseCase: the player leaves an open clash. The organiser leaving cancels it.
type UseCase struct {
	clashes clashtx.Runner
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, account clash.AccountID, id clash.ID) error {
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Leave(account, u.clock.Now()) }) //nolint:wrapcheck // the clash says why.
}
