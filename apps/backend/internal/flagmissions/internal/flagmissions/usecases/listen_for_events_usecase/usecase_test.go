package listen_for_events_usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/inprocess_flag_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/listen_for_events_usecase"
)

var ada = flagmissions.AccountID{15: 1}

type countingDays struct {
	mu    sync.Mutex
	reads []flagmissions.AccountID
	err   error
}

func (d *countingDays) Execute(_ context.Context, in get_flag_mission_usecase.In) (get_flag_mission_usecase.Out, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.reads = append(d.reads, in.Account)
	return get_flag_mission_usecase.Out{}, d.err
}

type recordingSink struct {
	mu         sync.Mutex
	days       int
	heartbeats int
	err        error
}

func (s *recordingSink) SendFlagMission(get_flag_mission_usecase.Out) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.days++
	return s.err
}

func (s *recordingSink) SendHeartbeat() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.heartbeats++
	return s.err
}

func (s *recordingSink) sent() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.days, s.heartbeats
}

func listen(
	ctx context.Context, feed *inprocess_flag_feed.Feed, days *countingDays, sink *recordingSink, heartbeat, gap time.Duration,
) <-chan error {
	done := make(chan error, 1)
	go func() { done <- listen_for_events_usecase.New(feed, days, heartbeat, gap).Execute(ctx, ada, sink) }()
	return done
}

func TestTheDayIsSentAtOnceThenAgainAtEachChange(t *testing.T) {
	feed := inprocess_flag_feed.New()
	days, sink := &countingDays{}, &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, days, sink, time.Hour, 0)

	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 1 }, time.Second, time.Millisecond)
	feed.Publish(ada)
	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 2 }, time.Second, time.Millisecond)
	cancel()

	require.NoError(t, <-done)
	assert.Equal(t, []flagmissions.AccountID{ada, ada}, days.reads)
}

func TestAnotherAccountsChangeSendsNothing(t *testing.T) {
	feed := inprocess_flag_feed.New()
	days, sink := &countingDays{}, &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, days, sink, time.Hour, 0)

	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 1 }, time.Second, time.Millisecond)
	feed.Publish(flagmissions.AccountID{15: 2})
	time.Sleep(20 * time.Millisecond)
	cancel()

	require.NoError(t, <-done)
	sent, _ := sink.sent()
	assert.Equal(t, 1, sent)
}

func TestChangesWithinTheGapAreOneDay(t *testing.T) {
	feed := inprocess_flag_feed.New()
	days, sink := &countingDays{}, &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, days, sink, time.Hour, 100*time.Millisecond)

	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 1 }, time.Second, time.Millisecond)
	for range 5 {
		feed.Publish(ada)
		time.Sleep(10 * time.Millisecond)
	}
	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 2 }, time.Second, time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	cancel()

	require.NoError(t, <-done)
	sent, _ := sink.sent()
	assert.Equal(t, 2, sent, "five takes in 50 ms, then one day once the gap is over")
}

func TestAQuietStreamGetsHeartbeats(t *testing.T) {
	feed := inprocess_flag_feed.New()
	sink := &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, &countingDays{}, sink, time.Millisecond, 0)

	require.Eventually(t, func() bool { _, beats := sink.sent(); return beats >= 2 }, time.Second, time.Millisecond)
	cancel()

	require.NoError(t, <-done)
}

func TestAFailedReadEndsTheStream(t *testing.T) {
	failed := errors.New("postgres is gone")

	err := <-listen(t.Context(), inprocess_flag_feed.New(), &countingDays{err: failed}, &recordingSink{}, time.Hour, 0)

	require.ErrorIs(t, err, failed)
}

func TestASinkFailureEndsTheStream(t *testing.T) {
	gone := errors.New("the stream is gone")

	err := <-listen(t.Context(), inprocess_flag_feed.New(), &countingDays{}, &recordingSink{err: gone}, time.Hour, 0)

	require.ErrorIs(t, err, gone)
}
