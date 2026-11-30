package tiles_taken_by_country_subscriber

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
	Count(ctx context.Context, account accounts.AccountID, takes []takes_by_country.Take) error
}

func New(projection Projection) Subscriber {
	return Subscriber{projection: projection}
}

type Subscriber struct {
	projection Projection
}

var _ cpredis.BatchHandler[*planetv1.TilesTaken] = Subscriber{}

func (s Subscriber) HandleBatch(ctx context.Context, events []*planetv1.TilesTaken) error {
	var told []accounts.AccountID
	taken := map[accounts.AccountID][]takes_by_country.Take{}
	for _, event := range events {
		account, take, err := takes_by_country.TakeOf(event)
		if err != nil {
			return err //nolint:wrapcheck // it names the event.
		}
		if len(event.GetTiles()) == 0 {
			continue
		}
		if _, known := taken[account]; !known {
			told = append(told, account)
		}
		taken[account] = append(taken[account], take)
	}
	for _, account := range told {
		if err := s.count(ctx, account, taken[account]); err != nil {
			return err
		}
	}
	return nil
}

func (s Subscriber) count(ctx context.Context, account accounts.AccountID, taken []takes_by_country.Take) error {
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	if err := s.projection.Count(ctx, account, taken); err != nil {
		return fmt.Errorf("failed to count the account's takes by country: %w", err)
	}
	return nil
}
