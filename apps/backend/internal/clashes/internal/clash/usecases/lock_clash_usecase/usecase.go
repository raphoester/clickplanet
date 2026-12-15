package lock_clash_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

func New(clashes clashtx.Runner) *UseCase {
	return &UseCase{clashes: clashes}
}

type UseCase struct {
	clashes clashtx.Runner
}

func (u *UseCase) Execute(ctx context.Context, by clash.AccountID, id clash.ID) error {
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.Lock(by) }) //nolint:wrapcheck // the clash says why.
}
