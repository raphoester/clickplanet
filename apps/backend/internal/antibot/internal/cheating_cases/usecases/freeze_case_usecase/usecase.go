package freeze_case_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Cases interface {
	Frozen(ctx context.Context, report cheating_cases.ReportID) (bool, error)
	FrozenAtReportSince(ctx context.Context, since time.Time) (int, error)
	Keep(ctx context.Context, frozen cheating_cases.Case) error
}

// Ledger is planet's memory of the account's ring.
type Ledger interface {
	SharedScopeTakes(ctx context.Context, account cheating_cases.AccountID) (cheating_cases.Ledger, error)
}

// Accounts says when each account was made: one it does not know is left out.
type Accounts interface {
	MadeAt(ctx context.Context, accounts []cheating_cases.AccountID) (map[cheating_cases.AccountID]time.Time, error)
}

type In struct {
	Report  cheating_cases.Report
	Capture cheating_cases.Capture
	DryRun  bool
}

type Outcome string

const (
	Frozen        Outcome = "frozen"
	AlreadyFrozen Outcome = "already frozen"
	WouldFreeze   Outcome = "would freeze"
	OverCap       Outcome = "over the hourly cap"
	TooLate       Outcome = "too late, the backfill's"
)

type Out struct {
	Outcome  Outcome
	Accounts int
	Takes    int
}

type Executor interface {
	Execute(ctx context.Context, in In) (Out, error)
}

func New(cases Cases, ledger Ledger, accounts Accounts, config cheating_cases.Config, clock cptime.Clock) *UseCase {
	return &UseCase{cases: cases, ledger: ledger, accounts: accounts, config: config, clock: clock}
}

type UseCase struct {
	cases    Cases
	ledger   Ledger
	accounts Accounts
	config   cheating_cases.Config
	clock    cptime.Clock
}

var _ Executor = (*UseCase)(nil)

// The cap counts the captures at report time alone: the operator's backfill is bounded by what it is given.
func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	frozen, err := u.cases.Frozen(ctx, in.Report.ID)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the store named it.
	}
	if frozen {
		return Out{Outcome: AlreadyFrozen}, nil
	}

	now := u.clock.Now()
	if in.Capture == cheating_cases.AtReport {
		if cheating_cases.Late(in.Report, now) {
			return Out{Outcome: TooLate}, nil
		}
		captured, err := u.cases.FrozenAtReportSince(ctx, now.Add(-time.Hour))
		if err != nil {
			return Out{}, err //nolint:wrapcheck // the store named it.
		}
		if u.config.Full(captured) {
			return Out{Outcome: OverCap}, nil
		}
	}

	ledger, err := u.ledger.SharedScopeTakes(ctx, in.Report.Reported)
	if err != nil {
		return Out{}, fmt.Errorf("failed to read the ring's takes: %w", err)
	}
	made, err := u.accounts.MadeAt(ctx, ringOf(in.Report.Reported, ledger))
	if err != nil {
		return Out{}, fmt.Errorf("failed to read when the ring's accounts were made: %w", err)
	}
	frozenCase := cheating_cases.Freeze(in.Report, ledger, made, in.Capture, now)
	out := Out{Outcome: Frozen, Accounts: len(frozenCase.Accounts), Takes: frozenCase.Takes()}
	if in.DryRun {
		out.Outcome = WouldFreeze
		return out, nil
	}

	if err := u.cases.Keep(ctx, frozenCase); err != nil {
		return Out{}, err //nolint:wrapcheck // the store named it.
	}
	return out, nil
}

func ringOf(reported cheating_cases.AccountID, ledger cheating_cases.Ledger) []cheating_cases.AccountID {
	seen := cpcolls.NewSet(reported)
	ring := []cheating_cases.AccountID{reported}
	for _, take := range ledger.Takes {
		if !seen.Contains(take.Account) {
			seen.Add(take.Account)
			ring = append(ring, take.Account)
		}
	}
	return ring
}
