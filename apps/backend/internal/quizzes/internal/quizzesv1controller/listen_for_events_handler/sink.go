package listen_for_events_handler

import (
	"connectrpc.com/connect"

	quizzesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/quizzes/internal/quizzes/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Stream interface {
	Send(event *quizzesv1.QuizEvent) error
}

var _ Stream = (*connect.ServerStream[quizzesv1.QuizEvent])(nil)

func NewSink(stream Stream, clock cptime.Clock) Sink {
	return Sink{stream: stream, clock: clock}
}

type Sink struct {
	stream Stream
	clock  cptime.Clock
}

func (s Sink) Send(event listen_for_events_usecase.Event) error {
	if frame := frameOf(event); frame != nil {
		frame.SentAtUnixMs = s.clock.Now().UnixMilli()
		return s.stream.Send(frame)
	}
	return nil
}

func frameOf(event listen_for_events_usecase.Event) *quizzesv1.QuizEvent {
	switch {
	case event.Heartbeat:
		return &quizzesv1.QuizEvent{Event: &quizzesv1.QuizEvent_Heartbeat{Heartbeat: &quizzesv1.Heartbeat{}}}
	case event.Offer != nil:
		return &quizzesv1.QuizEvent{Event: &quizzesv1.QuizEvent_QuizOffered{QuizOffered: &quizzesv1.QuizOffered{
			Token:           event.Offer.Token,
			ExpiresAtUnixMs: event.Offer.ExpiresAt.UnixMilli(),
		}}}
	case event.Won != nil:
		return &quizzesv1.QuizEvent{Event: &quizzesv1.QuizEvent_QuizWon{QuizWon: &quizzesv1.QuizWon{
			CountryId:        event.Won.CountryID,
			SubjectCountryId: event.Won.Subject,
		}}}
	}
	return nil
}
