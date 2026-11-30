package takes_forgotten_subscriber

import (
	"context"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/planetmessage"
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

var _ cpredis.BatchHandler[*planetv1.TakesForgotten] = Subscriber{}

// HandleBatch takes each account's forgotten events of the batch off in one write: a revert forgets thousands at once.
func (s Subscriber) HandleBatch(ctx context.Context, events []*planetv1.TakesForgotten) error {
	var told []accounts.AccountID
	forgotten := map[accounts.AccountID][]fronts.Forgotten{}
	for _, event := range events {
		account, takenOff, err := planetmessage.ForgottenOf(event)
		if err != nil {
			return err //nolint:wrapcheck // it names the event.
		}
		if _, known := forgotten[account]; !known {
			told = append(told, account)
		}
		forgotten[account] = append(forgotten[account], takenOff)
	}
	for _, account := range told {
		if err := s.record(ctx, account, forgotten[account]); err != nil {
			return err
		}
	}
	return nil
}

func (s Subscriber) record(ctx context.Context, account accounts.AccountID, forgotten []fronts.Forgotten) error {
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, record_front_usecase.In{Account: account, Change: fronts.Forgetting(forgotten...)}) //nolint:wrapcheck // the use case named it.
}
