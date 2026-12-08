package rpc_rule_set_plays

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	boxesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/boxes/v1"
	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	quizzesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
)

type Planet interface {
	PlayRuleSet(ctx context.Context, req *connect.Request[planetv1.PlayRuleSetRequest],
	) (*connect.Response[planetv1.PlayRuleSetResponse], error)
}

type Antibot interface {
	PlayRuleSet(ctx context.Context, req *connect.Request[antibotv1.PlayRuleSetRequest],
	) (*connect.Response[antibotv1.PlayRuleSetResponse], error)
}

type Boxes interface {
	PlayRuleSet(ctx context.Context, req *connect.Request[boxesv1.PlayRuleSetRequest],
	) (*connect.Response[boxesv1.PlayRuleSetResponse], error)
}

type Bonuses interface {
	PlayRuleSet(ctx context.Context, req *connect.Request[bonusesv1.PlayRuleSetRequest],
	) (*connect.Response[bonusesv1.PlayRuleSetResponse], error)
}

type Quizzes interface {
	PlayRuleSet(ctx context.Context, req *connect.Request[quizzesv1.PlayRuleSetRequest],
	) (*connect.Response[quizzesv1.PlayRuleSetResponse], error)
}

// The antibot takes a set with its running bans restated.
type Missions interface {
	PlayRuleSet(ctx context.Context, req *connect.Request[missionsv1.PlayRuleSetRequest],
	) (*connect.Response[missionsv1.PlayRuleSetResponse], error)
}

const playTimeout = time.Minute

func New(planet Planet, antibot Antibot, boxes Boxes, bonuses Bonuses, quizzes Quizzes, missions Missions) Plays {
	return Plays{planet: planet, antibot: antibot, boxes: boxes, bonuses: bonuses, quizzes: quizzes, missions: missions}
}

// Plays tells planet, the antibot, the boxes, the bonuses module, the quizzes and the missions, each in its own words,
// the set the schedule plays.
type Plays struct {
	planet   Planet
	antibot  Antibot
	boxes    Boxes
	bonuses  Bonuses
	quizzes  Quizzes
	missions Missions
}

func (p Plays) Play(ctx context.Context, turn schedule.Turn, decidedAt time.Time) (schedule.Defaults, error) {
	defaults, err := p.PlayAntibot(ctx, turn, decidedAt)
	if err != nil {
		return defaults, err
	}
	ctx, cancel := context.WithTimeout(ctx, playTimeout)
	defer cancel()

	set := string(turn.TakeSnapshot().Set)
	at := timestamppb.New(decidedAt)
	res, err := p.planet.PlayRuleSet(ctx, connect.NewRequest(&planetv1.PlayRuleSetRequest{RuleSet: set, DecidedAt: at}))
	if err != nil {
		return defaults, fmt.Errorf("planet did not play the rule set %q: %w", set, err)
	}
	defaults = defaults.With("planet", set, res.Msg.GetPlayed())
	// The boxes, what they hold, the quizzes and the missions play with planet: a battle's boxes, quizzes and missions
	// come with its map.
	boxes, err := p.boxes.PlayRuleSet(ctx, connect.NewRequest(&boxesv1.PlayRuleSetRequest{RuleSet: set, DecidedAt: at}))
	if err != nil {
		return defaults, fmt.Errorf("the boxes module did not play the rule set %q: %w", set, err)
	}
	defaults = defaults.With("the boxes", set, boxes.Msg.GetPlayed())
	bonuses, err := p.bonuses.PlayRuleSet(ctx, connect.NewRequest(&bonusesv1.PlayRuleSetRequest{RuleSet: set, DecidedAt: at}))
	if err != nil {
		return defaults, fmt.Errorf("the bonuses module did not play the rule set %q: %w", set, err)
	}
	defaults = defaults.With("the bonuses", set, bonuses.Msg.GetPlayed())
	quizzes, err := p.quizzes.PlayRuleSet(ctx, connect.NewRequest(&quizzesv1.PlayRuleSetRequest{RuleSet: set, DecidedAt: at}))
	if err != nil {
		return defaults, fmt.Errorf("the quizzes module did not play the rule set %q: %w", set, err)
	}
	defaults = defaults.With("the quizzes", set, quizzes.Msg.GetPlayed())
	missions, err := p.missions.PlayRuleSet(ctx, connect.NewRequest(&missionsv1.PlayRuleSetRequest{RuleSet: set, DecidedAt: at}))
	if err != nil {
		return defaults, fmt.Errorf("the missions module did not play the rule set %q: %w", set, err)
	}
	return defaults.With("the missions", set, missions.Msg.GetPlayed()), nil
}

func (p Plays) PlayAntibot(ctx context.Context, turn schedule.Turn, decidedAt time.Time) (schedule.Defaults, error) {
	ctx, cancel := context.WithTimeout(ctx, playTimeout)
	defer cancel()

	set := string(turn.TakeSnapshot().Set)
	res, err := p.antibot.PlayRuleSet(ctx, connect.NewRequest(&antibotv1.PlayRuleSetRequest{
		RuleSet: set, DecidedAt: timestamppb.New(decidedAt),
	}))
	if err != nil {
		return nil, fmt.Errorf("the antibot did not play the rule set %q: %w", set, err)
	}
	return schedule.Defaults{}.With("the antibot", set, res.Msg.GetPlayed()), nil
}
