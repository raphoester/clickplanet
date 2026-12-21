package reverse_approval_usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/close_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/reject_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const note = "We approved this flag by mistake. After review, it does not meet the flag submission rules."

type Stores struct {
	Submissions submissions.Store
	Flags       close_flag_usecase.Flags
	Grants      grants.Store
}

type UseCase struct {
	Credits  *grant_credit_usecase.UseCase
	TakeBack *take_back_time_usecase.UseCase
	Tx       cpatomic.Transactioner
	Clock    cptime.Clock
	Stores   Stores
	Reject   *reject_submission_usecase.UseCase
	Close    *close_flag_usecase.UseCase
	Outbox   cpatomic.Outbox
}

func (u UseCase) Execute(ctx context.Context, id submissions.SubmissionID) error {
	if err := u.Tx.InTx(ctx, func(ctx context.Context) error {
		submission, err := u.Stores.Submissions.Submission(ctx, id)
		if err != nil {
			return fmt.Errorf("read submission: %w", err)
		}
		switch submission.TakeSnapshot().State {
		case submissions.Approved:
			held, err := u.Stores.Grants.Held(ctx, id)
			if err != nil {
				return fmt.Errorf("check held payments: %w", err)
			}
			ids, err := u.cancelHeld(ctx, held)
			if err != nil {
				return err
			}
			_, err = u.Reject.Execute(ctx, reject_submission_usecase.In{
				Submission: id.String(), WithdrawApproval: true, HeldGrantIDs: ids, Reason: submissions.Other, Note: note,
			})
			if err != nil {
				return fmt.Errorf("reject approval: %w", err)
			}
		case submissions.Opened:
			return u.close(ctx, submission)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("withdraw approval of %s: %w", id, err)
	}
	return nil
}

func (u UseCase) close(ctx context.Context, submission submissions.Submission) error {
	id, _ := submission.OpenedFlag()
	flag, err := u.Stores.Flags.Flag(ctx, id)
	if err != nil {
		return fmt.Errorf("read opened flag: %w", err)
	}
	if !submission.OriginalOpening(flag, u.Clock.Now()) {
		return nil
	}
	paid, err := u.Stores.Grants.Outstanding(ctx, id)
	if err != nil {
		return fmt.Errorf("check flag payments: %w", err)
	}
	held, err := u.Stores.Grants.Held(ctx, submission.TakeSnapshot().ID)
	if err != nil {
		return fmt.Errorf("check held payments: %w", err)
	}
	if len(paid) == 0 && len(held) == 0 {
		return nil
	}
	removed, err := u.Close.Execute(ctx, close_flag_usecase.In{Flag: id.String(), Note: note})
	if err != nil {
		return fmt.Errorf("close flag: %w", err)
	}
	withdrawn := &flagsv1.FlagApprovalWithdrawn{
		SubmissionId: submission.TakeSnapshot().ID.String(), Flag: id.String(), WithdrawnAt: timestamppb.New(removed.DecidedAt),
	}
	for _, grant := range paid {
		if credit, ok := credits.SpentCredit(grant); ok {
			if err := u.Credits.Replace(ctx, credit); err != nil {
				return fmt.Errorf("return credit: %w", err)
			}
			continue
		}
		withdrawn.GrantIds = append(withdrawn.GrantIds, grant.String())
	}
	ids, err := u.cancelHeld(ctx, held)
	if err != nil {
		return err
	}
	withdrawn.GrantIds = append(withdrawn.GrantIds, ids...)
	if err := u.Outbox.Record(ctx, withdrawn); err != nil {
		return fmt.Errorf("record withdrawn approval: %w", err)
	}
	return nil
}

func (u UseCase) cancelHeld(ctx context.Context, held []grants.Grant) ([]string, error) {
	var ids []string
	for _, pending := range held {
		if pending.TakenBackAlready() {
			continue
		}
		grant := pending.TakeSnapshot().ID
		if err := u.TakeBack.Execute(ctx, grant); err != nil {
			return nil, fmt.Errorf("cancel pending time: %w", err)
		}
		ids = append(ids, grant.String())
	}
	return ids, nil
}
