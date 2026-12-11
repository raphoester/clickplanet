package ban_changed_subscriber

import (
	"context"
	"errors"
	"time"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Enforcer interface {
	Enforce(ctx context.Context, caller bans.Caller, until, at time.Time) error
}

func New(enforcer Enforcer) Subscriber {
	return Subscriber{enforcer: enforcer}
}

type Subscriber struct {
	enforcer Enforcer
}

var _ cpredis.Handler[*antibotv1.BanChanged] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, fact *antibotv1.BanChanged) error {
	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err := s.enforcer.Enforce(ctx, bans.Caller{Scope: fact.GetScope(), Account: fact.GetAccountId()},
		fact.GetUntil().AsTime(), fact.GetDecidedAt().AsTime())
	if errors.Is(err, bans.ErrRefused) {
		return nil
	}
	return err //nolint:wrapcheck // the adapter named it.
}
