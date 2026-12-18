package evaluation_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/evals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type (
	Admin    struct{ Service *evals.Service }
	Internal struct{ Service *evals.Service }
)

func respond[T any](msg *T, err error) (*connect.Response[T], error) {
	switch {
	case err == nil:
		return connect.NewResponse(msg), nil
	case errors.Is(err, evals.ErrMissing):
		return nil, connect.NewError(connect.CodeNotFound, evals.ErrMissing)
	case errors.Is(err, evals.ErrInvalid):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, evals.ErrChanged):
		return nil, connect.NewError(connect.CodeAborted, evals.ErrChanged)
	case errors.Is(err, evals.ErrUnavailable):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return nil, err
	}
}

func (h Internal) SyncEvaluations(ctx context.Context, req *connect.Request[v1.SyncEvaluationsRequest]) (*connect.Response[v1.SyncEvaluationsResponse], error) {
	return respond(h.Service.Sync(ctx, req.Msg))
}

func (h Admin) GetEvaluationOverview(ctx context.Context, _ *connect.Request[v1.GetEvaluationOverviewRequest]) (*connect.Response[v1.GetEvaluationOverviewResponse], error) {
	return respond(h.Service.Overview(ctx))
}

func (h Admin) ListEvaluations(ctx context.Context, req *connect.Request[v1.ListEvaluationsRequest]) (*connect.Response[v1.ListEvaluationsResponse], error) {
	return respond(h.Service.List(ctx, req.Msg))
}

func (h Admin) GetEvaluation(ctx context.Context, req *connect.Request[v1.GetEvaluationRequest]) (*connect.Response[v1.GetEvaluationResponse], error) {
	return respond(h.Service.Get(ctx, req.Msg.GetId()))
}

func (h Admin) ReviewEvaluation(ctx context.Context, req *connect.Request[v1.ReviewEvaluationRequest]) (*connect.Response[v1.ReviewEvaluationResponse], error) {
	// Neither a connected AI nor an unattended console job can manufacture human references.
	op := cpctx.GetOperator(ctx)
	if op.Account() == cpsession.NoAccount || op.Client() != "" {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("a review needs a signed-in backoffice operator"))
	}
	return respond(h.Service.Review(ctx, req.Msg))
}

func (h Admin) GetOpinion(ctx context.Context, req *connect.Request[v1.GetOpinionRequest]) (*connect.Response[v1.GetOpinionResponse], error) {
	return respond(h.Service.Opinion(ctx, req.Msg))
}

func (h Admin) StartEvaluationRun(ctx context.Context, req *connect.Request[v1.StartEvaluationRunRequest]) (*connect.Response[v1.StartEvaluationRunResponse], error) {
	op := cpctx.GetOperator(ctx)
	if op.Account() != cpsession.NoAccount || op.Client() != "" {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("use the private console for a comparison"))
	}
	response, err := h.Service.Start(ctx, req.Msg)
	if run := response.GetRun(); run != nil {
		run.Flips = nil
	}
	return respond(response, err)
}

func (h Admin) GetEvaluationRun(ctx context.Context, req *connect.Request[v1.GetEvaluationRunRequest]) (*connect.Response[v1.GetEvaluationRunResponse], error) {
	run, err := h.Service.RunByID(ctx, req.Msg.GetId())
	if run != nil && cpctx.GetOperator(ctx).Account() == cpsession.NoAccount {
		run.Flips = nil
	}
	return respond(&v1.GetEvaluationRunResponse{Run: run}, err)
}
