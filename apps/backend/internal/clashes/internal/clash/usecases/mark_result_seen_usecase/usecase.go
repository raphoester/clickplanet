package mark_result_seen_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
)

func New(clashes clashtx.Runner) *UseCase {
	return &UseCase{clashes: clashes}
}

// UseCase: the player saw how its ended clash came out. Copied from mark_ready_usecase.
type UseCase struct {
	clashes clashtx.Runner
}

func (u *UseCase) Execute(ctx context.Context, account clash.AccountID, id clash.ID) error {
	return u.clashes.Change(ctx, id, func(l *clash.Clash) error { return l.SeeResult(account) }) //nolint:wrapcheck // the clash says why.
}
