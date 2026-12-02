package record_fact_usecase

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/donemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Briefing interface {
	Of(ctx context.Context, account missions.AccountID, at time.Time) (missions.Slate, error)
}

type Slates interface {
	ChangeSlate(ctx context.Context, account missions.AccountID, since time.Time, change func(missions.Slate) missions.Slate) error
}

type Done interface {
	DoneBy(ctx context.Context, account missions.AccountID) (missions.Done, error)
}

type Payroll interface {
	Pay(ctx context.Context, account missions.AccountID, at time.Time) error
}

type Streams interface {
	Publish(account missions.AccountID)
}

type In struct {
	Account missions.AccountID
	At      time.Time
	Fact    missions.Fact
}

func New(
	briefing Briefing, slates Slates, done Done, rules func() missions.Rules, transactioner cpatomic.Transactioner,
	outbox cpatomic.Outbox, payroll Payroll, streams Streams,
) *UseCase {
	return &UseCase{
		briefing: briefing, slates: slates, done: done, rules: rules, transactioner: transactioner, outbox: outbox,
		payroll: payroll, streams: streams,
	}
}

type UseCase struct {
	briefing      Briefing
	slates        Slates
	done          Done
	rules         func() missions.Rules
	transactioner cpatomic.Transactioner
	outbox        cpatomic.Outbox
	payroll       Payroll
	streams       Streams
}

// Execute counts each fact on the missions its account had open then: one transaction per account, however many
// facts, so an enclose of a continent is one write. Each account's streams wake once, after.
func (u *UseCase) Execute(ctx context.Context, facts ...In) error {
	var accounts []missions.AccountID
	byAccount := map[missions.AccountID][]In{}
	for _, in := range facts {
		if !slices.Contains(accounts, in.Account) {
			accounts = append(accounts, in.Account)
		}
		byAccount[in.Account] = append(byAccount[in.Account], in)
	}

	for _, account := range accounts {
		if err := u.record(ctx, account, byAccount[account]); err != nil {
			return err
		}
	}
	for _, account := range accounts {
		u.streams.Publish(account)
	}
	return nil
}

func (u *UseCase) record(ctx context.Context, account missions.AccountID, facts []In) error {
	last := facts[0].At
	for _, in := range facts {
		if in.At.After(last) {
			last = in.At
		}
	}
	if _, err := u.briefing.Of(ctx, account, last); err != nil {
		return fmt.Errorf("failed to read the account's missions: %w", err)
	}

	rules := u.rules()
	return u.transactioner.InTx(ctx, func(ctx context.Context) error {
		finished := false
		if err := u.slates.ChangeSlate(ctx, account, missions.Since(last), func(slate missions.Slate) missions.Slate {
			next := slate
			for _, in := range facts {
				next = next.WithFact(in.Fact, in.At, rules)
			}
			_, dueBefore := slate.WithPayments()
			_, dueAfter := next.WithPayments()
			finished = len(dueAfter) > len(dueBefore)
			return next
		}); err != nil {
			return fmt.Errorf("failed to count the facts on the account's missions: %w", err)
		}
		if !finished {
			return nil
		}
		if err := u.tellDone(ctx, account); err != nil {
			return err
		}
		return u.payroll.Pay(ctx, account, last) //nolint:wrapcheck // the payroll named it.
	})
}

// What the account has done in all, these included, told whether or not it is signed in: paying is the payroll's
// business, and what a mission done is worth the listener's.
func (u *UseCase) tellDone(ctx context.Context, account missions.AccountID) error {
	done, err := u.done.DoneBy(ctx, account)
	if err != nil {
		return fmt.Errorf("failed to count the account's missions done: %w", err)
	}
	if err := u.outbox.Record(ctx, donemessage.Of(account, done)); err != nil {
		return fmt.Errorf("failed to record the missions done: %w", err)
	}
	return nil
}
