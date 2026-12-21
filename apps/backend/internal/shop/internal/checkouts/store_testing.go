//go:build testing

package checkouts

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

var _ Store = (*MemoryStore)(nil)

func Opened(page Page, order orders.Order) Checkout {
	kept := order.TakeSnapshot()
	return Checkout{
		id: order.Checkout(), buyer: kept.Buyer, plan: kept.Plan, session: page.Session,
		target: kept.Target, source: order.Source(), openedAt: kept.AgreedAt,
	}
}

type MemoryStore struct {
	mu       sync.Mutex
	rows     []Snapshot
	attempts []Attempt
	removed  map[orders.Target]time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{removed: make(map[orders.Target]time.Time)}
}

func (m *MemoryStore) Save(_ context.Context, checkout Checkout) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows = append(m.rows, checkout.TakeSnapshot())
	return nil
}

func (m *MemoryStore) OfTarget(_ context.Context, target orders.Target) ([]Checkout, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var opened []Checkout
	for _, row := range m.rows {
		if row.Target != target {
			continue
		}
		checkout, err := row.Restore()
		if err != nil {
			return nil, err
		}
		opened = append(opened, checkout)
	}
	return opened, nil
}

// Legacy is a page opened before the shop kept references.
func Legacy(page Page, target orders.Target, source orders.Source, at time.Time) Checkout {
	return Checkout{session: page.Session, target: target, source: source, openedAt: at}
}

func (m *MemoryStore) Outstanding(_ context.Context, buyer orders.AccountID, same []orders.Target) (Attempt, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.attempts {
		kept := a.Order.TakeSnapshot()
		if kept.Buyer == buyer && slices.Contains(same, kept.Target) {
			return a, nil
		}
	}
	return Attempt{}, nil
}

func (m *MemoryStore) PendingPayment(ctx context.Context, buyer orders.AccountID, same []orders.Target) (Attempt, error) {
	return m.Outstanding(ctx, buyer, same)
}

func (m *MemoryStore) Reserve(_ context.Context, a Attempt) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts = append(m.attempts, a)
	return nil
}

func (m *MemoryStore) Bind(_ context.Context, id orders.CheckoutID, session SessionID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, a := range m.attempts {
		if a.Order.Checkout() != id {
			continue
		}
		if a.Session == session {
			return nil
		}
		if a.Session != "" {
			break
		}
		m.attempts[i].Session = session
		m.rows = append(m.rows, Opened(Page{Session: session}, a.Order).TakeSnapshot())
		return nil
	}
	return errors.New("no reservation for this checkout")
}

func (m *MemoryStore) Retire(_ context.Context, attempt Attempt, _ time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, a := range m.attempts {
		if a.Order.Checkout() == attempt.Order.Checkout() && a.Session == attempt.Session {
			m.attempts = slices.Delete(m.attempts, i, i+1)
			return nil
		}
	}
	return errors.New("no checkout to retire")
}

func (m *MemoryStore) Owns(_ context.Context, buyer orders.AccountID, target orders.Target, id orders.CheckoutID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, row := range m.rows {
		if row.Buyer == buyer && row.Target == target && row.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *MemoryStore) Remove(_ context.Context, target orders.Target, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if at.After(m.removed[target]) {
		m.removed[target] = at
	}
	return nil
}

func (m *MemoryStore) Removed(_ context.Context, order orders.Snapshot) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	at, found := m.removed[order.Target]
	return found && !order.AgreedAt.After(at), nil
}
