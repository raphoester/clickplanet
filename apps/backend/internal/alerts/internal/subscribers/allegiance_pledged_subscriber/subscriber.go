package allegiance_pledged_subscriber

import (
	"context"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/follow_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in follow_flag_usecase.In) error
}

// follow_pledge_usecase: the account's browsers.
type Browsers interface {
	Execute(ctx context.Context, account links.AccountID, flag nations.Flag) error
}

// nations.Catalog.
type Flags interface {
	FlagOf(code string) (nations.Flag, bool)
}

func New(flags Flags, useCase UseCase, browsers Browsers) Subscriber {
	return Subscriber{flags: flags, useCase: useCase, browsers: browsers}
}

type Subscriber struct {
	flags    Flags
	useCase  UseCase
	browsers Browsers
}

var _ cpredis.Handler[*planetv1.AllegiancePledged] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *planetv1.AllegiancePledged) error {
	if event.GetTemporary() {
		return nil
	}
	account, err := links.AccountIDOf(event.GetAccountId())
	if err != nil {
		return err //nolint:wrapcheck // the rule named it.
	}
	// A flag with no role takes the user's off, and its browsers': a sold one whose name the alerts never heard.
	flag, _ := s.flags.FlagOf(event.GetCountry())

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	// The browsers first: postgres alone, while the Discord role may wait on Discord. Both take a pledge twice.
	if err := s.browsers.Execute(ctx, account, flag); err != nil {
		return err //nolint:wrapcheck // the use case named it.
	}
	return s.useCase.Execute(ctx, follow_flag_usecase.In{Account: account, Flag: flag}) //nolint:wrapcheck // the use case named it.
}
