package ssh_replay_source

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/replays"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
)

const (
	replaySpan = 2 * time.Hour
	pause      = 250 * time.Millisecond
)

func wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("stopped between slices: %w", ctx.Err())
	case <-time.After(pause):
		return nil
	}
}

func (s *Source) Replay(ctx context.Context, window replays.Window) (replays.Replay, error) {
	return replaySlices(ctx, window, s.replay)
}

func (s *Source) replay(ctx context.Context, window replays.Window) ([]byte, error) {
	body, err := windowOf(window)
	if err != nil {
		return nil, err
	}
	return s.ask(ctx, fmt.Sprintf(operatorTool, body, replayProcedure))
}

type readWindow func(context.Context, replays.Window) ([]byte, error)

func replaySlices(ctx context.Context, window replays.Window, read readWindow) (replays.Replay, error) {
	var joined planetv1.GetReplayResponse
	var refused error
	for since := window.Since; since.Before(window.Until); since = since.Add(replaySpan) {
		if since.After(window.Since) {
			if err := wait(ctx); err != nil {
				return replays.Replay{}, err
			}
		}
		until := since.Add(replaySpan)
		if until.After(window.Until) {
			until = window.Until
		}
		raw, err := read(ctx, replays.Window{Since: since, Until: until})
		if err != nil {
			if joined.Since == nil && strings.Contains(err.Error(), "400 Bad Request") && until.Before(window.Until) {
				refused = err
				continue
			}
			return replays.Replay{}, err
		}
		var part planetv1.GetReplayResponse
		if err := decoder.Unmarshal(raw, &part); err != nil {
			return replays.Replay{}, fmt.Errorf("the backend answered what is not a planet.v1.GetReplayResponse: %w", err)
		}
		if part.GetSince() == nil || part.GetUntil() == nil {
			return replays.Replay{}, errors.New("the backend answered a replay with no window")
		}
		if window.Until.Sub(window.Since) <= replaySpan {
			return replayOf(&part, raw), nil
		}
		start := part.GetSince().AsTime()
		if start.Before(since) || start.After(until) || !part.GetUntil().AsTime().Equal(until) {
			return replays.Replay{}, errors.New("the backend answered another replay window")
		}
		if refused != nil && !start.After(since) {
			return replays.Replay{}, refused
		}
		refused = nil
		if joined.Since == nil || start.After(since) {
			joined.Reset()
			joined.Since, joined.Opening = part.Since, part.Opening
		}
		joined.Until = part.Until
		joined.Events = append(joined.Events, part.Events...)
		for _, aside := range part.Asides {
			if len(joined.Asides) > 0 && proto.Equal(joined.Asides[len(joined.Asides)-1].GetOpenedAt(), aside.GetOpenedAt()) {
				joined.Asides[len(joined.Asides)-1] = aside
				continue
			}
			joined.Asides = append(joined.Asides, aside)
		}
		for _, era := range part.Eras {
			if len(joined.Eras) == 0 || !proto.Equal(joined.Eras[len(joined.Eras)-1], era) {
				joined.Eras = append(joined.Eras, era)
			}
		}
	}
	if joined.Since == nil {
		return replays.Replay{}, replays.ErrInvalidRequest
	}
	document, err := protojson.Marshal(&joined)
	if err != nil {
		return replays.Replay{}, fmt.Errorf("failed to join the replay: %w", err)
	}
	return replayOf(&joined, document), nil
}

func replayOf(replay *planetv1.GetReplayResponse, document []byte) replays.Replay {
	return replays.Replay{Document: document, Events: len(replay.GetEvents()), Window: replays.Window{Since: replay.GetSince().AsTime(), Until: replay.GetUntil().AsTime()}}
}

func (s *Source) history(ctx context.Context, window replays.Window) ([]byte, error) {
	body, err := json.Marshal(map[string]string{
		"since": window.Since.UTC().Format(time.RFC3339Nano),
		"until": window.Until.UTC().Format(time.RFC3339Nano),
		"step":  fmt.Sprintf("%ds", int64(replays.HistoryStep/time.Second)),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to encode the request: %w", err)
	}
	return s.ask(ctx, fmt.Sprintf(internalTool, body, historyProcedure))
}

func (s *Source) History(ctx context.Context, window replays.Window) (replays.History, error) {
	return historySlices(ctx, window, s.history)
}

func historySlices(ctx context.Context, window replays.Window, read readWindow) (replays.History, error) {
	const day = 24 * replays.HistoryStep
	span := max(day, ((window.Until.Sub(window.Since)-1)/(3*day)+1)*day)
	joined := &planetv1.MapHistory{}
	for since := window.Since; since.Before(window.Until); since = since.Add(span) {
		if since.After(window.Since) {
			if err := wait(ctx); err != nil {
				return replays.History{}, err
			}
		}
		until := since.Add(span)
		if until.After(window.Until) {
			until = window.Until
		}
		raw, err := read(ctx, replays.Window{Since: since, Until: until})
		if err != nil {
			return replays.History{}, err
		}
		var response planetv1.GetMapHistoryResponse
		if err := decoder.Unmarshal(raw, &response); err != nil {
			return replays.History{}, fmt.Errorf("the backend answered what is not a planet.v1.GetMapHistoryResponse: %w", err)
		}
		part := response.GetHistory()
		if part == nil {
			return replays.History{}, errNoHistory
		}
		if window.Until.Sub(window.Since) <= span {
			return replays.History{Document: raw, Frames: len(part.Frames), Window: window}, nil
		}
		if len(part.Frames) < 2 || !part.Frames[0].GetAt().AsTime().Equal(since) || !part.Frames[len(part.Frames)-1].GetAt().AsTime().Equal(until) {
			return replays.History{}, errNoHistory
		}
		joinHistory(joined, part)
	}
	slices.SortFunc(joined.Hits, compareHits)
	hits := joined.Hits[:0]
	for _, hit := range joined.Hits {
		if len(hits) > 0 && compareHits(hits[len(hits)-1], hit) == 0 {
			hits[len(hits)-1].Hits += hit.Hits
		} else {
			hits = append(hits, hit)
		}
	}
	joined.Hits = hits
	document, err := protojson.Marshal(&planetv1.GetMapHistoryResponse{History: joined})
	if err != nil {
		return replays.History{}, fmt.Errorf("failed to join the history: %w", err)
	}
	return replays.History{Document: document, Frames: len(joined.Frames), Window: window}, nil
}

func compareHits(a, b *planetv1.TileHits) int {
	return cmp.Or(cmp.Compare(a.GetEra(), b.GetEra()), cmp.Compare(a.GetTile(), b.GetTile()))
}

func joinHistory(joined, part *planetv1.MapHistory) {
	offset := len(joined.Eras)
	if len(joined.Frames) > 0 {
		switch {
		case offset > 0 && len(part.Eras) > 0 && !proto.Equal(joined.Eras[offset-1], part.Eras[0]):
			joined.Frames = joined.Frames[:len(joined.Frames)-1]
		case offset > 0:
			part.Frames = part.Frames[1:]
			part.Eras = part.Eras[1:]
			offset--
		case offset == 0:
			part.Frames = part.Frames[1:]
		}
	}
	for _, hit := range part.Hits {
		hit.Era += uint32(offset)
	}
	joined.Frames = append(joined.Frames, part.Frames...)
	joined.Eras = append(joined.Eras, part.Eras...)
	joined.Hits = append(joined.Hits, part.Hits...)
}
