package rpc_missions_rule_sets

import (
	"context"
	"fmt"
	"slices"
	"time"

	"connectrpc.com/connect"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
)

type Missions interface {
	GetRuleSetNames(
		ctx context.Context,
		req *connect.Request[missionsv1.GetRuleSetNamesRequest],
	) (*connect.Response[missionsv1.GetRuleSetNamesResponse], error)
}

const askTimeout = 2 * time.Second

func New(missions Missions) *RuleSets {
	return &RuleSets{missions: missions}
}

// RuleSets asks the missions which sets they keep: an entry plays its set in every module.
type RuleSets struct {
	missions Missions
}

var _ schedule.Keeper = (*RuleSets)(nil)

func (r *RuleSets) Keeps(ctx context.Context, set schedule.SetName) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	res, err := r.missions.GetRuleSetNames(ctx, connect.NewRequest(&missionsv1.GetRuleSetNamesRequest{}))
	if err != nil {
		return fmt.Errorf("failed to ask the missions module which rule sets it keeps: %w", err)
	}
	if !slices.Contains(res.Msg.GetNames(), string(set)) {
		return fmt.Errorf("the missions module %w: %q", schedule.ErrUnknownSet, set)
	}
	return nil
}
