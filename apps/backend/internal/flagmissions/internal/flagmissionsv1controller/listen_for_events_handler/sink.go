package listen_for_events_handler

import (
	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/flagmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/listen_for_events_usecase"
)

type EventStream interface {
	Send(event *flagmissionsv1.FlagMissionEvent) error
}

func NewSink(stream EventStream) Sink {
	return Sink{stream: stream}
}

type Sink struct {
	stream EventStream
}

var _ listen_for_events_usecase.Sink = Sink{}

func (s Sink) SendFlagMission(mission get_flag_mission_usecase.Out) error {
	encoded, err := flagmessage.Answer(mission.Flag)
	if err != nil {
		return err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}

	return s.stream.Send(&flagmissionsv1.FlagMissionEvent{Event: &flagmissionsv1.FlagMissionEvent_FlagMission{FlagMission: encoded}})
}

func (s Sink) SendHeartbeat() error {
	return s.stream.Send(&flagmissionsv1.FlagMissionEvent{Event: &flagmissionsv1.FlagMissionEvent_Heartbeat{Heartbeat: &flagmissionsv1.Heartbeat{}}})
}
