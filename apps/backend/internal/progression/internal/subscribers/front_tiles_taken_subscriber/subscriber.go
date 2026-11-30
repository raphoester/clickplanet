package front_tiles_taken_subscriber

import (
	"context"
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/usecases/record_front_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in record_front_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.BatchHandler[*planetv1.TilesTaken] = Subscriber{}

var errNoTime = errors.New("the takes have no time")

// HandleBatch records each account's takes of the batch in one write.
func (s Subscriber) HandleBatch(ctx context.Context, events []*planetv1.TilesTaken) error {
	var told []accounts.AccountID
	taken := map[accounts.AccountID][]fronts.Taken{}
	for _, event := range events {
		account, err := accounts.AccountIDOf(event.GetAccountId())
		if err != nil {
			return fmt.Errorf("the takes at %d: %w", event.GetPosition(), err)
		}
		if err := event.GetTakenAt().CheckValid(); err != nil {
			return fmt.Errorf("the takes at %d: %w: %w", event.GetPosition(), errNoTime, err)
		}
		if len(event.GetTiles()) == 0 {
			continue
		}
		if _, known := taken[account]; !known {
			told = append(told, account)
		}
		taken[account] = append(taken[account], takenOf(event))
	}
	for _, account := range told {
		if err := s.record(ctx, account, taken[account]); err != nil {
			return err
		}
	}
	return nil
}

func takenOf(event *planetv1.TilesTaken) fronts.Taken {
	from := map[fronts.Country]uint32{}
	for _, tile := range event.GetTiles() {
		from[fronts.Country(tile.GetPrevious())]++
	}
	return fronts.Taken{
		Part:  fronts.Part{Position: fronts.Position(event.GetPosition()), Index: event.GetTiles()[0].GetIndex()},
		At:    event.GetTakenAt().AsTime(),
		Takes: fronts.Takes{Flag: fronts.Country(event.GetCountry()), From: from},
	}
}

func (s Subscriber) record(ctx context.Context, account accounts.AccountID, taken []fronts.Taken) error {
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, record_front_usecase.In{Account: account, Change: fronts.Counting(taken...)}) //nolint:wrapcheck // the use case named it.
}
