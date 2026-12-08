// Package cpratelimit is ClickPlanet's token buckets, copied and trimmed to what the chat needs: one bucket per key,
// refilled at PerSecond up to Burst, swept once full.
package cpratelimit

import (
	"context"
	"math"
	"sync"
	"time"
)

type Config struct {
	PerSecond float64

	Burst int

	SweepInterval time.Duration
}

const (
	defaultPerSecond     = 1
	defaultBurst         = 10
	defaultSweepInterval = time.Minute
)

func (c Config) withDefaults() Config {
	if c.PerSecond <= 0 {
		c.PerSecond = defaultPerSecond
	}
	if c.Burst <= 0 {
		c.Burst = defaultBurst
	}
	if c.SweepInterval <= 0 {
		c.SweepInterval = defaultSweepInterval
	}
	return c
}

func New(name string, config Config, now func() time.Time) *Limiter {
	return &Limiter{name: name, config: config.withDefaults(), now: now, buckets: map[string]*bucket{}}
}

type Limiter struct {
	name   string
	config Config
	now    func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

// Take spends one token of key's bucket, and says whether it had one.
func (l *Limiter) Take(key string) bool {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(l.config.Burst), last: now}
		l.buckets[key] = b
	}
	l.refill(b, now)
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (l *Limiter) Name() string { return l.name }

func (l *Limiter) Run(ctx context.Context) {
	ticker := time.NewTicker(l.config.SweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			l.sweep()
		case <-ctx.Done():
			return
		}
	}
}

// sweep forgets every full bucket: a new one holds as much.
func (l *Limiter) sweep() {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	for key, b := range l.buckets {
		l.refill(b, now)
		if b.tokens >= float64(l.config.Burst) {
			delete(l.buckets, key)
		}
	}
}

func (l *Limiter) refill(b *bucket, now time.Time) {
	if !now.After(b.last) {
		return
	}

	b.tokens = math.Min(b.tokens+now.Sub(b.last).Seconds()*l.config.PerSecond, float64(l.config.Burst))
	b.last = now
}
