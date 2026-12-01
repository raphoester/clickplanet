package s3_archive_bucket_test

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/s3_archive_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3/cps3test"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestAFileIsTheRowsGzippedUnderAKeyThatSortsWithThePositions(t *testing.T) {
	files, err := cps3.New(cps3test.StartServer(t, "media").Config(), cptime.SystemClock{}, http.DefaultClient)
	require.NoError(t, err)
	bucket := s3_archive_bucket.New(files)

	key, rows, err := bucket.Write(t.Context(), ledger.Span{From: 200_000, Before: 400_000}, func(w io.Writer) (int64, error) {
		for position := range 3 {
			if _, err := fmt.Fprintf(w, "{\"position\": %d}\n", 200_000+position); err != nil {
				return 0, fmt.Errorf("failed to write a row: %w", err)
			}
		}
		return 3, nil
	})
	require.NoError(t, err)
	stored, err := files.Read(t.Context(), string(key), 1<<20)
	require.NoError(t, err)
	gunzipped, err := gzip.NewReader(bytes.NewReader(stored))
	require.NoError(t, err)
	lines, err := io.ReadAll(gunzipped)
	require.NoError(t, err)

	assert.Equal(t, archives.Key("planet/ledger-archive/000000200000-000000400000.jsonl.gz"), key)
	assert.Equal(t, int64(3), rows)
	assert.Equal(t, "{\"position\": 200000}\n{\"position\": 200001}\n{\"position\": 200002}\n", string(lines))
}
