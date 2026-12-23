package cpcheckpoint_test

import (
	"bytes"
	"compress/zlib"
	"encoding/gob"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcheckpoint"
)

type snapshot struct {
	Format int
	State  []byte
}

func TestCheckpointRoundTrip(t *testing.T) {
	for round := range 8 {
		t.Run(string(rune('a'+round)), func(t *testing.T) {
			t.Parallel()
			want := snapshot{Format: 1, State: bytes.Repeat([]byte{byte(round)}, 65536)}
			saved, err := cpcheckpoint.Encode("test", want)
			require.NoError(t, err)
			require.Equal(t, "test", string(saved[:4]))
			data := saved[4:]
			var got snapshot
			require.NoError(t, cpcheckpoint.Decode(data, &got))
			require.Equal(t, want, got)
			require.Error(t, cpcheckpoint.Decode(data[:len(data)-1], &got))
			require.Error(t, cpcheckpoint.Decode(append(data, 0), &got))
			data[len(data)-1] ^= 1
			require.Error(t, cpcheckpoint.Decode(data, &got))
		})
	}
}

func TestCheckpointReadsOneLegacyGob(t *testing.T) {
	for _, count := range []int{1, 2} {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		enc := gob.NewEncoder(w)
		for range count {
			require.NoError(t, enc.Encode(snapshot{Format: 1}))
		}
		require.NoError(t, w.Close())
		var got snapshot
		err := cpcheckpoint.Decode(b.Bytes(), &got)
		if count == 1 {
			require.NoError(t, err)
			require.Equal(t, 1, got.Format)
		} else {
			require.Error(t, err)
		}
	}
}
