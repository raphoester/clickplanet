package s3_replay_bucket

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
)

const (
	prefix       = "gamemaster/season-replays/"
	contentType  = "application/gzip"
	cacheControl = "private, max-age=31536000, immutable"
)

func New(files *cps3.Bucket) *Bucket {
	return &Bucket{files: files}
}

// Bucket keeps each part's snapshot as GetSeasonReplay answers it: its protobuf, gzipped. The backend alone reads it.
type Bucket struct {
	files *cps3.Bucket
}

func keyOf(part replays.Part) string {
	if part.Finale {
		return fmt.Sprintf("%sseason-%d-finale.pb.gz", prefix, part.Season)
	}
	return fmt.Sprintf("%sseason-%d.pb.gz", prefix, part.Season)
}

func (b *Bucket) Write(ctx context.Context, part replays.Part, history *planetv1.MapHistory) (replays.Key, error) {
	answer, err := proto.Marshal(&gamemasterv1.GetSeasonReplayResponse{History: history})
	if err != nil {
		return "", fmt.Errorf("failed to encode the replay of season %d: %w", part.Season, err)
	}
	var gzipped bytes.Buffer
	writer := gzip.NewWriter(&gzipped)
	if _, err := writer.Write(answer); err != nil {
		return "", fmt.Errorf("failed to gzip the replay of season %d: %w", part.Season, err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to gzip the replay of season %d: %w", part.Season, err)
	}
	key := keyOf(part)
	if err := b.files.Write(ctx, key, contentType, cacheControl, gzipped.Bytes()); err != nil {
		return "", fmt.Errorf("failed to write the replay of season %d: %w", part.Season, err)
	}
	return replays.Key(key), nil
}

func (b *Bucket) Open(ctx context.Context, key replays.Key) (replays.Snapshot, error) {
	opened, err := b.files.Open(ctx, string(key))
	if errors.Is(err, cps3.ErrNotFound) {
		return replays.Snapshot{}, fmt.Errorf("%w: %s is not in the bucket", replays.ErrNotBuilt, key)
	}
	if err != nil {
		return replays.Snapshot{}, fmt.Errorf("failed to open the replay %s: %w", key, err)
	}
	return replays.Snapshot{Gzipped: opened.Body, Size: opened.Size}, nil
}
