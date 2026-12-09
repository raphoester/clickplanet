package prom_rooms

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func New(inner rooms.Executor, registerer prometheus.Registerer) *Decorator {
	clicks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "clicks_total",
		Help: "Clicks that reached a room, by outcome: accepted, throttled (the seat's stock is empty), or refused for any other reason",
	}, []string{"outcome"})

	return &Decorator{Executor: inner, clicks: clicks}
}

type Decorator struct {
	rooms.Executor

	clicks *prometheus.CounterVec
}

var _ rooms.Executor = (*Decorator)(nil)

func (d *Decorator) Click(id match.ID, guest string, tile ground.Tile, use match.Use) (match.Budget, error) {
	budget, err := d.Executor.Click(id, guest, tile, use)

	switch {
	case errors.Is(err, match.ErrThrottled):
		d.clicks.WithLabelValues("throttled").Inc()
	case err != nil:
		d.clicks.WithLabelValues("refused").Inc()
	default:
		d.clicks.WithLabelValues("accepted").Inc()
	}

	return budget, err //nolint:wrapcheck // a decorator adds a count, not a sentence.
}
