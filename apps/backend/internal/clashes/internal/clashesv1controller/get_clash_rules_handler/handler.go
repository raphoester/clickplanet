package get_clash_rules_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
)

type Query interface {
	Rules(ctx context.Context) (*clashesv1.GetRulesResponse, error)
}

func New(query Query) GetClashRulesHandler {
	return GetClashRulesHandler{query: query}
}

type GetClashRulesHandler struct {
	query Query
}

func (h GetClashRulesHandler) GetClashRules(
	ctx context.Context,
	_ *connect.Request[clashesv1.GetClashRulesRequest],
) (*connect.Response[clashesv1.GetClashRulesResponse], error) {
	answer, err := h.query.Rules(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&clashesv1.GetClashRulesResponse{Rules: answer.GetRules()}), nil
}
