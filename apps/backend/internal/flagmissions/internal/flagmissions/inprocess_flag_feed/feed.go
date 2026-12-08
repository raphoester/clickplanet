package inprocess_flag_feed

import (
	"context"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Feed struct {
	mu          sync.Mutex
	subscribers map[flagmissions.AccountID]*cpcolls.Set[chan struct{}]
}

func New() *Feed {
	return &Feed{subscribers: map[flagmissions.AccountID]*cpcolls.Set[chan struct{}]{}}
}

// One slot: changes told while a stream reads the flag mission are one more read, not one each.
func (f *Feed) Subscribe(ctx context.Context, account flagmissions.AccountID) <-chan struct{} {
	changed := make(chan struct{}, 1)

	f.mu.Lock()
	if f.subscribers[account] == nil {
		f.subscribers[account] = cpcolls.NewSet[chan struct{}]()
	}
	f.subscribers[account].Add(changed)
	f.mu.Unlock()

	go func() {
		<-ctx.Done()

		f.mu.Lock()
		defer f.mu.Unlock()
		f.subscribers[account].Delete(changed)
		if f.subscribers[account].Empty() {
			delete(f.subscribers, account)
		}
		close(changed)
	}()

	return changed
}

func (f *Feed) Publish(account flagmissions.AccountID) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.subscribers[account].ForEach(func(subscriber chan struct{}) {
		select {
		case subscriber <- struct{}{}:
		default:
		}
	})
}
