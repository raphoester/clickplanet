package cpconnect

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

func CountRefusals(limiter Limiter, name string, registerer prometheus.Registerer) Limiter {
	refused := promauto.With(registerer).NewCounter(prometheus.CounterOpts{
		Name:        "rate_limit_refusals_total",
		Help:        "Calls a rate limiter refused, by limiter",
		ConstLabels: prometheus.Labels{"limiter": name},
	})

	return countedLimiter{inner: limiter, refused: refused}
}

type countedLimiter struct {
	inner   Limiter
	refused prometheus.Counter
}

func (l countedLimiter) Take(key string) (bool, cpratelimit.State) {
	allowed, state := l.inner.Take(key)
	if !allowed {
		l.refused.Inc()
	}
	return allowed, state
}
