package missions_done_subscriber_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/missions_done_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/pay_missions_usecase"
)

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

type spy struct{ asked []pay_missions_usecase.In }

func (s *spy) Execute(_ context.Context, in pay_missions_usecase.In) error {
	s.asked = append(s.asked, in)
	return nil
}

func TestTheTotalsAreHandedByMissionsOwnNames(t *testing.T) {
	useCase := &spy{}

	require.NoError(t, missions_done_subscriber.New(useCase).Handle(t.Context(), &missionsv1.MissionsDone{
		AccountId: account, DoneInAll: 3, ByKind: []*missionsv1.KindDone{
			{Kind: missionsv1.MissionKind_MISSION_KIND_TAKE_FROM_IN, Done: 1, Goals: 60},
			{Kind: missionsv1.MissionKind_MISSION_KIND_UNSPECIFIED, Done: 1, Goals: 5},
			{Kind: missionsv1.MissionKind_MISSION_KIND_ANSWER_QUIZZES, Done: 2, Goals: 6},
		},
	}))

	assert.Equal(t, []pay_missions_usecase.In{{
		Account: wallets.AccountID(uuid.MustParse(account)),
		Done:    wallets.MissionsDone{DoneInAll: 3, Goals: map[rates.Kind]uint64{"take_from_in": 60, "answer_quizzes": 6}},
	}}, useCase.asked)
}

func TestAKindThisBuildDoesNotKnowIsRefused(t *testing.T) {
	err := missions_done_subscriber.New(&spy{}).Handle(t.Context(), &missionsv1.MissionsDone{
		AccountId: account, ByKind: []*missionsv1.KindDone{{Kind: 99, Done: 1, Goals: 5}},
	})

	require.ErrorIs(t, err, missions_done_subscriber.ErrUnknownKind)
}

func TestAnEventWithNoAccountIsRefused(t *testing.T) {
	err := missions_done_subscriber.New(&spy{}).Handle(t.Context(), &missionsv1.MissionsDone{})

	require.ErrorIs(t, err, wallets.ErrInvalidAccount)
}
