//go:build testing

package minigames

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
)

func NewModuleWithRound(config Config, round time.Duration) cpbootstrap.Module {
	planeRules, loopRules := planes.DefaultRules(), loops.DefaultRules()
	planeRules.RoundSeconds, loopRules.RoundSeconds = round.Seconds(), round.Seconds()
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config, props, planeRules, loopRules)
		},
	}
}
