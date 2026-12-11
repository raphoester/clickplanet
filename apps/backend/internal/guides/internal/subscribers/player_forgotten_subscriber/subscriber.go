package player_forgotten_subscriber

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Projection interface {
	Forget(ctx context.Context, account marks.AccountID) error
}

func New(projection Projection) Subscriber {
	return Subscriber{projection: projection}
}

type Subscriber struct {
	projection Projection
}

var _ cpredis.Handler[*playerv1.PlayerForgotten] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *playerv1.PlayerForgotten) error {
	account, err := uuid.Parse(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("failed to read the forgotten account: %w", err)
	}
	return s.projection.Forget(ctx, marks.AccountID(account)) //nolint:wrapcheck // the projection named it.
}
