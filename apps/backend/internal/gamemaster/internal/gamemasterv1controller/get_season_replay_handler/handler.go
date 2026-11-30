package get_season_replay_handler

import (
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
)

type Query interface {
	Snapshot(ctx context.Context, part replays.Part) (replays.Snapshot, error)
}

const (
	maxAge           = 24 * 60 * 60
	mostRequestBytes = 1 << 10
	protoContentType = "application/proto"
)

var ErrUnreadableRequest = errors.New("GetSeasonReplay reads a GetSeasonReplayRequest as protobuf, uncompressed")

func New(query Query, logger *slog.Logger) GetSeasonReplayHandler {
	return GetSeasonReplayHandler{query: query, errors: connect.NewErrorWriter(), logger: logger}
}

// GetSeasonReplayHandler speaks Connect's unary protocol itself, to copy a snapshot through as it comes.
type GetSeasonReplayHandler struct {
	gamemasterv1connect.UnimplementedGamemasterServiceHandler

	query  Query
	errors *connect.ErrorWriter
	logger *slog.Logger
}

func (h GetSeasonReplayHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	asked, err := requestOf(r)
	if err != nil {
		h.refuse(w, r, connect.NewError(connect.CodeInvalidArgument, err))
		return
	}
	snapshot, err := h.query.Snapshot(r.Context(), replays.Part{Season: season.Number(asked.GetSeason()), Finale: asked.GetFinale()})
	switch {
	case errors.Is(err, replays.ErrNotBuilt):
		h.refuse(w, r, connect.NewError(connect.CodeNotFound, err))
		return
	case err != nil:
		h.fail(w, r, err)
		return
	}
	defer func() { _ = snapshot.Gzipped.Close() }()

	gzipped := takesGzip(r.Header)
	var body io.Reader = snapshot.Gzipped
	if !gzipped {
		gunzipped, err := gzip.NewReader(snapshot.Gzipped)
		if err != nil {
			h.fail(w, r, fmt.Errorf("failed to gunzip a season's replay: %w", err))
			return
		}
		body = gunzipped
	}
	header := w.Header()
	header.Set("Content-Type", protoContentType)
	header.Set("Cache-Control", fmt.Sprintf("public, max-age=%d, s-maxage=%d", maxAge, maxAge))
	header.Add("Vary", "Accept-Encoding")
	if gzipped {
		header.Set("Content-Encoding", "gzip")
		if snapshot.Size >= 0 {
			header.Set("Content-Length", strconv.FormatInt(snapshot.Size, 10))
		}
	}
	if _, err := io.Copy(w, body); err != nil && r.Context().Err() == nil {
		h.logger.Warn("failed to send a season's replay", slog.Uint64("season", uint64(asked.GetSeason())),
			slog.Bool("finale", asked.GetFinale()), slog.Any("error", err))
	}
}

func takesGzip(header http.Header) bool {
	for _, accepted := range strings.Split(header.Get("Accept-Encoding"), ",") {
		coding, weight, _ := strings.Cut(strings.TrimSpace(accepted), ";")
		if !strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			continue
		}
		quality, err := strconv.ParseFloat(strings.TrimPrefix(strings.TrimSpace(weight), "q="), 64)
		return weight == "" || err != nil || quality > 0
	}
	return false
}

func requestOf(r *http.Request) (*gamemasterv1.GetSeasonReplayRequest, error) {
	message, err := messageOf(r)
	if err != nil {
		return nil, err
	}
	asked := &gamemasterv1.GetSeasonReplayRequest{}
	if err := proto.Unmarshal(message, asked); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnreadableRequest, err)
	}
	return asked, nil
}

func messageOf(r *http.Request) ([]byte, error) {
	switch r.Method {
	case http.MethodGet:
		query := r.URL.Query()
		if query.Get("encoding") != "proto" || !identity(query.Get("compression")) {
			return nil, ErrUnreadableRequest
		}
		if query.Get("base64") != "1" {
			return []byte(query.Get("message")), nil
		}
		message, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(query.Get("message"), "="))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrUnreadableRequest, err)
		}
		return message, nil
	case http.MethodPost:
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != protoContentType || !identity(r.Header.Get("Content-Encoding")) {
			return nil, ErrUnreadableRequest
		}
		message, err := io.ReadAll(io.LimitReader(r.Body, mostRequestBytes+1))
		if err != nil || len(message) > mostRequestBytes {
			return nil, ErrUnreadableRequest
		}
		return message, nil
	default:
		return nil, fmt.Errorf("%w: %s is neither a GET nor a POST", ErrUnreadableRequest, r.Method)
	}
}

func identity(coding string) bool {
	return coding == "" || coding == "identity"
}

func (h GetSeasonReplayHandler) refuse(w http.ResponseWriter, r *http.Request, err error) {
	_ = h.errors.Write(w, r, err)
}

// fail answers what is not the caller's fault as the error net does: logged once, its cause stripped.
func (h GetSeasonReplayHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.Error("rpc failed", slog.String("procedure", gamemasterv1connect.GamemasterServiceGetSeasonReplayProcedure),
		slog.Any("error", err))
	h.refuse(w, r, connect.NewError(connect.CodeInternal, errors.New("internal error")))
}
