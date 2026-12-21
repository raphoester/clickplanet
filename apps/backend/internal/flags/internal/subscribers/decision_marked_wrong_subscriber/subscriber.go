package decision_marked_wrong_subscriber

import (
	"context"
	"errors"
	"fmt"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/usecases/reopen_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/approve_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Subscriber struct {
	Tx         cpatomic.Transactioner
	Judgements reopen_submission_usecase.Judgements
	Reopen     *reopen_submission_usecase.UseCase
	Approve    *approve_submission_usecase.UseCase
}

func (s Subscriber) Handle(ctx context.Context, event *v1.DecisionMarkedWrong) error {
	if event.GetTaskName() != judgements.Task || event.GetDecisionId() == "" {
		return nil
	}
	id, err := submissions.ParseSubmissionID(event.GetSubject())
	if err != nil {
		return nil
	}
	var approved submissions.Snapshot
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		j, err := s.Judgements.Judgement(ctx, id)
		if err != nil {
			return fmt.Errorf("read judgement: %w", err)
		}
		if !j.Rejected() || j.TakeSnapshot().DecisionID != judgements.DecisionID(event.GetDecisionId()) {
			return nil
		}
		if _, err := s.Reopen.Execute(ctx, reopen_submission_usecase.In{Submission: id.String()}); err != nil {
			return fmt.Errorf("reopen rejection: %w", err)
		}
		if approved, err = s.Approve.Execute(ctx, approve_submission_usecase.In{Submission: id.String(), ReversedRejection: true}); err != nil {
			return fmt.Errorf("approve appeal: %w", err)
		}
		return nil
	})
	switch {
	case err == nil:
		if approved.State == submissions.Approved {
			s.Approve.DropPrivatePicture(ctx, id)
		}
		return nil
	case errors.Is(err, judgements.ErrUnjudged), errors.Is(err, submissions.ErrUnknownSubmission),
		errors.Is(err, submissions.ErrNotRejected), errors.Is(err, appeals.ErrAskedAlready),
		errors.Is(err, submissions.ErrPictureGone), errors.Is(err, catalog.ErrNameTaken):
		return nil
	}
	return fmt.Errorf("reverse rejection: %w", err)
}
