package clash_opened_subscriber

import (
	"context"
	"errors"
	"fmt"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in announce_clash_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*clashesv1.ClashOpened] = Subscriber{}

var (
	errNoClash   = errors.New("the clash has no id")
	errNoAccount = errors.New("the clash names no organiser")
	errNoTime    = errors.New("the clash has no time")
)

func (s Subscriber) Handle(ctx context.Context, event *clashesv1.ClashOpened) error {
	if event.GetTest() {
		return nil
	}
	if event.GetClashId() == "" {
		return errNoClash
	}
	organiser := lines.AccountIDOf(event.GetOrganiserAccountId())
	if organiser == lines.NoAccount {
		return fmt.Errorf("%w: %q", errNoAccount, event.GetOrganiserAccountId())
	}
	if err := event.GetCreatedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, announce_clash_usecase.In{ //nolint:wrapcheck // the use case named it.
		Clash: event.GetClashId(), Organiser: organiser, Country: event.GetCountryId(), Board: event.GetBoard(),
		Province: event.GetProvinceId(), Count: event.GetCount(), At: event.GetCreatedAt().AsTime(),
	})
}
