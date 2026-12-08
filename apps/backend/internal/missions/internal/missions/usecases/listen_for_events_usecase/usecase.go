package listen_for_events_usecase

import (
	"context"
	"time"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/get_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// Must stay well under Cloudflare's ~125s idle cut, which kills a silent stream.
const DefaultHeartbeat = 30 * time.Second

const DefaultGap = time.Second

type Changes interface {
	Subscribe(ctx context.Context, account missions.AccountID) <-chan struct{}
}

type Missions interface {
	Execute(ctx context.Context, in get_missions_usecase.In) (get_missions_usecase.Out, error)
}

// The rules in force, whose change sends the missions again: a battle's set pauses them, its end plays them again.
type Rules interface {
	Watch() (<-chan cprules.Set[*missionsv1.Rules], func())
}

type Sink interface {
	SendMissions(read get_missions_usecase.Out) error
	SendHeartbeat() error
}

func New(changes Changes, reader Missions, rules Rules, heartbeat, gap time.Duration) *UseCase {
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}

	return &UseCase{changes: changes, reader: reader, rules: rules, heartbeat: heartbeat, gap: gap}
}

type UseCase struct {
	changes   Changes
	reader    Missions
	rules     Rules
	heartbeat time.Duration
	gap       time.Duration
}

// Subscribed before the first read, so a change told during it is read again.
func (u *UseCase) Execute(ctx context.Context, account missions.AccountID, sink Sink) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	changed := u.changes.Subscribe(ctx, account)
	played, stopWatching := u.rules.Watch()
	defer stopWatching()
	if err := u.send(ctx, account, sink); err != nil {
		return err
	}
	sent := time.Now()

	heartbeat := time.NewTicker(u.heartbeat)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil

		case <-heartbeat.C:
			if err := sink.SendHeartbeat(); err != nil {
				return err //nolint:wrapcheck // the stream's own error.
			}

		case <-played:
			if err := u.send(ctx, account, sink); err != nil {
				return err
			}
			sent = time.Now()

		case _, open := <-changed:
			if !open || !waitUntil(ctx, sent.Add(u.gap)) {
				return nil
			}
			// A change told during the wait is in the missions read now.
			select {
			case <-changed:
			default:
			}

			if err := u.send(ctx, account, sink); err != nil {
				return err
			}
			sent = time.Now()
		}
	}
}

func waitUntil(ctx context.Context, at time.Time) bool {
	timer := time.NewTimer(time.Until(at))
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (u *UseCase) send(ctx context.Context, account missions.AccountID, sink Sink) error {
	read, err := u.reader.Execute(ctx, get_missions_usecase.In{Account: account})
	if err != nil {
		return err //nolint:wrapcheck // the use case named it.
	}

	return sink.SendMissions(read) //nolint:wrapcheck // the stream's own error.
}
