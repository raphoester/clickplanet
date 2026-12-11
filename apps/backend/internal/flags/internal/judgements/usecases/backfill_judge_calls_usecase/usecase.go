package backfill_judge_calls_usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/claude_flag_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
)

type Judged interface {
	Judgements(ctx context.Context) ([]judgements.Judgement, error)
}

type Cases interface {
	Past(ctx context.Context, id submissions.SubmissionID) (judgements.Case, error)
}

type Arbitration interface {
	RecordPast(
		ctx context.Context, req *connect.Request[arbitrationv1.RecordPastRequest],
	) (*connect.Response[arbitrationv1.RecordPastResponse], error)
}

type Out struct {
	Judged         int
	Recorded       int
	RecordedBefore int
	Skipped        int
}

func New(judged Judged, cases Cases, arbitration Arbitration) *UseCase {
	return &UseCase{judged: judged, cases: cases, arbitration: arbitration}
}

type UseCase struct {
	judged      Judged
	cases       Cases
	arbitration Arbitration
}

type kept struct {
	Verdict string `json:"verdict"`
	Why     string `json:"why"`
}

// Execute records in arbitration each submission judged, as the judge would see it now, with what the judgement kept.
func (u *UseCase) Execute(ctx context.Context, dryRun bool) (Out, error) {
	judged, err := u.judged.Judgements(ctx)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the store names it.
	}
	out := Out{Judged: len(judged)}
	for _, judgement := range judged {
		snapshot := judgement.TakeSnapshot()
		sent, err := u.cases.Past(ctx, snapshot.Submission)
		if errors.Is(err, judgements.ErrPictureGone) || errors.Is(err, submissions.ErrUnknownSubmission) {
			out.Skipped++
			continue
		}
		if err != nil {
			return out, fmt.Errorf("failed to read the case of %s: %w", snapshot.Submission, err)
		}
		request, err := claude_flag_judge.RequestOf(sent)
		if err != nil {
			return out, err //nolint:wrapcheck // the judge names it.
		}
		answer, err := json.Marshal(kept{Verdict: string(snapshot.Verdict), Why: snapshot.Why})
		if err != nil {
			return out, fmt.Errorf("failed to write the judgement: %w", err)
		}
		recorded, err := u.arbitration.RecordPast(ctx, connect.NewRequest(&arbitrationv1.RecordPastRequest{
			Task: request.GetTask(), Subject: request.GetSubject(), Content: request.GetContent(), Answer: string(answer),
			DecidedAt: timestamppb.New(snapshot.JudgedAt), DryRun: dryRun,
		}))
		if err != nil {
			return out, fmt.Errorf("failed to record %s: %w", snapshot.Submission, err)
		}
		if recorded.Msg.GetRecorded() {
			out.Recorded++
		} else {
			out.RecordedBefore++
		}
	}
	return out, nil
}
