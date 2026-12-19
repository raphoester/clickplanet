package rpc_play_pause

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
)

type Planet interface {
	GetFreeze(context.Context, *connect.Request[planetv1.GetFreezeRequest]) (*connect.Response[planetv1.GetFreezeResponse], error)
}

type Gamemaster interface {
	GetBattleStatus(
		context.Context, *connect.Request[gamemasterv1.GetBattleStatusRequest],
	) (*connect.Response[gamemasterv1.GetBattleStatusResponse], error)
}

func New(planet Planet, gamemaster Gamemaster, timeout time.Duration) Play {
	return Play{planet: planet, gamemaster: gamemaster, timeout: timeout}
}

type Play struct {
	planet     Planet
	gamemaster Gamemaster
	timeout    time.Duration
}

// Paused checks each gameplay call and reconciler tick. Either source can confirm a pause on its own.
func (p Play) Paused(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	freeze, freezeErr := p.planet.GetFreeze(ctx, connect.NewRequest(&planetv1.GetFreezeRequest{}))
	if freezeErr == nil && freeze.Msg.GetFrozen() {
		return true, nil
	}
	battle, battleErr := p.gamemaster.GetBattleStatus(ctx, connect.NewRequest(&gamemasterv1.GetBattleStatusRequest{}))
	if battleErr == nil && battle.Msg.GetActive() {
		return true, nil
	}
	if freezeErr != nil {
		return false, fmt.Errorf("could not check whether the map is frozen: %w", freezeErr)
	}
	if battleErr != nil {
		return false, fmt.Errorf("could not check whether a Battle is in progress: %w", battleErr)
	}
	return false, nil
}
