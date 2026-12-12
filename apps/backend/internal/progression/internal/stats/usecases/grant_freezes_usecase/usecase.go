package grant_freezes_usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
)

type Stats interface {
	Stats(ctx context.Context, account accounts.AccountID) (stats.Stats, error)
}

type Recorder interface {
	Execute(ctx context.Context, in record_stats_usecase.In) error
}

type PaidGrants interface {
	DecideFreeze(ctx context.Context, id stats.FreezeGrantID, give func(context.Context) error) error
	Record(ctx context.Context, account accounts.AccountID, change func(stats.Stats) stats.Stats) error
}

type Executor interface {
	Execute(ctx context.Context, in In) (Granted, error)
}

type In struct {
	Account accounts.AccountID
	Grant   stats.FreezeGrant
	DryRun  bool
}

type Granted struct {
	Before stats.Stats
	After  stats.Stats
}

type UseCase struct {
	stats  Stats
	record Recorder
	rules  func() stats.FreezeRules
	paid   PaidGrants
}

var _ Executor = (*UseCase)(nil)

func New(stats Stats, record Recorder, rules func() stats.FreezeRules) *UseCase {
	return &UseCase{stats: stats, record: record, rules: rules}
}

func (u *UseCase) WithPaidGrants(grants PaidGrants) *UseCase {
	u.paid = grants
	return u
}

// Execute asks the rule again under the stats' lock: the stats read back hold the grant, or another one filled them first.
func (u *UseCase) Execute(ctx context.Context, in In) (Granted, error) {
	if in.DryRun || !strings.HasPrefix(string(in.Grant.ID), string(stats.FromShekels)+":") {
		return u.grant(ctx, in, u.record.Execute)
	}
	if u.paid == nil {
		return Granted{}, errors.New("paid freeze decisions are unavailable")
	}
	// A refused purchase gets its balance back. Keep that decision even if a freeze is
	// used before a delayed retry. Paid inventory alone never triggers level or title checks.
	var granted Granted
	err := u.paid.DecideFreeze(ctx, in.Grant.ID, func(ctx context.Context) error {
		var err error
		granted, err = u.grant(ctx, in, u.recordPaid)
		return err
	})
	if err != nil {
		return granted, fmt.Errorf("grant a paid freeze: %w", err)
	}
	return granted, nil
}

func (u *UseCase) recordPaid(ctx context.Context, change record_stats_usecase.In) error {
	return u.paid.Record(ctx, change.Account, change.Change) //nolint:wrapcheck // wrapped in grant.
}

func (u *UseCase) grant(ctx context.Context, in In, record func(context.Context, record_stats_usecase.In) error) (Granted, error) {
	before, err := u.stats.Stats(ctx, in.Account)
	if err != nil {
		return Granted{}, fmt.Errorf("failed to read the account's stats: %w", err)
	}
	rules := u.rules()
	after, err := before.WithFreezesGranted(in.Grant, rules)
	if err != nil {
		return Granted{Before: before}, fmt.Errorf("refused to grant %d freezes: %w", in.Grant.Freezes, err)
	}
	if in.DryRun {
		return Granted{Before: before, After: after}, nil
	}

	if err := record(ctx, record_stats_usecase.In{
		Account: in.Account, Change: stats.FreezesGranted(in.Grant, rules),
	}); err != nil {
		return Granted{Before: before}, fmt.Errorf("failed to record the freezes granted: %w", err)
	}
	after, err = u.stats.Stats(ctx, in.Account)
	if err != nil {
		return Granted{Before: before}, fmt.Errorf("failed to read the account's stats back: %w", err)
	}
	if !after.Granted(in.Grant.ID) {
		_, err := after.WithFreezesGranted(in.Grant, rules)
		return Granted{Before: before}, fmt.Errorf("refused to grant under the stats' lock: %w", cmp.Or(err, stats.ErrFreezesFull))
	}
	return Granted{Before: before, After: after}, nil
}
