package outbox_level_events

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/planetwords"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

var _ levels.Events = Events{}

func New(outbox cpatomic.Outbox) Events {
	return Events{outbox: outbox}
}

type Events struct {
	outbox cpatomic.Outbox
}

func (e Events) RecordUnlocks(ctx context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error {
	theirs, err := planetwords.BonusKinds(kinds)
	if err != nil {
		return err //nolint:wrapcheck // the sentinel names the kind.
	}
	return e.outbox.Record(ctx, &progressionv1.KindsUnlocked{ //nolint:wrapcheck // the book names the change.
		AccountId: account.String(), Kinds: theirs, DecidedAt: timestamppb.New(at),
	})
}

func (e Events) RecordRaise(ctx context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind, at time.Time) error {
	theirs, err := planetwords.BonusKinds(unlocked)
	if err != nil {
		return err //nolint:wrapcheck // the sentinel names the kind.
	}
	return e.outbox.Record(ctx, &progressionv1.LevelRaised{ //nolint:wrapcheck // the book names the change.
		AccountId: account.String(), Level: uint32(level), Unlocked: theirs, RaisedAt: timestamppb.New(at),
	})
}
