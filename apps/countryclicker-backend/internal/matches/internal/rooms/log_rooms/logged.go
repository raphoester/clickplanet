package log_rooms

import (
	"log/slog"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func New(inner rooms.Executor, logger *slog.Logger) *Logged {
	return &Logged{Executor: inner, logger: logger}
}

type Logged struct {
	rooms.Executor

	logger *slog.Logger
}

var _ rooms.Executor = (*Logged)(nil)

func (l *Logged) Play(player match.Player, flag ground.Flag, in rules.Rules) (match.ID, error) {
	id, err := l.Executor.Play(player, flag, in)
	attrs := []any{slog.String("guest", player.Guest), slog.String("flag", string(flag))}
	if err != nil {
		l.logger.Warn("refused to seat a guest by Play", append(attrs, slog.Any("error", err))...)
		return id, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	l.logger.Info("a guest has a seat by Play", append(attrs, slog.String("room", id.String()))...)
	return id, nil
}

func (l *Logged) Join(id match.ID, player match.Player, flag ground.Flag) (match.ID, error) {
	in, err := l.Executor.Join(id, player, flag)
	attrs := []any{slog.String("room", id.String()), slog.String("guest", player.Guest), slog.String("flag", string(flag))}
	if err != nil {
		l.logger.Warn("refused to seat a guest in a room", append(attrs, slog.Any("error", err))...)
		return in, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	l.logger.Info("a guest joined a room", append(attrs, slog.String("seatedIn", in.String()))...)
	return in, nil
}

func (l *Logged) Rematch(id match.ID, player match.Player) (match.ID, error) {
	in, err := l.Executor.Rematch(id, player)
	attrs := []any{slog.String("room", id.String()), slog.String("guest", player.Guest)}
	if err != nil {
		l.logger.Warn("refused a rematch", append(attrs, slog.Any("error", err))...)
		return in, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	l.logger.Info("a guest asked for a rematch", append(attrs, slog.String("seatedIn", in.String()))...)
	return in, nil
}

func (l *Logged) Leave(id match.ID, guest string) error {
	err := l.Executor.Leave(id, guest)
	l.log(err, "a guest left a room", "refused to take a guest out of a room",
		slog.String("room", id.String()), slog.String("guest", guest))
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) Kick(id match.ID, owner, guest string) error {
	err := l.Executor.Kick(id, owner, guest)
	l.log(err, "a room's owner kicked a guest", "refused to kick a guest",
		slog.String("room", id.String()), slog.String("owner", owner), slog.String("guest", guest))
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) Stop(id match.ID, owner string) error {
	err := l.Executor.Stop(id, owner)
	l.log(err, "a room's owner stopped its countdown", "refused to stop a countdown",
		slog.String("room", id.String()), slog.String("owner", owner))
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) Restart(id match.ID, owner string) error {
	err := l.Executor.Restart(id, owner)
	l.log(err, "a room's owner restarted its countdown", "refused to restart a countdown",
		slog.String("room", id.String()), slog.String("owner", owner))
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) StartNow(id match.ID, owner string, bots int) error {
	err := l.Executor.StartNow(id, owner, bots)
	l.log(err, "a room's owner started its match now", "refused to start a match now",
		slog.String("room", id.String()), slog.String("owner", owner), slog.Int("bots", bots))
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) Configure(id match.ID, owner string, settings rules.Settings) error {
	err := l.Executor.Configure(id, owner, settings)
	l.log(err, "a room's owner changed its settings", "refused a room's settings",
		slog.String("room", id.String()), slog.String("owner", owner),
		slog.Duration("length", settings.Length), slog.Int("seats", settings.Seats),
		slog.Int("seatsPerNation", settings.SeatsPerNation), slog.String("size", string(settings.Size)))
	return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}

func (l *Logged) log(err error, done, refused string, attrs ...any) {
	if err != nil {
		l.logger.Warn(refused, append(attrs, slog.Any("error", err))...)
		return
	}
	l.logger.Info(done, attrs...)
}
