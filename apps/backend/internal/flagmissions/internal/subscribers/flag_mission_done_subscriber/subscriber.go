package flag_mission_done_subscriber

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var (
	ErrInvalidMission = errors.New("not a flag mission id")
	ErrNoTime         = errors.New("a flag mission done has no time")
)

type Grants interface {
	Grant(ctx context.Context, grant flagmissions.Grant) error
}

func New(grants Grants) Subscriber {
	return Subscriber{grants: grants}
}

type Subscriber struct {
	grants Grants
}

var _ cpredis.Handler[*flagmissionsv1.FlagMissionDone] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *flagmissionsv1.FlagMissionDone) error {
	id, err := uuid.Parse(event.GetMission().GetId())
	if err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidMission, event.GetMission().GetId())
	}
	if err := event.GetDoneAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", ErrNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err = s.grants.Grant(ctx, flagmissions.Grant{
		Mission: flagmissions.MissionID(id), Flag: event.GetFlag(), Points: event.GetMission().GetPoints(),
		At: event.GetDoneAt().AsTime(),
	})
	if errors.Is(err, flagmissions.ErrRefused) {
		return nil
	}
	return err //nolint:wrapcheck // the grants named it.
}
