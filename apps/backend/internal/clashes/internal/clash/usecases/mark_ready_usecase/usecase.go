package mark_ready_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

func New(clashes clashtx.Runner) *UseCase {
	return &UseCase{clashes: clashes}
}

// UseCase: the player is ready for the clash as it is.
type UseCase struct {
	clashes clashtx.Runner
}

func (u *UseCase) Execute(ctx context.Context, account clash.AccountID, id clash.ID) error {
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.MarkReady(account) }) //nolint:wrapcheck // the clash says why.
}
