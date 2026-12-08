package flag_mission_done_subscriber

import (
	"context"
	"errors"
	"fmt"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Poster interface {
	Post(ctx context.Context, line lines.Line) error
}

func New(poster Poster) Subscriber {
	return Subscriber{poster: poster}
}

type Subscriber struct {
	poster Poster
}

var _ cpredis.Handler[*flagmissionsv1.FlagMissionDone] = Subscriber{}

var (
	errNoTime = errors.New("the flag mission has no time")
	errNoFlag = errors.New("the flag mission has no flag")
)

func (s Subscriber) Handle(ctx context.Context, event *flagmissionsv1.FlagMissionDone) error {
	if err := event.GetDoneAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}
	if event.GetFlag() == "" {
		return errNoFlag
	}
	id, err := lines.FlagMissionIDOf(event.GetMission().GetId())
	if err != nil {
		return err //nolint:wrapcheck // FlagMissionIDOf named it.
	}

	line, err := missionOf(id, event).Line(event.GetDoneAt().AsTime())
	if err != nil {
		return err //nolint:wrapcheck // Line named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.poster.Post(ctx, line) //nolint:wrapcheck // the poster named it.
}

// A kind the chat does not know is still told, as a mission done.
func missionOf(id lines.FlagMissionID, event *flagmissionsv1.FlagMissionDone) lines.FlagMission {
	mission := event.GetMission()
	done := lines.FlagMissionOf(id, event.GetFlag(), mission.GetPoints())
	switch kind := mission.GetKind().(type) {
	case *flagmissionsv1.FlagMission_TakeIn:
		return done.TakingIn(kind.TakeIn.GetCountryId(), kind.TakeIn.GetGoal())
	case *flagmissionsv1.FlagMission_BreakShields:
		return done.BreakingShieldsOf(kind.BreakShields.GetCountryId(), kind.BreakShields.GetGoal())
	}
	return done
}
