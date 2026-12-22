package record_void_strikes_usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type Store interface {
	CountVoidStrikes(ctx context.Context, strikes clicks.VoidStrikes) (map[cpsession.AccountID]uint64, error)
}

type UseCase struct {
	store  Store
	outbox cpatomic.Outbox
}

func New(store Store, outbox cpatomic.Outbox) *UseCase {
	return &UseCase{store: store, outbox: outbox}
}

// Execute runs inside the world checkpoint's transaction.
func (u *UseCase) Execute(ctx context.Context, strikes clicks.VoidStrikes) error {
	totals, err := u.store.CountVoidStrikes(ctx, strikes)
	if err != nil {
		return fmt.Errorf("update Void strike totals: %w", err)
	}
	events := make([]proto.Message, 0, len(totals))
	for account, total := range totals {
		events = append(events, &planetv1.VoidStruck{AccountId: account.String(), StrikesInAll: total})
	}
	return u.outbox.Record(ctx, events...) //nolint:wrapcheck // the outbox names the event.
}
