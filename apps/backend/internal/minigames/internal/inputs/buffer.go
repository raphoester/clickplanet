package inputs

import (
	"math"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

const (
	onlineFor = time.Second
	maxHeld   = 15
	maxDepth  = 5
	window    = 60
	maxQueued = 60
	maxGap    = 3
)

type Kind[C any] interface {
	Seq(command C) uint32
	Fill(previous C, seq uint32) (C, bool)
	Drop(queue []C) int
}

type Policy[C any] interface {
	Receive(commands []C, now time.Time)
	Next(now time.Time, catchUp bool) Turn[C]
	Ack() uint32
	Lag() minigame.Lag
}

type Turn[C any] struct {
	Hold     bool
	Commands []C
}

type Buffer[C any] struct {
	kind     Kind[C]
	queue    []C
	previous C
	ack      uint32
	last     uint32
	heard    bool
	heardAt  time.Time
	calledAt time.Time
	run      int
	debt     int
	depth    int
	starved  int
	spare    int
	windowAt int
	lag      minigame.Lag
	playing  bool
}

var _ Policy[int] = (*Buffer[int])(nil)

func New[C any](kind Kind[C], now time.Time) *Buffer[C] {
	return &Buffer[C]{kind: kind, heardAt: now, spare: math.MaxInt}
}

func (b *Buffer[C]) Ack() uint32 { return b.ack }

func (b *Buffer[C]) Last() uint32 { return b.last }

func (b *Buffer[C]) Lag() minigame.Lag { return b.lag }

func (b *Buffer[C]) Receive(commands []C, now time.Time) {
	b.heardAt = now
	if len(commands) == 0 {
		return
	}
	if !b.calledAt.IsZero() {
		b.lag.Gap = max(b.lag.Gap, now.Sub(b.calledAt))
	}
	b.calledAt = now
	for _, c := range commands {
		seq := b.kind.Seq(c)
		if b.heard && seq <= b.last {
			continue
		}
		if b.heard && seq-b.last-1 <= maxGap {
			for missing := b.last + 1; missing < seq; missing++ {
				if filled, ok := b.kind.Fill(b.previous, missing); ok {
					b.push(filled)
				}
			}
		}
		b.push(c)
		b.previous, b.last, b.heard = c, seq, true
	}
}

func (b *Buffer[C]) push(c C) {
	if len(b.queue) >= maxQueued {
		drop := b.kind.Drop(b.queue)
		b.queue = append(b.queue[:drop], b.queue[drop+1:]...)
	}
	b.queue = append(b.queue, c)
}

func (b *Buffer[C]) Next(now time.Time, catchUp bool) Turn[C] {
	if !b.playing {
		b.playing = true
		if now.After(b.heardAt) {
			b.heardAt = now
		}
	}
	if b.windowAt++; b.windowAt >= window {
		if b.starved >= 2 {
			b.depth = min(maxDepth, b.depth+1)
		} else if b.spare >= 2 && b.depth > 0 {
			b.depth--
		}
		b.windowAt, b.starved, b.spare = 0, 0, math.MaxInt
	}
	if len(b.queue) == 0 {
		b.starved++
		if b.run < maxHeld && now.Sub(b.heardAt) < onlineFor {
			b.run++
			b.debt++
			b.lag.Late++
			return Turn[C]{Hold: true}
		}
		b.lag.Missed++
		return Turn[C]{}
	}
	b.run = 0
	played := []C{b.pop()}
	b.spare = min(b.spare, len(b.queue))
	if catchUp && len(b.queue) > b.depth && (b.debt > 0 || len(b.queue) > b.depth+2) {
		played = append(played, b.pop())
		b.debt = max(0, b.debt-1)
	}
	return Turn[C]{Commands: played}
}

func (b *Buffer[C]) pop() C {
	c := b.queue[0]
	b.queue = b.queue[1:]
	b.ack = b.kind.Seq(c)
	return c
}
