package get_flag_mission_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_flag_mission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubUseCase struct {
	in  get_flag_mission_usecase.In
	out get_flag_mission_usecase.Out
}

func (s *stubUseCase) Execute(_ context.Context, in get_flag_mission_usecase.In) (get_flag_mission_usecase.Out, error) {
	s.in = in
	return s.out, nil
}

var ada = flagmissions.AccountID{15: 1}

func ask(t *testing.T, useCase *stubUseCase) (*flagmissionsv1.GetFlagMissionResponse, error) {
	t.Helper()

	res, err := get_flag_mission_handler.New(useCase).GetFlagMission(cpctx.AddAccountToContext(t.Context(), ada.String()),
		connect.NewRequest(&flagmissionsv1.GetFlagMissionRequest{}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the tests read the connect error.
	}
	return res.Msg, nil
}

func TestTheFlagsMissionIsAnsweredWithItsPoints(t *testing.T) {
	mission := flagmissions.MissionID{15: 7}
	flag, err := flagmissions.DayOf(flagmissions.DaySnapshot{Progress: 40, Mission: &flagmissions.MissionSnapshot{
		ID: mission, Order: flagmissions.BreakShields{Flag: "dz", Goal: 150}, Points: 2,
	}})
	require.NoError(t, err)
	useCase := &stubUseCase{out: get_flag_mission_usecase.Out{Flag: flag}}

	res, err := ask(t, useCase)

	require.NoError(t, err)
	assert.Equal(t, get_flag_mission_usecase.In{Account: ada}, useCase.in)
	assert.True(t, proto.Equal(&flagmissionsv1.FlagMission{
		Id: mission.String(), Points: 2,
		Kind: &flagmissionsv1.FlagMission_BreakShields{BreakShields: &flagmissionsv1.BreakShields{CountryId: "dz", Goal: 150, Broken: 40}},
	}, res.GetFlagMission()))
}

func TestADayWithNoMissionIsAnsweredWithNone(t *testing.T) {
	res, err := ask(t, &stubUseCase{})

	require.NoError(t, err)
	assert.Nil(t, res.GetFlagMission())
}

func TestACallerWithNoAccountIsUnauthenticated(t *testing.T) {
	_, err := get_flag_mission_handler.New(&stubUseCase{}).GetFlagMission(t.Context(),
		connect.NewRequest(&flagmissionsv1.GetFlagMissionRequest{}))

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
