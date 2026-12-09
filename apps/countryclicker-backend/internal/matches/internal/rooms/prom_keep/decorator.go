package prom_keep

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func New(inner rooms.Store, registerer prometheus.Registerer) *Decorator {
	seconds := promauto.With(registerer).NewHistogramVec(prometheus.HistogramOpts{
		Name:    "rooms_keep_seconds",
		Help:    "How long a keep of the rooms took in postgres, by outcome: kept or failed. One runs every 2 s while a room changes",
		Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10},
	}, []string{"outcome"})

	return &Decorator{Store: inner, seconds: seconds}
}

type Decorator struct {
	rooms.Store

	seconds *prometheus.HistogramVec
}

var _ rooms.Store = (*Decorator)(nil)

func (d *Decorator) Keep(ctx context.Context, batch rooms.Batch) error {
	start := time.Now()
	err := d.Store.Keep(ctx, batch)

	outcome := "kept"
	if err != nil {
		outcome = "failed"
	}
	d.seconds.WithLabelValues(outcome).Observe(time.Since(start).Seconds())

	return err //nolint:wrapcheck // a decorator adds a measure, not a sentence.
}
