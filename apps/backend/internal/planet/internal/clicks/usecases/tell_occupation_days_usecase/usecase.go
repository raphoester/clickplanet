package tell_occupation_days_usecase

import (
	"context"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type UseCase struct {
	outbox cpatomic.Outbox
}

func New(outbox cpatomic.Outbox) *UseCase {
	return &UseCase{outbox: outbox}
}

// Execute runs inside the flush's transaction.
func (u *UseCase) Execute(ctx context.Context, days []clicks.DayPlayed) error {
	events := make([]proto.Message, 0, len(days))
	for _, day := range days {
		events = append(events, &planetv1.VoidPlayed{AccountId: day.Account.String(), PlayedAt: timestamppb.New(day.At)})
	}
	return u.outbox.Record(ctx, events...) //nolint:wrapcheck // the outbox names the event.
}
