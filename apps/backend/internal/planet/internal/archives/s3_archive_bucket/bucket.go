package s3_archive_bucket

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

// The prefix media.clickplanet.lol does not serve: the files name accounts.
const prefix = "planet/ledger-archive/"

type Files interface {
	Write(ctx context.Context, key string, contentType string, cacheControl string, body []byte) error
}

func New(files Files) Bucket {
	return Bucket{files: files}
}

// Bucket keeps each file of the ledger's rows on R2, gzipped as the rows are written to it.
type Bucket struct {
	files Files
}

// Write keeps a span's rows, as rows writes them, under a key that sorts with the positions.
func (b Bucket) Write(
	ctx context.Context, span ledger.Span, rows func(w io.Writer) (int64, error),
) (archives.Key, int64, error) {
	var file bytes.Buffer
	zipped := gzip.NewWriter(&file)
	written, err := rows(zipped)
	if err != nil {
		return "", 0, err
	}
	if err := zipped.Close(); err != nil {
		return "", 0, fmt.Errorf("failed to gzip the rows of positions %d to %d: %w", span.From, span.Before, err)
	}
	key := fmt.Sprintf("%s%012d-%012d.jsonl.gz", prefix, span.From, span.Before)
	if err := b.files.Write(ctx, key, "application/gzip", "private, max-age=31536000, immutable", file.Bytes()); err != nil {
		return "", 0, fmt.Errorf("failed to write the rows of positions %d to %d: %w", span.From, span.Before, err)
	}
	return archives.Key(key), written, nil
}
