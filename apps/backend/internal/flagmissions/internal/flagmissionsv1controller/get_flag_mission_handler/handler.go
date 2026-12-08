package get_flag_mission_handler

import (
	"context"

	"connectrpc.com/connect"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/flagmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/caller"
)

type UseCase interface {
	Execute(ctx context.Context, in get_flag_mission_usecase.In) (get_flag_mission_usecase.Out, error)
}

func New(useCase UseCase) GetFlagMissionHandler {
	return GetFlagMissionHandler{useCase: useCase}
}

type GetFlagMissionHandler struct {
	useCase UseCase
}

func (h GetFlagMissionHandler) GetFlagMission(
	ctx context.Context,
	_ *connect.Request[flagmissionsv1.GetFlagMissionRequest],
) (*connect.Response[flagmissionsv1.GetFlagMissionResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}

	out, err := h.useCase.Execute(ctx, get_flag_mission_usecase.In{Account: account})
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}

	answer, err := flagmessage.Answer(out.Flag)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(answer), nil
}
