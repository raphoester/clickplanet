package listen_for_events_usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/inprocess_missions_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/get_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/rules/parts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ada = missions.AccountID{15: 1}

type countingDays struct {
	mu    sync.Mutex
	reads []missions.AccountID
	err   error
}

func (d *countingDays) Execute(_ context.Context, in get_missions_usecase.In) (get_missions_usecase.Out, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.reads = append(d.reads, in.Account)
	return get_missions_usecase.Out{}, d.err
}

type recordingSink struct {
	mu         sync.Mutex
	days       int
	heartbeats int
	err        error
}

func (s *recordingSink) SendMissions(get_missions_usecase.Out) error {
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
	ctx context.Context, feed *inprocess_missions_feed.Feed, days *countingDays, sink *recordingSink, heartbeat, gap time.Duration,
) <-chan error {
	return listenWith(ctx, feed, cprules.NewInForce[*missionsv1.Rules](cptime.SystemClock{}), days, sink, heartbeat, gap)
}

func listenWith(
	ctx context.Context, feed *inprocess_missions_feed.Feed, inForce *cprules.InForce[*missionsv1.Rules], days *countingDays,
	sink *recordingSink, heartbeat, gap time.Duration,
) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- listen_for_events_usecase.New(feed, days, inForce, heartbeat, gap).Execute(ctx, ada, sink)
	}()
	return done
}

func TestTheMissionsAreSentAgainWhenARuleSetIsPlayed(t *testing.T) {
	feed, inForce := inprocess_missions_feed.New(), cprules.NewInForce[*missionsv1.Rules](cptime.SystemClock{})
	days, sink := &countingDays{}, &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listenWith(ctx, feed, inForce, days, sink, time.Hour, time.Hour)
	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 1 }, time.Second, time.Millisecond)

	battle, err := rules.Named("battle", func(r *missionsv1.Rules) { r.Off = proto.Bool(true) }).Restore(parts.All(), rules.Seeded())
	require.NoError(t, err)
	inForce.Enforce(battle)

	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 2 }, time.Second, time.Millisecond,
		"a battle's set pauses the missions at once, whatever the gap")
}

func TestTheMissionsAreSentAtOnceThenAgainAtEachChange(t *testing.T) {
	feed := inprocess_missions_feed.New()
	days, sink := &countingDays{}, &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, days, sink, time.Hour, 0)

	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 1 }, time.Second, time.Millisecond)
	feed.Publish(ada)
	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 2 }, time.Second, time.Millisecond)
	cancel()

	require.NoError(t, <-done)
	assert.Equal(t, []missions.AccountID{ada, ada}, days.reads)
}

func TestAnotherAccountsChangeSendsNothing(t *testing.T) {
	feed := inprocess_missions_feed.New()
	days, sink := &countingDays{}, &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, days, sink, time.Hour, 0)

	require.Eventually(t, func() bool { sent, _ := sink.sent(); return sent == 1 }, time.Second, time.Millisecond)
	feed.Publish(missions.AccountID{15: 2})
	time.Sleep(20 * time.Millisecond)
	cancel()

	require.NoError(t, <-done)
	sent, _ := sink.sent()
	assert.Equal(t, 1, sent)
}

func TestChangesWithinTheGapAreOneDay(t *testing.T) {
	feed := inprocess_missions_feed.New()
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
	feed := inprocess_missions_feed.New()
	sink := &recordingSink{}
	ctx, cancel := context.WithCancel(t.Context())
	done := listen(ctx, feed, &countingDays{}, sink, time.Millisecond, 0)

	require.Eventually(t, func() bool { _, beats := sink.sent(); return beats >= 2 }, time.Second, time.Millisecond)
	cancel()

	require.NoError(t, <-done)
}

func TestAFailedReadEndsTheStream(t *testing.T) {
	failed := errors.New("postgres is gone")

	err := <-listen(t.Context(), inprocess_missions_feed.New(), &countingDays{err: failed}, &recordingSink{}, time.Hour, 0)

	require.ErrorIs(t, err, failed)
}

func TestASinkFailureEndsTheStream(t *testing.T) {
	gone := errors.New("the stream is gone")

	err := <-listen(t.Context(), inprocess_missions_feed.New(), &countingDays{}, &recordingSink{err: gone}, time.Hour, 0)

	require.ErrorIs(t, err, gone)
}
