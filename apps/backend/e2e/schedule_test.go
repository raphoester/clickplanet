package e2e_test

import (
	"context"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1/antibotv1connect"
	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1/bonusesv1connect"
	boxesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/boxes/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/boxes/v1/boxesv1connect"
	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1/missionsv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	quizzesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1/quizzesv1connect"
	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1/scoringv1connect"
)

// It runs last, by its name: the battle takes the rest of today, and the other tests need a day.
func (s *testSuite) TestZBattleScheduleAppliesTheRulesAndPausesClashes() {
	t := s.T()
	ctx := t.Context()
	planet := planetv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	antibot := antibotv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	offers := bonusesv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	quizzes := quizzesv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	boxes := boxesv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	missions := missionsv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	schedule := gamemasterv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)

	planetRules, err := planet.GetRules(ctx, connect.NewRequest(&planetv1.GetRulesRequest{}))
	require.NoError(t, err)
	_, err = planet.SaveRuleSet(ctx, connect.NewRequest(&planetv1.SaveRuleSetRequest{
		Set: &planetv1.RuleSet{Name: "encore", Rules: planetRules.Msg.GetSets()[0].GetRules()},
	}))
	require.NoError(t, err)
	antibotRules, err := antibot.GetRules(ctx, connect.NewRequest(&antibotv1.GetRulesRequest{}))
	require.NoError(t, err)
	_, err = antibot.SaveRuleSet(ctx, connect.NewRequest(&antibotv1.SaveRuleSetRequest{
		Set: &antibotv1.RuleSet{Name: "encore", Rules: antibotRules.Msg.GetSets()[0].GetRules()},
	}))
	require.NoError(t, err)
	_, err = offers.SaveRuleSet(ctx, connect.NewRequest(&bonusesv1.SaveRuleSetRequest{
		Set: &bonusesv1.RuleSet{Name: "encore", Rules: &bonusesv1.Rules{}},
	}))
	require.NoError(t, err, "a set that changes none of the offers' values plays default's")
	_, err = quizzes.SaveRuleSet(ctx, connect.NewRequest(&quizzesv1.SaveRuleSetRequest{
		Set: &quizzesv1.RuleSet{Name: "encore", Rules: &quizzesv1.Rules{}},
	}))
	require.NoError(t, err, "and so does one that changes none of the quizzes'")
	_, err = boxes.SaveRuleSet(ctx, connect.NewRequest(&boxesv1.SaveRuleSetRequest{
		Set: &boxesv1.RuleSet{Name: "encore", Rules: &boxesv1.Rules{}},
	}))
	require.NoError(t, err, "and one that changes none of the boxes'")
	_, err = missions.SaveRuleSet(ctx, connect.NewRequest(&missionsv1.SaveRuleSetRequest{
		Set: &missionsv1.RuleSet{Name: "encore", Rules: &missionsv1.Rules{Off: proto.Bool(true)}},
	}))
	require.NoError(t, err, "and one that turns the missions off for the battle")

	startsAt := time.Now().Add(2 * time.Second)
	endsAt := startsAt.UTC().Truncate(24 * time.Hour).Add(21 * time.Hour)
	if !endsAt.After(startsAt) {
		endsAt = endsAt.Add(24 * time.Hour)
	}
	added, err := schedule.AddEntry(ctx, connect.NewRequest(&gamemasterv1.AddEntryRequest{
		RuleSet: "encore", Kind: gamemasterv1.EntryKind_ENTRY_KIND_BATTLE, Description: "The same rules, once more.",
		StartsAt: timestamppb.New(startsAt), EndsAt: timestamppb.New(endsAt), Priority: 1, Times: 2,
	}))
	require.NoError(t, err,
		"the gamemaster module asks planet, the antibot, the boxes, the offers, the quizzes and the missions over the internal listener whether they keep the set")

	scoring := scoringv1connect.NewScoringServiceClient(http.DefaultClient, s.game.baseURL)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		planetRules, err := planet.GetRules(ctx, connect.NewRequest(&planetv1.GetRulesRequest{}))
		require.NoError(c, err)
		assert.Equal(c, "encore", planetRules.Msg.GetPlaying())
		antibotRules, err := antibot.GetRules(ctx, connect.NewRequest(&antibotv1.GetRulesRequest{}))
		require.NoError(c, err)
		assert.Equal(c, "encore", antibotRules.Msg.GetPlaying())
		offerRules, err := offers.GetRules(ctx, connect.NewRequest(&bonusesv1.GetRulesRequest{}))
		require.NoError(c, err)
		assert.Equal(c, "encore", offerRules.Msg.GetPlaying())
		quizRules, err := quizzes.GetRules(ctx, connect.NewRequest(&quizzesv1.GetRulesRequest{}))
		require.NoError(c, err)
		assert.Equal(c, "encore", quizRules.Msg.GetPlaying())
		boxRules, err := boxes.GetRules(ctx, connect.NewRequest(&boxesv1.GetRulesRequest{}))
		require.NoError(c, err)
		assert.Equal(c, "encore", boxRules.Msg.GetPlaying())
		missionRules, err := missions.GetRules(ctx, connect.NewRequest(&missionsv1.GetRulesRequest{}))
		require.NoError(c, err)
		assert.Equal(c, "encore", missionRules.Msg.GetPlaying())
		round, err := scoring.GetRound(ctx, connect.NewRequest(&scoringv1.GetRoundRequest{RoundId: added.Msg.GetId()}))
		require.NoError(c, err)
		assert.Equal(c, uint32(2), round.Msg.GetRound().GetTimes())
	}, 15*time.Second, 100*time.Millisecond, "the gamemaster commands the set to planet, the antibot, the boxes, the offers, the quizzes and the missions, and opens the battle's round in scoring")

	playing, err := schedule.GetSchedule(ctx, connect.NewRequest(&gamemasterv1.GetScheduleRequest{}))
	require.NoError(t, err)
	assert.Equal(t, added.Msg.GetId(), playing.Msg.GetPlaying().GetEntryId())

	public := gamemasterv1connect.NewGamemasterServiceClient(http.DefaultClient, s.game.baseURL)
	turn, err := public.GetTurn(ctx, connect.NewRequest(&gamemasterv1.GetTurnRequest{}))
	require.NoError(t, err, "the game client reads the turn on the public listener")
	assert.Equal(t, gamemasterv1.EntryKind_ENTRY_KIND_BATTLE, turn.Msg.GetTurn().GetKind())
	assert.Equal(t, "The same rules, once more.", turn.Msg.GetTurn().GetDescription())
	assert.Equal(t, endsAt.UnixMilli(), turn.Msg.GetTurn().GetEndsAt().AsTime().UnixMilli())
	assert.Equal(t, added.Msg.GetId(), turn.Msg.GetTurn().GetRoundId(), "a battle's round is its entry")
	assert.Equal(t, uint32(2), turn.Msg.GetTurn().GetTimes())
	assert.True(t, turn.Msg.GetTurn().GetBattleActive())

	player := s.game.newPlayer(t)
	create := connect.NewRequest(&clashesv1.CreateClashRequest{})
	player.send(create.Header())
	_, err = player.clashes().CreateClash(ctx, create)
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	assert.ErrorContains(t, err, "clashes are paused")

	listening, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	stream, err := public.ListenForEvents(listening, connect.NewRequest(&gamemasterv1.ListenForEventsRequest{}))
	require.NoError(t, err)
	defer func() { _ = stream.Close() }()
	require.True(t, stream.Receive(), "the stream opens with the turn: %v", stream.Err())
	assert.Equal(t, gamemasterv1.EntryKind_ENTRY_KIND_BATTLE, stream.Msg().GetTurn().GetKind())
}
