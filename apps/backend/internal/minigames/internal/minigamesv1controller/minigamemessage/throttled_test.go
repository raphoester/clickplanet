package minigamemessage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// link reads a listener's events as a phone's link does: bytesPerSecond of protobuf, and nothing at all for the stall
// after stallAt. It answers whether the stream lasted to the match's end, or the hub closed it.
func link(events <-chan live.Event, bytesPerSecond float64, stallAt, stall time.Duration) <-chan bool {
	lasted := make(chan bool, 1)
	go func() {
		start := time.Now()
		free := start
		stalled := false
		for event := range events {
			if !stalled && time.Since(start) >= stallAt {
				stalled = true
				free = free.Add(stall)
			}
			free = maxTime(free, time.Now()).Add(time.Duration(float64(proto.Size(Event(event))) / bytesPerSecond * float64(time.Second)))
			time.Sleep(time.Until(free))
			if _, ok := event.(live.MatchOver); ok {
				lasted <- true
				return
			}
		}
		lasted <- false
	}()
	return lasted
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func TestAPhoneOnASlowLinkKeepsItsStreamThroughA5v5(t *testing.T) {
	rules := planes.DefaultRules()
	rules.RoundSeconds = 8
	hub := live.NewHub()
	m := planematches.New(ohioSized{}, hub, rules, cptime.SystemClock{})
	setup := fourByFive()
	pilots := pilotsOf(setup)
	slow, stopSlow := hub.Listen(pilots[0])
	defer stopSlow()
	starved, stopStarved := hub.Listen(pilots[1])
	defer stopStarved()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	for k, account := range pilots {
		go steer(ctx, m, setup.Match, account, k)
	}

	// 1 Mbit/s is a weak 4G link; the stall is a cell handover in the middle of the match.
	onWeak4G := link(slow, 125e3, 5*time.Second, 1500*time.Millisecond)
	onHalfTheRate := link(starved, 35e3, time.Hour, 0)
	_, err := m.Play(t.Context(), setup)

	require.NoError(t, err)
	assert.True(t, <-onWeak4G, "a phone on a weak 4G link hears the match to its end")
	assert.False(t, <-onHalfTheRate, "a link slower than the match is closed, and the page reconnects to the match as it is")
}
