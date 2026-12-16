package inputs

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

type command struct {
	seq  uint32
	want float64
}

type plain struct{}

func (plain) Seq(c command) uint32 { return c.seq }

func (plain) Fill(previous command, seq uint32) (command, bool) {
	return command{seq: seq, want: previous.want}, true
}

func (plain) Drop([]command) int { return 0 }

var at = time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC)

func seqs(commands []command) []uint32 {
	out := make([]uint32, len(commands))
	for k, c := range commands {
		out[k] = c.seq
	}
	return out
}

func TestTheQueueKeepsTheNewestCommands(t *testing.T) {
	b := New[command](plain{}, at)
	for seq := uint32(1); seq <= maxQueued+5; seq++ {
		b.Receive([]command{{seq: seq}}, at)
	}
	queue := b.Queue()
	require.Len(t, queue, maxQueued)
	assert.Equal(t, uint32(6), queue[0].seq)
	assert.Equal(t, uint32(maxQueued+5), b.Last())
}

func TestARepeatedOrOlderCommandIsDropped(t *testing.T) {
	b := New[command](plain{}, at)
	b.Receive([]command{{seq: 1}, {seq: 2}}, at)
	b.Receive([]command{{seq: 2}, {seq: 1}, {seq: 3}}, at)
	assert.Equal(t, []uint32{1, 2, 3}, seqs(b.Queue()))
}

func TestALostCommandIsPlayedWithTheHeadingBeforeIt(t *testing.T) {
	b := New[command](plain{}, at)
	b.Receive([]command{{seq: 1, want: 0.5}}, at)
	b.Receive([]command{{seq: 4, want: 2}}, at)
	assert.Equal(t, []command{{seq: 1, want: 0.5}, {seq: 2, want: 0.5}, {seq: 3, want: 0.5}, {seq: 4, want: 2}}, b.Queue())
}

func TestATakeOverJumpIsNotFilled(t *testing.T) {
	b := New[command](plain{}, at)
	b.Receive([]command{{seq: 1}}, at)
	b.Receive([]command{{seq: 301}}, at)
	assert.Equal(t, []uint32{1, 301}, seqs(b.Queue()))
}

func TestAPilotWaitingForItsCommandHoldsThenPlaysItOnItsOwnStep(t *testing.T) {
	b := New[command](plain{}, at)
	b.Receive([]command{{seq: 1}}, at)
	assert.Equal(t, []uint32{1}, seqs(b.Next(at, true).Commands))
	for range 3 {
		assert.True(t, b.Next(at, true).Hold)
	}
	b.Receive([]command{{seq: 2}, {seq: 3}, {seq: 4}, {seq: 5}}, at)
	assert.Equal(t, []uint32{2, 3}, seqs(b.Next(at, true).Commands))
	assert.Equal(t, []uint32{4, 5}, seqs(b.Next(at, true).Commands))
	assert.Equal(t, uint32(5), b.Ack())
	assert.Equal(t, minigame.Lag{Late: 3}, b.Lag())
}

func TestAPilotHoldsNoLongerThanHalfASecondInARow(t *testing.T) {
	b := New[command](plain{}, at)
	b.Receive([]command{{seq: 1}}, at)
	b.Next(at, true)
	for range maxHeld {
		assert.True(t, b.Next(at, true).Hold)
	}
	assert.Equal(t, Turn[command]{}, b.Next(at, true))
	assert.Equal(t, minigame.Lag{Late: maxHeld, Missed: 1}, b.Lag())
}

func TestTheRoundsStartCountsAsHeardThenASilentPilotFliesOn(t *testing.T) {
	b := New[command](plain{}, at.Add(-2*time.Second))
	assert.True(t, b.Next(at, true).Hold)
	assert.Equal(t, Turn[command]{}, b.Next(at.Add(onlineFor), true))
}

func TestTheLargestGapBetweenCallsIsKept(t *testing.T) {
	b := New[command](plain{}, at)
	b.Receive([]command{{seq: 1}}, at)
	b.Receive([]command{{seq: 2}}, at.Add(70*time.Millisecond))
	b.Receive([]command{{seq: 3}}, at.Add(470*time.Millisecond))
	b.Receive([]command{{seq: 4}}, at.Add(540*time.Millisecond))
	assert.Equal(t, 400*time.Millisecond, b.Lag().Gap)
}

func TestTheBufferDeepensOnAJitteryLinkAndDrainsOnASteadyOne(t *testing.T) {
	b := New[command](plain{}, at)
	seq := uint32(0)
	for tick := range 3 * window {
		if tick%3 != 2 {
			seq++
			b.Receive([]command{{seq: seq}}, at)
		}
		b.Next(at, true)
	}
	peak := b.depth
	assert.Positive(t, peak)
	for range 4 {
		seq++
		b.Receive([]command{{seq: seq}}, at)
	}
	for range 6 * window {
		for range 2 {
			seq++
			b.Receive([]command{{seq: seq}}, at)
		}
		b.Next(at, true)
		b.Next(at, true)
	}
	assert.Less(t, b.depth, peak)
}
