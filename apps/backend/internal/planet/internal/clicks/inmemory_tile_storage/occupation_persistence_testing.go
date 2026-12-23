//go:build testing

package inmemory_tile_storage

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// SavedOccupation exposes only the controller payload and unacknowledged
// inputs so integration tests can independently reconstruct a restart.
func SavedOccupation(t *testing.T, data []byte) ([]byte, []uint32, uint64) {
	t.Helper()
	s, err := decodeOccupation(data)
	require.NoError(t, err)
	return s.Checkpoint, s.Impacts, s.Paid
}
