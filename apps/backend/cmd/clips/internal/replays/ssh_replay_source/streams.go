package ssh_replay_source

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/replays"
	clipsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1/clipsv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
)

type Streams struct {
	*Source
	console  connect.HTTPClient
	internal connect.HTTPClient
}

const (
	consoleURL  = "http://127.0.0.1:8081"
	internalURL = "http://127.0.0.1:8082"
)

func (s *Source) WithStreams() *Streams {
	return &Streams{
		Source:   s,
		console:  tunnel{s, "docker exec -i cp-backend nc 127.0.0.1 8081"},
		internal: tunnel{s, "docker exec -i cp-backend nc 127.0.0.1 8082"},
	}
}

type tunnel struct {
	source  *Source
	command string
}

func (t tunnel) Do(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(req.Context(), 8*time.Minute)
	defer cancel()
	var complained bytes.Buffer
	call := t.source.command(ctx, t.command)
	output, err := call.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to open the response pipe: %w", err)
	}
	call.Stderr = &complained
	input, err := call.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to open the request pipe: %w", err)
	}
	if err := call.Start(); err != nil {
		return nil, fmt.Errorf("failed to start ssh: %w", err)
	}
	request := req.Clone(ctx)
	request.Close = true
	request.Header.Del("Connect-Accept-Encoding")
	if err := request.Write(input); err != nil {
		cancel()
		_ = call.Wait()
		return nil, fmt.Errorf("failed to send a stream request: %w", err)
	}
	response, err := http.ReadResponse(bufio.NewReader(output), req)
	if err != nil {
		cancel()
		_ = call.Wait()
		return nil, fmt.Errorf("failed to read the stream response: %w: %s", err, strings.TrimSpace(complained.String()))
	}
	body, readErr := io.ReadAll(response.Body)
	_ = response.Body.Close()
	_ = input.Close()
	if err := call.Wait(); err != nil {
		return nil, fmt.Errorf("ssh failed: %w: %s", err, strings.TrimSpace(complained.String()))
	}
	if readErr != nil {
		return nil, fmt.Errorf("failed to read the stream body: %w", readErr)
	}
	response.Body = io.NopCloser(bytes.NewReader(body))
	return response, nil
}

func receive[T any](stream *connect.ServerStreamForClient[T], err error, accept func(*T)) error {
	if err != nil {
		return err
	}
	defer func() { _ = stream.Close() }()
	received := false
	for stream.Receive() {
		received = true
		accept(stream.Msg())
	}
	if err := stream.Err(); err != nil {
		if received {
			return fmt.Errorf("incomplete stream: %w", err)
		}
		return fmt.Errorf("stream unavailable: %w", err)
	}
	if !received {
		return errors.New("empty stream")
	}
	return nil
}

func (s *Streams) Replay(ctx context.Context, window replays.Window) (replays.Replay, error) {
	client := planetv1connect.NewAdminServiceClient(s.console, consoleURL)
	stream, err := client.StreamReplay(ctx, connect.NewRequest(&planetv1.GetReplayRequest{
		Since: timestamppb.New(window.Since), Until: timestamppb.New(window.Until),
	}))
	var events []*planetv1.ReplayedEvent
	var replay *planetv1.GetReplayResponse
	err = receive(stream, err, func(part *planetv1.GetReplayResponse) {
		events = append(events, part.GetEvents()...)
		replay = part
	})
	if replay == nil && connect.CodeOf(err) == connect.CodeUnimplemented {
		return s.Source.Replay(ctx, window)
	}
	if err != nil {
		return replays.Replay{}, fmt.Errorf("failed to stream the replay: %w", err)
	}
	if replay.GetOpening() == nil || replay.GetSince() == nil || replay.GetUntil() == nil {
		return replays.Replay{}, errors.New("missing replay opening or window")
	}
	replay.Events = events
	document, err := protojson.Marshal(replay)
	if err != nil {
		return replays.Replay{}, fmt.Errorf("failed to write the replay: %w", err)
	}
	return replayOf(replay, document), nil
}

func (s *Streams) History(ctx context.Context, window replays.Window) (replays.History, error) {
	client := planetv1connect.NewInternalServiceClient(s.internal, internalURL)
	stream, err := client.StreamMapHistory(ctx, connect.NewRequest(&planetv1.GetMapHistoryRequest{
		Since: timestamppb.New(window.Since), Until: timestamppb.New(window.Until), Step: durationpb.New(replays.HistoryStep),
	}))
	var frames []*planetv1.MapFrame
	var history *planetv1.MapHistory
	err = receive(stream, err, func(part *planetv1.GetMapHistoryResponse) {
		history = part.GetHistory()
		frames = append(frames, history.GetFrames()...)
	})
	if history == nil && connect.CodeOf(err) == connect.CodeUnimplemented {
		return s.Source.History(ctx, window)
	}
	if err != nil {
		return replays.History{}, fmt.Errorf("failed to stream the map history: %w", err)
	}
	if history == nil || len(history.GetFrames()) != 0 || len(frames) == 0 {
		return replays.History{}, errNoHistory
	}
	history.Frames = frames
	document, err := protojson.Marshal(&planetv1.GetMapHistoryResponse{History: history})
	if err != nil {
		return replays.History{}, fmt.Errorf("failed to write the history: %w", err)
	}
	return replays.History{Document: document, Frames: len(frames), Window: window}, nil
}

func (s *Streams) Cast(ctx context.Context, window replays.Window) (replays.Cast, error) {
	client := clipsv1connect.NewAdminServiceClient(s.console, consoleURL)
	stream, err := client.StreamCast(ctx, connect.NewRequest(&clipsv1.MakeCastRequest{
		Since: timestamppb.New(window.Since), Until: timestamppb.New(window.Until),
	}))
	var takes []*clipsv1.CastTake
	var ranked *clipsv1.StreamCastResponse
	err = receive(stream, err, func(part *clipsv1.StreamCastResponse) {
		takes = append(takes, part.GetTakes()...)
		ranked = part
	})
	if ranked == nil && connect.CodeOf(err) == connect.CodeUnimplemented {
		return s.Source.Cast(ctx, window)
	}
	if err != nil {
		return replays.Cast{}, fmt.Errorf("failed to stream the cast: %w", err)
	}
	cast, numbers := ranked.GetCast(), ranked.GetFighterNumbers()
	if cast.GetId() == "" || len(numbers) != len(cast.GetFighters()) {
		return replays.Cast{}, errors.New("missing cast or fighter numbers")
	}
	for _, take := range takes {
		slot := take.GetFighter()
		if slot == 0 || int(slot) > len(numbers) {
			return replays.Cast{}, errors.New("unknown fighter in the cast")
		}
		take.Fighter = numbers[slot-1]
	}
	cast.Takes = takes
	return castOf(cast)
}
