package inmemory_ledger_storage

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func TestAMoveNeverQueuesBehindALedgerReadOrFlush(t *testing.T) {
	s := New(Config{}, NewMemoryPersistence(), nil)
	for _, busy := range []*sync.Mutex{&s.mu, &s.flushMu} {
		busy.Lock()
		err := s.AppendWith(t.Context(), clicks.WorldStage, cpatomic.FakeTransactioner{}, func(context.Context) ([]ledger.Event, error) {
			return []ledger.Event{ledger.Moving{}}, nil
		})
		busy.Unlock()
		require.ErrorIs(t, err, clicks.ErrWorldBusy)
	}
	require.Zero(t, s.Replay(func(clicks.Stage, ledger.Event) {}))
}
