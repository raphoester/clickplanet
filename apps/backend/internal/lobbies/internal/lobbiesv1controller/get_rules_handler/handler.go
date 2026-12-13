package get_rules_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
)

type Query interface {
	Rules(ctx context.Context) (*lobbiesv1.Rules, error)
}

func New(query Query) GetRulesHandler {
	return GetRulesHandler{query: query}
}

type GetRulesHandler struct {
	query Query
}

func (h GetRulesHandler) GetRules(
	ctx context.Context,
	_ *connect.Request[lobbiesv1.GetRulesRequest],
) (*connect.Response[lobbiesv1.GetRulesResponse], error) {
	rules, err := h.query.Rules(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&lobbiesv1.GetRulesResponse{Rules: rules})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
