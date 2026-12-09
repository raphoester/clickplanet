package chatv1controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	chatv1 "github.com/raphoester/countryclicker-backend/generated/proto/chat/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/feed"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpctx"
)

const (
	// Well under Cloudflare's ~125s idle cut on a silent stream.
	DefaultHeartbeat = 30 * time.Second
	appendTimeout    = 5 * time.Second
)

var (
	// ErrUnknownCaller is the callers' answer to a call whose token names no guest.
	ErrUnknownCaller = errors.New("the call's token names no guest")
	// ErrNoRoom is the members' answer for a room the server does not hold.
	ErrNoRoom = errors.New("no such room")
	// ErrNotMember is the members' answer for a guest with no seat in the room, or one kicked from it.
	ErrNotMember = errors.New("the guest has no seat in the room")

	ErrTooManyMessages = errors.New("too many messages")
	ErrTooManyReports  = errors.New("too many reports")
	ErrTooManyReads    = errors.New("too many reads of the history")
)

type Caller struct {
	Guest message.Guest
	Name  string
}

type Callers interface {
	CallerOf(ctx context.Context, header http.Header) (Caller, error)
}

type Members interface {
	// The match the guest is in, in room, with how many guests it has.
	MemberOf(room message.Room, guest message.Guest) (uuid.UUID, int, error)
}

// Steps hears a guest's message, for the funnel. It must not block.
type Steps interface {
	Sent(guest message.Guest, match uuid.UUID, humans int, at time.Time)
}

type Service struct {
	Callers   Callers
	Members   Members
	Steps     Steps
	Store     message.Store
	Feed      *feed.Feed
	Limits    message.Limits
	Window    message.Window
	Now       func() time.Time
	Heartbeat time.Duration
}

var _ chatv1connect.ChatServiceHandler = Service{}

func NewRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, ErrTooManyMessages, chatv1connect.ChatServiceSendMessageProcedure)
}

func NewReportRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, ErrTooManyReports, chatv1connect.ChatServiceReportMessageProcedure)
}

func NewHistoryRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, ErrTooManyReads, chatv1connect.ChatServiceGetHistoryProcedure)
}

func (s Service) SendMessage(
	ctx context.Context,
	req *connect.Request[chatv1.SendMessageRequest],
) (*connect.Response[chatv1.SendMessageResponse], error) {
	caller, err := s.caller(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	room, err := message.ParseRoom(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	match, humans, err := s.Members.MemberOf(room, caller.Guest)
	if err != nil {
		return nil, refusal(err)
	}
	now := s.Now()
	m, err := message.New(message.ID(uuid.New()), room, caller.Guest, caller.Name, req.Msg.GetText(), now, s.Limits)
	if err != nil {
		// Never why: nobody tunes a spelling against the list.
		return nil, connect.NewError(connect.CodeInvalidArgument, message.ErrInvalidMessage)
	}
	snapshot := m.TakeSnapshot()
	appendCtx, cancel := context.WithTimeout(ctx, appendTimeout)
	defer cancel()
	if err := s.Store.Append(appendCtx, message.Record{
		Message: snapshot, IP: cpctx.GetSourceIP(ctx), UserAgent: req.Header().Get("User-Agent"),
	}); err != nil {
		return nil, err //nolint:wrapcheck // the store names it.
	}
	s.Feed.Publish(feed.MessageSent(snapshot))
	s.Steps.Sent(caller.Guest, match, humans, now)
	return connect.NewResponse(&chatv1.SendMessageResponse{Message: messageOf(snapshot, caller.Guest)}), nil
}

func (s Service) GetHistory(
	ctx context.Context,
	req *connect.Request[chatv1.GetHistoryRequest],
) (*connect.Response[chatv1.GetHistoryResponse], error) {
	caller, err := s.caller(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	room, err := message.ParseRoom(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	history, err := s.Store.History(ctx, room, s.Window.Since(s.Now()), s.Window.Size())
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names it.
	}
	response := &chatv1.GetHistoryResponse{Messages: make([]*chatv1.ChatMessage, len(history))}
	for i, m := range history {
		response.Messages[i] = messageOf(m, caller.Guest)
	}
	return connect.NewResponse(response), nil
}

func (s Service) ListenForMessages(
	ctx context.Context,
	req *connect.Request[chatv1.ListenForMessagesRequest],
	stream *connect.ServerStream[chatv1.ChatEvent],
) error {
	caller, err := s.caller(ctx, req.Header())
	if err != nil {
		return err
	}
	room, err := message.ParseRoom(req.Msg.GetMatchId())
	if err != nil {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	updates, stop := s.Feed.Listen(room)
	defer stop()

	heartbeat := s.Heartbeat
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	// The first answer goes at once: the page knows its stream is open.
	if err := stream.Send(&chatv1.ChatEvent{Event: &chatv1.ChatEvent_Heartbeat{Heartbeat: &chatv1.Heartbeat{}}}); err != nil {
		return err //nolint:wrapcheck // the stream is gone.
	}
	for {
		var event *chatv1.ChatEvent
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			event = &chatv1.ChatEvent{Event: &chatv1.ChatEvent_Heartbeat{Heartbeat: &chatv1.Heartbeat{}}}
		case update, open := <-updates:
			if !open {
				return nil
			}
			event = eventOf(update, caller.Guest)
		}
		if err := stream.Send(event); err != nil {
			return err //nolint:wrapcheck // the stream is gone.
		}
	}
}

func (s Service) ReportMessage(
	ctx context.Context,
	req *connect.Request[chatv1.ReportMessageRequest],
) (*connect.Response[chatv1.ReportMessageResponse], error) {
	caller, err := s.caller(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := message.ParseID(req.Msg.GetMessageId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	_, err = s.Store.Report(ctx, message.Report{Message: id, Reporter: caller.Guest, At: s.Now()})
	if errors.Is(err, message.ErrNotKept) {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names it.
	}
	return connect.NewResponse(&chatv1.ReportMessageResponse{}), nil
}

func (s Service) caller(ctx context.Context, header http.Header) (Caller, error) {
	caller, err := s.Callers.CallerOf(ctx, header)
	if errors.Is(err, ErrUnknownCaller) {
		return Caller{}, connect.NewError(connect.CodeUnauthenticated, err)
	}
	if err != nil {
		return Caller{}, fmt.Errorf("failed to read the caller: %w", err)
	}
	return caller, nil
}

func refusal(err error) error {
	switch {
	case errors.Is(err, ErrNoRoom):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, ErrNotMember):
		return connect.NewError(connect.CodePermissionDenied, err)
	}
	return err
}

func eventOf(update feed.Update, caller message.Guest) *chatv1.ChatEvent {
	if removed, ok := update.Removed(); ok {
		return &chatv1.ChatEvent{Event: &chatv1.ChatEvent_MessageRemoved{
			MessageRemoved: &chatv1.MessageRemoved{MessageId: removed.String()},
		}}
	}
	m, _ := update.Message()
	return &chatv1.ChatEvent{Event: &chatv1.ChatEvent_Message{Message: messageOf(m, caller)}}
}

func messageOf(m message.Snapshot, caller message.Guest) *chatv1.ChatMessage {
	return &chatv1.ChatMessage{
		Id:     m.ID.String(),
		SentAt: timestamppb.New(m.SentAt),
		Guest:  m.Sender.String(),
		Name:   m.Name,
		Text:   m.Text,
		Mine:   m.Sender == caller,
	}
}
