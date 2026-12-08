package missions_done_subscriber

import (
	"context"
	"errors"
	"fmt"
	"strings"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/pay_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in pay_missions_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*missionsv1.MissionsDone] = Subscriber{}

var ErrUnknownKind = errors.New("a kind of mission this build does not know")

func (s Subscriber) Handle(ctx context.Context, event *missionsv1.MissionsDone) error {
	account, err := wallets.AccountIDOf(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("missions done: %w", err)
	}
	goals, err := goalsOf(event.GetByKind())
	if err != nil {
		return fmt.Errorf("missions done: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, pay_missions_usecase.In{ //nolint:wrapcheck // the use case named it.
		Account: account, Done: wallets.MissionsDone{DoneInAll: event.GetDoneInAll(), Goals: goals},
	})
}

func goalsOf(byKind []*missionsv1.KindDone) (map[rates.Kind]uint64, error) {
	goals := make(map[rates.Kind]uint64, len(byKind))
	for _, done := range byKind {
		if done.GetKind() == missionsv1.MissionKind_MISSION_KIND_UNSPECIFIED {
			continue
		}
		name, known := missionsv1.MissionKind_name[int32(done.GetKind())]
		if !known {
			return nil, fmt.Errorf("%w: %d", ErrUnknownKind, done.GetKind())
		}
		goals[rates.Kind(strings.ToLower(strings.TrimPrefix(name, "MISSION_KIND_")))] = done.GetGoals()
	}
	return goals, nil
}
