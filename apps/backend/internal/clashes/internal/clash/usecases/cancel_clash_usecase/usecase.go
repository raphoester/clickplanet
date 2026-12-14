package cancel_clash_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func New(clashes clashtx.Runner, clock cptime.Clock) *UseCase {
	return &UseCase{clashes: clashes, clock: clock}
}

// UseCase: the operator cancels a clash. The reconciler gives its locks back; a clash over is answered as it is.
type UseCase struct {
	clashes clashtx.Runner
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, id clash.ID) (clash.Phase, error) {
	var phase clash.Phase
	err := u.clashes.Change(ctx, id, func(l *clash.Clash) error {
		if over := l.Snapshot().Phase; over.Over() {
			phase = over
			return nil
		}
		if err := l.Cancel(clash.OperatorCalled, u.clock.Now()); err != nil {
			return err //nolint:wrapcheck // the clash says why.
		}
		phase = l.Snapshot().Phase
		return nil
	})
	return phase, err //nolint:wrapcheck // the transaction says what failed.
}
