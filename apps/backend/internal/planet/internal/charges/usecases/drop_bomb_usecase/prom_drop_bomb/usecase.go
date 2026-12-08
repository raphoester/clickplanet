package prom_drop_bomb

import (
	"context"
	"errors"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/drop_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type UseCase interface {
	Execute(ctx context.Context, in drop_bomb_usecase.In) (clicks.Blast, error)
}

func New(implementation UseCase, registerer prometheus.Registerer) *Decorator {
	factory := promauto.With(registerer)

	drops := factory.NewCounterVec(prometheus.CounterOpts{
		Name: "bonus_bombs_dropped_total",
		Help: "Bomb drops, by outcome: land, wave, sea, caller_refused, or refused for any other reason",
	}, []string{"outcome"})

	cleared := factory.NewCounter(prometheus.CounterOpts{
		Name: "bonus_bomb_tiles_cleared_total",
		Help: "Tiles bombs took away from whoever held them",
	})

	return &Decorator{implementation: implementation, drops: drops, cleared: cleared}
}

type Decorator struct {
	implementation UseCase
	drops          *prometheus.CounterVec
	cleared        prometheus.Counter
}

func (d *Decorator) Execute(ctx context.Context, in drop_bomb_usecase.In) (clicks.Blast, error) {
	blast, err := d.implementation.Execute(ctx, in)

	switch {
	case errors.Is(err, clicks.ErrRefused):
		d.drops.WithLabelValues("caller_refused").Inc()
	case err != nil:
		d.drops.WithLabelValues("refused").Inc()
	case blast.Wave != nil:
		d.drops.WithLabelValues("wave").Inc()
		d.cleared.Add(float64(len(blast.Cleared)))
	case blast.Tile == 0:
		d.drops.WithLabelValues("sea").Inc()
	default:
		d.drops.WithLabelValues("land").Inc()
		d.cleared.Add(float64(len(blast.Cleared)))
	}

	return blast, err
}
