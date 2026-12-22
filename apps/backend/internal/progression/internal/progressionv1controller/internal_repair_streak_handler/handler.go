package internal_repair_streak_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/repair_streak_usecase"
)

type Executor interface {
	Execute(context.Context, repair_streak_usecase.In) (bool, error)
}

type RepairStreakHandler struct {
	useCase Executor
}

func New(useCase Executor) RepairStreakHandler {
	return RepairStreakHandler{useCase: useCase}
}

func (h RepairStreakHandler) RepairStreak(
	ctx context.Context, req *connect.Request[progressionv1.InternalRepairStreakRequest],
) (*connect.Response[progressionv1.InternalRepairStreakResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	lost, err := stats.DayFrom(req.Msg.GetLostOn())
	if err != nil || lost.Empty() || !req.Msg.GetAgreedAt().IsValid() || !req.Msg.GetExpiresAt().IsValid() {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid streak repair dates"))
	}
	id := req.Msg.GetGrantId()
	if id == "" || len(id) > 64 {
		return nil, connect.NewError(connect.CodeInvalidArgument, stats.ErrBadGrantID)
	}
	repaired, err := h.useCase.Execute(ctx, repair_streak_usecase.In{
		Account: account, Grant: stats.RepairGrantID(id),
		Repair: stats.Repair{LostOn: lost, AgreedAt: req.Msg.GetAgreedAt().AsTime(), ExpiresAt: req.Msg.GetExpiresAt().AsTime()},
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&progressionv1.InternalRepairStreakResponse{Repaired: repaired}), nil
}
