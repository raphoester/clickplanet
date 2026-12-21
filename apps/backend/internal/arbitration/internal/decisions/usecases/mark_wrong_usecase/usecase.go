package mark_wrong_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type UseCase struct {
	tx     cpatomic.Transactioner
	store  decisions.Storage
	outbox cpatomic.Outbox
	clock  cptime.Clock
}

func New(tx cpatomic.Transactioner, store decisions.Storage, outbox cpatomic.Outbox, clock cptime.Clock) *UseCase {
	return &UseCase{tx: tx, store: store, outbox: outbox, clock: clock}
}

func (u *UseCase) Execute(ctx context.Context, id decisions.DecisionID, note string, learn bool) (decisions.Snapshot, error) {
	var result decisions.Snapshot
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		decision, err := u.store.Decision(ctx, id)
		if err != nil {
			return fmt.Errorf("read decision: %w", err)
		}
		marked, event, err := decision.MarkedWrong(note, learn, u.clock.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return fmt.Errorf("mark decision: %w", err)
		}
		result = marked.TakeSnapshot()
		if event == nil {
			return nil
		}
		if err := u.store.Save(ctx, marked); err != nil {
			return fmt.Errorf("save mark: %w", err)
		}
		if err := u.outbox.Record(ctx, event); err != nil {
			return fmt.Errorf("record mark: %w", err)
		}
		return nil
	})
	if err != nil {
		return decisions.Snapshot{}, fmt.Errorf("mark decision wrong: %w", err)
	}
	return result, nil
}
