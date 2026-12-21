package reverse_judgement_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes/usecases/unmute_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type History interface {
	ActionsOn(ctx context.Context, account messages.AccountID, since time.Time) ([]moderation.Snapshot, error)
}

type Store interface {
	Account(ctx context.Context, id moderation.DecisionID) (messages.AccountID, error)
	CorrectSteps(ctx context.Context, steps map[moderation.DecisionID]int) error
	OfReport(ctx context.Context, report judgements.ReportID) (judgements.Judgement, error)
	MuteTarget(ctx context.Context, id mutes.MuteID) (messages.AccountID, mutes.Kind, error)
	Restore(ctx context.Context, report judgements.ReportID, id moderation.DecisionID) error
}

type UseCase struct {
	History History
	Tx      cpatomic.Transactioner
	Store   Store
	Unmute  unmute_usecase.Executor
}

func (u UseCase) Reverse(ctx context.Context, report judgements.ReportID, id moderation.DecisionID) error {
	err := u.Tx.InTx(ctx, func(ctx context.Context) error {
		j, err := u.Store.OfReport(ctx, report)
		if errors.Is(err, judgements.ErrNotJudged) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read judgement: %w", err)
		}
		s := j.TakeSnapshot()
		if s.DecisionID != id || s.Verdict == judgements.Dismissed || s.Reversed {
			return nil
		}
		if s.MuteID != (mutes.MuteID{}) {
			account, kind, err := u.Store.MuteTarget(ctx, s.MuteID)
			if err != nil && !errors.Is(err, mutes.ErrNotMuted) {
				return fmt.Errorf("read mute: %w", err)
			}
			if err == nil {
				_, err = u.Unmute.Execute(ctx, unmute_usecase.In{Only: s.MuteID, Account: account, Kind: kind, By: judgements.By, Reason: "wrong decision"})
				if err != nil && !errors.Is(err, mutes.ErrNotMuted) {
					return fmt.Errorf("lift mute: %w", err)
				}
			}
		}
		if err := u.Store.Restore(ctx, report, id); err != nil {
			return fmt.Errorf("restore messages and history: %w", err)
		}
		account, err := u.Store.Account(ctx, id)
		if err != nil {
			return fmt.Errorf("find affected account: %w", err)
		}
		if account == messages.NoAccount {
			return nil
		}
		history, err := u.History.ActionsOn(ctx, account, s.At.Add(-judgements.SlateWindow))
		if err != nil {
			return fmt.Errorf("read remaining offences: %w", err)
		}
		if err := u.Store.CorrectSteps(ctx, judgements.Recount(history, s.At)); err != nil {
			return fmt.Errorf("recount offences: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reverse: %w", err)
	}
	return nil
}
