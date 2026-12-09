//go:build testing

package push

import (
	"context"
	"maps"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
)

type InMemoryStore struct {
	mu            sync.Mutex
	subscriptions []SubscriptionSnapshot
	sends         []SendSnapshot
}

var (
	_ Store     = (*InMemoryStore)(nil)
	_ SendStore = (*InMemoryStore)(nil)
)

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{}
}

func (s *InMemoryStore) restored(keep func(SubscriptionSnapshot) bool) (Subscriptions, error) {
	var found Subscriptions
	for _, kept := range s.subscriptions {
		if !keep(kept) {
			continue
		}
		subscription, err := kept.Restore()
		if err != nil {
			return nil, err
		}
		found = append(found, subscription)
	}
	slices.SortStableFunc(found, func(a, b Subscription) int { return a.createdAt.Compare(b.createdAt) })
	return found, nil
}

func (s *InMemoryStore) SubscriptionOf(_ context.Context, endpoint Endpoint) (Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, err := s.restored(func(kept SubscriptionSnapshot) bool { return kept.Endpoint == endpoint })
	if err != nil {
		return Subscription{}, err
	}
	if len(found) == 0 {
		return Subscription{}, ErrNoSubscription
	}
	return found[0], nil
}

func (s *InMemoryStore) SubscriptionsOf(_ context.Context, account AccountID) (Subscriptions, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restored(func(kept SubscriptionSnapshot) bool { return kept.Account == account })
}

func (s *InMemoryStore) SubscriptionsOfFlag(_ context.Context, flag nations.Flag) (Subscriptions, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restored(func(kept SubscriptionSnapshot) bool { return flag != "" && kept.Flag == flag })
}

func (s *InMemoryStore) SaveSubscriptions(_ context.Context, saved ...Subscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, subscription := range saved {
		kept := subscription.TakeSnapshot()
		s.subscriptions = slices.DeleteFunc(s.subscriptions, func(earlier SubscriptionSnapshot) bool {
			return earlier.ID == kept.ID || earlier.Endpoint == kept.Endpoint
		})
		s.subscriptions = append(s.subscriptions, kept)
	}
	return nil
}

func (s *InMemoryStore) ForgetSubscriptions(_ context.Context, ids ...SubscriptionID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscriptions = slices.DeleteFunc(s.subscriptions, func(kept SubscriptionSnapshot) bool {
		return slices.Contains(ids, kept.ID)
	})
	return nil
}

func (s *InMemoryStore) ForgetSubscriptionsOf(_ context.Context, account AccountID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscriptions = slices.DeleteFunc(s.subscriptions, func(kept SubscriptionSnapshot) bool {
		return kept.Account == account
	})
	return nil
}

func (s *InMemoryStore) Subscriptions() []SubscriptionSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := slices.Clone(s.subscriptions)
	slices.SortStableFunc(kept, func(a, b SubscriptionSnapshot) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return kept
}

func (s *InMemoryStore) SaveSends(_ context.Context, saved ...Send) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, send := range saved {
		kept := send.TakeSnapshot()
		s.sends = slices.DeleteFunc(s.sends, func(earlier SendSnapshot) bool { return earlier.ID == kept.ID })
		s.sends = append(s.sends, kept)
	}
	return nil
}

func (s *InMemoryStore) SendOf(_ context.Context, id SendID) (Send, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, kept := range s.sends {
		if kept.ID == id {
			return kept.Restore()
		}
	}
	return Send{}, ErrNoSend
}

func (s *InMemoryStore) SendsOf(_ context.Context, account AccountID) ([]Send, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var found []Send
	for _, kept := range s.sends {
		if kept.Account != account || account == (AccountID{}) {
			continue
		}
		send, err := kept.Restore()
		if err != nil {
			return nil, err
		}
		found = append(found, send)
	}
	return found, nil
}

// Every send kept, by send id.
func (s *InMemoryStore) Sends() []SendSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := slices.Clone(s.sends)
	slices.SortStableFunc(kept, func(a, b SendSnapshot) int { return slices.Compare(a.ID[:], b.ID[:]) })
	return kept
}

type SequentialIDs struct {
	mu   sync.Mutex
	next byte
}

func (s *SequentialIDs) NewSubscriptionID() (SubscriptionID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	return SubscriptionID{0: 0xc, 15: s.next}, nil
}

func (s *SequentialIDs) NewSendID() (SendID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	return SendID{0: 0xd, 15: s.next}, nil
}

// The payloads sent, by endpoint; an endpoint listed in Gone the push service forgot, and one in Failing it refuses.
type RecordedPusher struct {
	mu      sync.Mutex
	sent    map[Endpoint][]byte
	Gone    map[Endpoint]bool
	Failing map[Endpoint]error
}

func (p *RecordedPusher) Push(_ context.Context, to Subscription, payload []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case p.Gone[to.endpoint]:
		return ErrGone
	case p.Failing[to.endpoint] != nil:
		return p.Failing[to.endpoint]
	}
	if p.sent == nil {
		p.sent = map[Endpoint][]byte{}
	}
	p.sent[to.endpoint] = payload
	return nil
}

func (p *RecordedPusher) Sent() map[Endpoint][]byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return maps.Clone(p.sent)
}

// A browser's keys of the right sizes, for tests.
var TestKeys = Keys{
	P256dh: "BNcRdreALRFXTkOOUHK1EtK2wtaz5Ry4YfYCA_0QTpQtUbVlUK7dqFZvBNeD7CqK0sJ6i4yaFoLx6Rp8-Ry7nTs",
	Auth:   "tBHItJI5svbpez7KI4CCXg",
}
