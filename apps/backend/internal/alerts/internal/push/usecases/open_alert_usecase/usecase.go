package open_alert_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	SendOf(ctx context.Context, id push.SendID) (push.Send, error)
	SaveSends(ctx context.Context, sends ...push.Send) error
}

func New(clock cptime.Clock, store Store, transactioner cpatomic.Transactioner) *UseCase {
	return &UseCase{clock: clock, store: store, transactioner: transactioner}
}

type UseCase struct {
	clock         cptime.Clock
	store         Store
	transactioner cpatomic.Transactioner
}

// push.ErrNoSend for a send never kept. A second tap keeps the first.
func (u *UseCase) Execute(ctx context.Context, id push.SendID) error {
	now := u.clock.Now()
	return u.transactioner.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		send, err := u.store.SendOf(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read the send: %w", err)
		}
		if !send.Open(now) {
			return nil
		}
		if err := u.store.SaveSends(ctx, send); err != nil {
			return fmt.Errorf("failed to keep the tap: %w", err)
		}
		return nil
	})
}
