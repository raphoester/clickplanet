package observer

import (
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func New(logger *slog.Logger, registerer prometheus.Registerer) rooms.Observer {
	factory := promauto.With(registerer)

	opened := factory.NewCounter(prometheus.CounterOpts{
		Name: "rooms_opened_total",
		Help: "Rooms Play made",
	})

	closed := factory.NewCounter(prometheus.CounterOpts{
		Name: "rooms_closed_total",
		Help: "Rooms that went: the last guest left before a match, or nobody read the result for a while",
	})

	started := factory.NewCounterVec(prometheus.CounterOpts{
		Name: "matches_started_total",
		Help: "Matches that started, by kind: first (a room's first match) or rematch",
	}, []string{"kind"})

	ended := factory.NewCounterVec(prometheus.CounterOpts{
		Name: "matches_ended_total",
		Help: "Matches that ended, by reason: time_up or last_standing",
	}, []string{"reason"})

	cut := factory.NewCounter(prometheus.CounterOpts{
		Name: "room_listeners_cut_total",
		Help: "Streams dropped for falling a backlog of events behind: the page reconnects and reads the state again",
	})

	return rooms.Observer{
		OnOpened: func(opening rooms.Opening) {
			opened.Inc()

			logger.Info("room opened",
				slog.String("room", opening.Room.String()),
				slog.String("guest", opening.Guest),
				slog.String("board", opening.Board),
				slog.String("size", string(opening.Size)),
			)
		},

		OnStarted: func(start rooms.Start) {
			kind := "first"
			if start.Rematch {
				kind = "rematch"
			}
			started.WithLabelValues(kind).Inc()

			logger.Info("match started",
				slog.String("room", start.Room.String()),
				slog.String("match", start.Match.String()),
				slog.String("board", start.Board),
				slog.Int("humans", start.Humans),
				slog.Int("bots", start.Bots),
				slog.Bool("rematch", start.Rematch),
			)
		},

		OnEnded: func(end rooms.End) {
			reason := reasonOf(end.Reason)
			ended.WithLabelValues(reason).Inc()

			logger.Info("match ended",
				slog.String("room", end.Room.String()),
				slog.String("match", end.Match.String()),
				slog.String("reason", reason),
				slog.Duration("played", end.Played),
				slog.Int("humans", end.Humans),
			)
		},

		OnClosed: func(room match.ID) {
			closed.Inc()

			logger.Info("room closed", slog.String("room", room.String()))
		},

		OnCut: func(listeners int64, backlog int) {
			cut.Add(float64(listeners))

			logger.Warn("cut off match listeners that fell behind",
				slog.Int64("listeners", listeners),
				slog.Int("backlog", backlog),
			)
		},
	}
}

func reasonOf(reason match.EndReason) string {
	switch reason {
	case match.TimeUp:
		return "time_up"
	case match.LastStanding:
		return "last_standing"
	}
	return "unknown"
}

type Census interface {
	Census() rooms.Census
}

func CountRooms(census Census, registerer prometheus.Registerer) {
	factory := promauto.With(registerer)

	for phase, count := range map[string]func(rooms.Census) int{
		"countdown": func(c rooms.Census) int { return c.Countdown },
		"playing":   func(c rooms.Census) int { return c.Playing },
		"ended":     func(c rooms.Census) int { return c.Ended },
	} {
		factory.NewGaugeFunc(prometheus.GaugeOpts{
			Name:        "rooms",
			Help:        "Rooms the process holds, by the phase of each one's match: countdown, playing, or ended (a result still shown)",
			ConstLabels: prometheus.Labels{"phase": phase},
		}, func() float64 { return float64(count(census.Census())) })
	}

	factory.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "room_listeners",
		Help: "Streams listening to a room's events",
	}, func() float64 { return float64(census.Census().Listeners) })
}
