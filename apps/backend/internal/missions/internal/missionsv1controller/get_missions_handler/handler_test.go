package get_missions_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/get_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/get_missions_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubUseCase struct {
	in  get_missions_usecase.In
	out get_missions_usecase.Out
	err error
}

func (s *stubUseCase) Execute(_ context.Context, in get_missions_usecase.In) (get_missions_usecase.Out, error) {
	s.in = in
	return s.out, s.err
}

var (
	ada    = missions.AccountID{15: 1}
	bank   = missions.MissionID{15: 1}
	ground = missions.MissionID{15: 3}
	noon   = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	rules  = missions.Rules{MaxDonePerDay: 5, Open: 3}
)

func ask(t *testing.T, useCase *stubUseCase) (*missionsv1.GetMissionsResponse, error) {
	t.Helper()

	res, err := get_missions_handler.New(useCase).GetMissions(cpctx.AddAccountToContext(t.Context(), ada.String()),
		connect.NewRequest(&missionsv1.GetMissionsRequest{}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the tests read the connect error.
	}
	return res.Msg, nil
}

var xp = &missionsv1.MissionReward{Kind: &missionsv1.MissionReward_Xp{Xp: &missionsv1.Xp{}}}

func slateOf(t *testing.T, drawn ...missions.DrawnSnapshot) missions.Slate {
	t.Helper()

	slate, err := missions.SlateOf(missions.SlateSnapshot{Missions: drawn, Last: len(drawn)})
	require.NoError(t, err)
	return slate
}

func TestEachMissionIsAnsweredInItsKindsOwnMessageAndPaysXP(t *testing.T) {
	useCase := &stubUseCase{out: get_missions_usecase.Out{At: noon, Rules: rules, Slate: slateOf(t,
		missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: bank, Order: missions.TakeFor{Flag: "fr", Goal: 60}}, Number: 1,
			DrawnAt: noon.Add(-time.Hour), Progress: 60, DoneAt: noon, Paid: true,
		},
		missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: ground, Order: missions.TakeIn{Ground: "br", Goal: 200}}, Number: 2,
			DrawnAt: noon, Progress: 12,
		},
	)}}

	res, err := ask(t, useCase)

	require.NoError(t, err)
	assert.Equal(t, get_missions_usecase.In{Account: ada}, useCase.in)
	assert.True(t, proto.Equal(&missionsv1.GetMissionsResponse{
		Missions: []*missionsv1.Mission{
			{
				Id: bank.String(), Done: true, Paid: true, Reward: xp,
				Kind: &missionsv1.Mission_TakeFor{TakeFor: &missionsv1.TakeFor{CountryId: "fr", Goal: 60, Taken: 60}},
			},
			{
				Id: ground.String(), Reward: xp, LapsesAtUnixMs: proto.Int64(noon.Add(missions.Lapse).UnixMilli()),
				Kind: &missionsv1.Mission_TakeIn{TakeIn: &missionsv1.TakeIn{CountryId: "br", Goal: 200, Taken: 12}},
			},
		},
	}, res), "%v", res)
}

func TestEachKindOfMissionHasItsMessage(t *testing.T) {
	orders := []missions.Order{
		missions.TakeFromIn{Flag: "dz", Ground: "br", Goal: 60},
		missions.CatchBoxes{Goal: 4},
		missions.AnswerQuizzes{Goal: 3},
		missions.BombIn{Ground: "br", Goal: 2},
		missions.ShieldTiles{Shields: 10, Goal: 2},
		missions.FortifyTiles{Goal: 40},
	}
	drawn := make([]missions.DrawnSnapshot, 0, len(orders))
	for n, order := range orders {
		drawn = append(drawn, missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: missions.MissionID{15: byte(n + 1)}, Order: order}, Number: n + 1,
			DrawnAt: noon, Progress: 1,
		})
	}

	res, err := ask(t, &stubUseCase{out: get_missions_usecase.Out{At: noon, Rules: missions.Rules{MaxDonePerDay: 5, Open: 9}, Slate: slateOf(t, drawn...)}})

	require.NoError(t, err)
	answered := res.GetMissions()
	require.Len(t, answered, len(orders))
	kinds := []proto.Message{
		answered[0].GetTakeFromIn(), answered[1].GetCatchBoxes(), answered[2].GetAnswerQuizzes(),
		answered[3].GetBombIn(), answered[4].GetShieldTiles(), answered[5].GetFortifyTiles(),
	}
	want := []proto.Message{
		&missionsv1.TakeFromIn{CountryId: "dz", GroundId: "br", Goal: 60, Taken: 1},
		&missionsv1.CatchBoxes{Goal: 4, Caught: 1},
		&missionsv1.AnswerQuizzes{Goal: 3, Answered: 1},
		&missionsv1.BombIn{CountryId: "br", Goal: 2, Dropped: 1},
		&missionsv1.ShieldTiles{Shields: 10, Goal: 2, Shielded: 1},
		&missionsv1.FortifyTiles{Goal: 40, Fortified: 1},
	}
	for n := range want {
		assert.True(t, proto.Equal(want[n], kinds[n]), "%v", kinds[n])
	}
}

func TestAnAnswerBeforeAnyFlagHasNoMissions(t *testing.T) {
	res, err := ask(t, &stubUseCase{out: get_missions_usecase.Out{At: noon, Rules: rules, Slate: slateOf(t)}})

	require.NoError(t, err)
	assert.Empty(t, res.GetMissions())
	assert.False(t, res.GetPaused())
	assert.Nil(t, res.NextAtUnixMs)
}

func TestAnAnswerUnderRulesThatAreOffIsPaused(t *testing.T) {
	res, err := ask(t, &stubUseCase{out: get_missions_usecase.Out{
		At: noon, Rules: missions.Rules{Off: true, MaxDonePerDay: 5, Open: 3}, Slate: slateOf(t),
	}})

	require.NoError(t, err)
	assert.True(t, res.GetPaused())
}

func TestAnAccountThatFinishedItsMostIsToldWhenTheNextComes(t *testing.T) {
	drawn := make([]missions.DrawnSnapshot, 0, 2)
	for n := range 2 {
		drawn = append(drawn, missions.DrawnSnapshot{
			Mission: missions.MissionSnapshot{ID: missions.MissionID{15: byte(n + 1)}, Order: missions.CatchBoxes{Goal: 1}},
			Number:  n + 1, DrawnAt: noon.Add(-2 * time.Hour), Progress: 1, DoneAt: noon.Add(time.Duration(n-2) * time.Hour),
		})
	}

	res, err := ask(t, &stubUseCase{out: get_missions_usecase.Out{
		At: noon, Rules: missions.Rules{MaxDonePerDay: 2, Open: 3}, Slate: slateOf(t, drawn...),
	}})

	require.NoError(t, err)
	assert.Equal(t, noon.Add(-2*time.Hour+missions.Window).UnixMilli(), res.GetNextAtUnixMs())
}

func TestACallerWithNoAccountIsUnauthenticated(t *testing.T) {
	_, err := get_missions_handler.New(&stubUseCase{}).GetMissions(t.Context(),
		connect.NewRequest(&missionsv1.GetMissionsRequest{}))

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
