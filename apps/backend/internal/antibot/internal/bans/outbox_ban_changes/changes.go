package outbox_ban_changes

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

var _ bans.Enforcer = Changes{}

func New(outbox cpatomic.Outbox) Changes {
	return Changes{outbox: outbox}
}

type Changes struct {
	outbox cpatomic.Outbox
}

func (c Changes) Enforce(ctx context.Context, caller bans.Caller, until, at time.Time) error {
	changed := &antibotv1.BanChanged{Until: timestamppb.New(until), DecidedAt: timestamppb.New(at)}
	if caller.Account != "" {
		changed.Caller = &antibotv1.BanChanged_AccountId{AccountId: caller.Account}
	} else {
		changed.Caller = &antibotv1.BanChanged_Scope{Scope: caller.Scope}
	}
	return c.outbox.Record(ctx, changed) //nolint:wrapcheck // the banner names the change.
}
