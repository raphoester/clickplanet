//go:build testing

package notices

import (
	"context"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

var _ Inbox = (*MemoryInbox)(nil)

type MemoryInbox struct {
	mu       sync.Mutex
	kept     map[EventID]time.Time
	reversed map[payments.IntentID]time.Time
}

func NewMemoryInbox() *MemoryInbox {
	return &MemoryInbox{kept: map[EventID]time.Time{}, reversed: map[payments.IntentID]time.Time{}}
}

func (m *MemoryInbox) Keep(_ context.Context, id EventID, at time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.kept[id]; ok {
		return false, nil
	}
	m.kept[id] = at
	return true, nil
}

func (m *MemoryInbox) LockIntent(_ context.Context, intent payments.IntentID) (time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reversed[intent], nil
}

func (m *MemoryInbox) RememberReversal(_ context.Context, id EventID, intent payments.IntentID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.reversed[intent]; !ok || m.kept[id].Before(old) {
		m.reversed[intent] = m.kept[id]
	}
	return nil
}
