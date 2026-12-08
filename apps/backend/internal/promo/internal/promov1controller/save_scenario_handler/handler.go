package save_scenario_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/scenariomessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/usecases/save_scenario_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in save_scenario_usecase.In) (save_scenario_usecase.Out, error)
}

func New(useCase UseCase) SaveScenarioHandler {
	return SaveScenarioHandler{useCase: useCase}
}

type SaveScenarioHandler struct {
	useCase UseCase
}

func (h SaveScenarioHandler) SaveScenario(
	ctx context.Context, req *connect.Request[promov1.SaveScenarioRequest],
) (*connect.Response[promov1.SaveScenarioResponse], error) {
	out, err := h.useCase.Execute(ctx, save_scenario_usecase.In{
		Scenario: scenariomessage.Decode(req.Msg.GetScenario()), DryRun: req.Msg.GetDryRun(),
	})
	switch {
	case errors.Is(err, scenarios.ErrInvalidScenario):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&promov1.SaveScenarioResponse{
		Changes: out.Changes, Refusals: out.Refusals, Running: uint32(out.Running), Ending: uint32(out.Ending), //nolint:gosec // a count of sequences.
	}), nil
}
