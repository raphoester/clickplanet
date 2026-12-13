package get_lobby_rules_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
)

type Query interface {
	Rules(ctx context.Context) (*lobbiesv1.Rules, error)
}

func New(query Query) GetLobbyRulesHandler {
	return GetLobbyRulesHandler{query: query}
}

type GetLobbyRulesHandler struct {
	query Query
}

func (h GetLobbyRulesHandler) GetLobbyRules(
	ctx context.Context,
	_ *connect.Request[lobbiesv1.GetLobbyRulesRequest],
) (*connect.Response[lobbiesv1.GetLobbyRulesResponse], error) {
	rules, err := h.query.Rules(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&lobbiesv1.GetLobbyRulesResponse{Rules: rules}), nil
}
