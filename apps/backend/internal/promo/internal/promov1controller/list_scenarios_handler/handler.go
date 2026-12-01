package list_scenarios_handler

import (
	"context"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
)

type Query interface {
	Scenarios(ctx context.Context) (*promov1.ListScenariosResponse, error)
}

func New(query Query) ListScenariosHandler {
	return ListScenariosHandler{query: query}
}

type ListScenariosHandler struct {
	query Query
}

func (h ListScenariosHandler) ListScenarios(
	ctx context.Context, _ *connect.Request[promov1.ListScenariosRequest],
) (*connect.Response[promov1.ListScenariosResponse], error) {
	scenarios, err := h.query.Scenarios(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(scenarios), nil
}
