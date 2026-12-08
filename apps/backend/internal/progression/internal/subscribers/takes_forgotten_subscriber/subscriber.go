package takes_forgotten_subscriber

import (
	"context"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Projection interface {
	TakeOff(ctx context.Context, account accounts.AccountID, forgotten []takes_by_country.Forgotten) error
}

func New(projection Projection) Subscriber {
	return Subscriber{projection: projection}
}

type Subscriber struct {
	projection Projection
}

var _ cpredis.BatchHandler[*planetv1.TakesForgotten] = Subscriber{}

// HandleBatch takes each account's forgotten events of the batch off in one write: a revert forgets thousands at once.
func (s Subscriber) HandleBatch(ctx context.Context, events []*planetv1.TakesForgotten) error {
	var told []accounts.AccountID
	forgotten := map[accounts.AccountID][]takes_by_country.Forgotten{}
	for _, event := range events {
		account, takenOff, err := takes_by_country.ForgottenOf(event)
		if err != nil {
			return err //nolint:wrapcheck // it names the event.
		}
		if _, known := forgotten[account]; !known {
			told = append(told, account)
		}
		forgotten[account] = append(forgotten[account], takenOff)
	}
	for _, account := range told {
		if err := s.takeOff(ctx, account, forgotten[account]); err != nil {
			return err
		}
	}
	return nil
}

func (s Subscriber) takeOff(ctx context.Context, account accounts.AccountID, forgotten []takes_by_country.Forgotten) error {
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	if err := s.projection.TakeOff(ctx, account, forgotten); err != nil {
		return fmt.Errorf("failed to take the account's forgotten takes off: %w", err)
	}
	return nil
}
