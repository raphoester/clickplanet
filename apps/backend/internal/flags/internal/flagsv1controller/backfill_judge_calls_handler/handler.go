package backfill_judge_calls_handler

import (
	"context"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/backfill_judge_calls_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, dryRun bool) (backfill_judge_calls_usecase.Out, error)
}

func New(useCase UseCase) BackfillJudgeCallsHandler {
	return BackfillJudgeCallsHandler{useCase: useCase}
}

type BackfillJudgeCallsHandler struct {
	useCase UseCase
}

func (h BackfillJudgeCallsHandler) BackfillJudgeCalls(
	ctx context.Context,
	req *connect.Request[flagsv1.BackfillJudgeCallsRequest],
) (*connect.Response[flagsv1.BackfillJudgeCallsResponse], error) {
	out, err := h.useCase.Execute(ctx, req.Msg.GetDryRun())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.BackfillJudgeCallsResponse{
		Judged:         uint32(out.Judged),         //nolint:gosec // counted from the judgements' rows, never past 2^32.
		Recorded:       uint32(out.Recorded),       //nolint:gosec // as above.
		RecordedBefore: uint32(out.RecordedBefore), //nolint:gosec // as above.
		Skipped:        uint32(out.Skipped),        //nolint:gosec // as above.
	}), nil
}
