package list_decisions_handler

import (
	"context"

	"connectrpc.com/connect"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
)

type Query interface {
	Decisions(ctx context.Context, task decisions.Task, subject decisions.Subject, wrong bool, cursor string, limit int) ([]*arbitrationv1.DecisionFacts, error)
}

func New(query Query) ListDecisionsHandler {
	return ListDecisionsHandler{query: query}
}

type ListDecisionsHandler struct {
	query Query
}

func (h ListDecisionsHandler) ListDecisions(
	ctx context.Context,
	req *connect.Request[arbitrationv1.ListDecisionsRequest],
) (*connect.Response[arbitrationv1.ListDecisionsResponse], error) {
	task := decisions.Task(req.Msg.GetTaskName())
	if !task.Valid() {
		return nil, connect.NewError(connect.CodeInvalidArgument, decisions.ErrUnknownTask)
	}
	cursor := req.Msg.GetCursor()
	if cursor != "" {
		if _, err := decisions.DecisionIDOf(cursor); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
	}
	limit := int(min(req.Msg.GetLimit(), 200))
	if limit == 0 {
		limit = 50
	}
	found, err := h.query.Decisions(ctx, task, decisions.Subject(req.Msg.GetSubject()), req.Msg.GetMarkedWrongOnly(), cursor, limit+1)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the requester's fault.
	}
	next := ""
	if len(found) > limit {
		found = found[:limit]
		next = found[limit-1].GetDecisionId()
	}
	return connect.NewResponse(&arbitrationv1.ListDecisionsResponse{Decisions: found, NextCursor: next}), nil
}
