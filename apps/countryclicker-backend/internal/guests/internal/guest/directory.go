package guest

import (
	"context"
	"sync"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

const (
	defaultIdleFor       = 24 * time.Hour
	defaultSweepInterval = time.Hour
)

// Directory reads a guest by its token, and keeps each one it read until no call named it for a day: a guest changes
// only by its own calls, which tell the directory.
type Directory struct {
	store         Store
	clock         cptime.Clock
	idleFor       time.Duration
	sweepInterval time.Duration

	mu    sync.Mutex
	known map[Token]*kept
}

type kept struct {
	guest Guest
	seen  time.Time
}

func NewDirectory(store Store, clock cptime.Clock) *Directory {
	return &Directory{
		store:         store,
		clock:         clock,
		idleFor:       defaultIdleFor,
		sweepInterval: defaultSweepInterval,
		known:         make(map[Token]*kept),
	}
}

func (d *Directory) ByToken(ctx context.Context, token Token) (Guest, error) {
	if g, ok := d.seen(token); ok {
		return g, nil
	}
	g, err := d.store.ByToken(ctx, token)
	if err != nil {
		return Guest{}, err //nolint:wrapcheck // the store names it.
	}
	d.Remember(token, g)
	return g, nil
}

func (d *Directory) seen(token Token) (Guest, bool) {
	now := d.clock.Now()

	d.mu.Lock()
	defer d.mu.Unlock()

	k, ok := d.known[token]
	if !ok {
		return Guest{}, false
	}
	k.seen = now
	return k.guest, true
}

// Remember keeps a guest just made or renamed, so its next call reads no row.
func (d *Directory) Remember(token Token, g Guest) {
	now := d.clock.Now()

	d.mu.Lock()
	defer d.mu.Unlock()

	d.known[token] = &kept{guest: g, seen: now}
}

func (d *Directory) Name() string { return "guest directory" }

func (d *Directory) Run(ctx context.Context) {
	ticker := time.NewTicker(d.sweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			d.sweep()
		case <-ctx.Done():
			return
		}
	}
}

func (d *Directory) sweep() {
	now := d.clock.Now()

	d.mu.Lock()
	defer d.mu.Unlock()

	for token, k := range d.known {
		if now.Sub(k.seen) >= d.idleFor {
			delete(d.known, token)
		}
	}
}
