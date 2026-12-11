package flags_test

import (
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed/usecases/tell_streams_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/take_back_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/grant_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/release_held_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/postgres_judgement_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/approve_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/approved_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/told_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis/cpredistest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// The shop's call that a founder paid opens the approved submission's flag for every open page, a renewal asked twice
// adds its month once, and a refund takes the first payment's time back.
func TestTheShopsPaymentsOpenAndKeepAFlagAndARefundTakesItsTimeBack(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	logger := slog.New(slog.DiscardHandler)
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(now)
	flags, submitted := postgres_flag_store.New(db), postgres_submission_store.New(db)
	approved := submissions.TestWaiting(submissions.SubmissionID{15: 1}, catalog.AccountID{15: 1}, now)
	approved.State, approved.Held = submissions.Approved, false
	require.NoError(t, submitted.Save(t.Context(), submissions.Restored(approved)))

	board := feed.NewBoard(8)
	page, leave := board.Attend()
	t.Cleanup(leave)
	tell := tell_streams_usecase.New(feed.NewsSince(now.Add(-time.Hour)), flags, board)
	opened, err := cpredis.Subscribe(t.Context(), streams, "flags-streams-opened", told_subscriber.NewOpened(tell))
	require.NoError(t, err)
	closed, err := cpredis.Subscribe(t.Context(), streams, "flags-streams-closed", told_subscriber.NewClosed(tell))
	require.NoError(t, err)
	paidTime := postgres_grant_store.New(db)
	grant := grant_time_handler.New(grant_time_usecase.New(
		catalog.NewOpening(&catalog.Sequence{}, clock), clock, db,
		grant_time_usecase.Stores{
			Grants: paidTime, Submissions: submitted, Judgements: postgres_judgement_store.New(db), Flags: flags,
		}, cpoutbox.New(db),
	))
	takeBack := take_back_time_handler.New(take_back_time_usecase.New(clock, db, paidTime, flags, cpoutbox.New(db)))
	running(t, opened, closed, cpoutbox.NewRelay("flags-outbox", db, streams, logger))

	month := func(grant string) *connect.Request[flagsv1.GrantTimeRequest] {
		return connect.NewRequest(&flagsv1.GrantTimeRequest{
			GrantId: grant, Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(now),
			Target: &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_SubmissionId{
				SubmissionId: submissions.SubmissionID{15: 1}.String(),
			}},
			AccountId: catalog.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(now.Add(-time.Minute)),
		})
	}
	takingBack := func(grant string) *connect.Request[flagsv1.TakeBackTimeRequest] {
		return connect.NewRequest(&flagsv1.TakeBackTimeRequest{GrantId: grant})
	}
	_, err = grant.GrantTime(t.Context(), month("stripe:in_1"))
	require.NoError(t, err)
	flag := <-page
	assert.Equal(t, catalog.Open, flag.State, "the page hears it opened")
	assert.Equal(t, now.AddDate(0, 1, 0), flag.EndsAt)

	for range 2 {
		_, err = grant.GrantTime(t.Context(), month("stripe:in_2"))
		require.NoError(t, err)
	}
	kept, err := flags.Flag(t.Context(), flag.ID)
	require.NoError(t, err)
	assert.Equal(t, now.AddDate(0, 2, 0), kept.TakeSnapshot().EndsAt, "the renewal adds its month, once")

	clock.Advance(time.Hour)
	_, err = takeBack.TakeBackTime(t.Context(), takingBack("stripe:in_2"))
	require.NoError(t, err)
	kept, err = flags.Flag(t.Context(), flag.ID)
	require.NoError(t, err)
	assert.Equal(t, now.AddDate(0, 1, 0), kept.TakeSnapshot().EndsAt, "the refund takes the renewal's month back")

	_, err = takeBack.TakeBackTime(t.Context(), takingBack("stripe:in_1"))
	require.NoError(t, err)
	closedFlag := <-page
	assert.Equal(t, catalog.Closed, closedFlag.State, "a refund of the first month closes the flag it opened")

	clock.Advance(time.Hour)
	claimer := catalog.AccountID{15: 2}
	_, err = grant.GrantTime(t.Context(), connect.NewRequest(&flagsv1.GrantTimeRequest{
		GrantId: "stripe:cs_3", Period: flagsv1.TimePeriod_TIME_PERIOD_WEEK, PaidAt: timestamppb.New(clock.Now()),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: flag.ID.String()}},
		AccountId: claimer.String(), OrderedAt: timestamppb.New(clock.Now()),
	}))
	require.NoError(t, err)
	claimed := <-page
	assert.Equal(t, catalog.Open, claimed.State, "another player claims the flag whose time ended")
	assert.Equal(t, claimer, claimed.Holder)
}

// A founder pays as it sends its flag: the time waits for the review, and the operator's approval opens the flag for
// every open page with it, from the approval.
func TestAFlagPaidForBeforeItsReviewOpensWhenItIsApproved(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	logger := slog.New(slog.DiscardHandler)
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(now)
	flags, submitted, paidTime := postgres_flag_store.New(db), postgres_submission_store.New(db), postgres_grant_store.New(db)
	id := submissions.SubmissionID{15: 1}
	bucket := pictures.NewMemoryBucket()
	gallery := pictures.NewGallery(bucket, pictures.Rules{MaxBytes: 5 << 20})
	drawn, err := pictures.Redraw(pictures.TestPNG(300, 200))
	require.NoError(t, err)
	require.NoError(t, gallery.Hold(t.Context(), id.PictureKey(), drawn))
	waiting := submissions.TestWaiting(id, catalog.AccountID{15: 1}, now)
	waiting.Picture = drawn.Picture.TakeSnapshot()
	require.NoError(t, submitted.Save(t.Context(), submissions.Restored(waiting)))

	board := feed.NewBoard(8)
	page, leave := board.Attend()
	t.Cleanup(leave)
	tell := tell_streams_usecase.New(feed.NewsSince(now.Add(-time.Hour)), flags, board)
	opened, err := cpredis.Subscribe(t.Context(), streams, "flags-streams-opened", told_subscriber.NewOpened(tell))
	require.NoError(t, err)
	opening := catalog.NewOpening(&catalog.Sequence{}, clock)
	grant := grant_time_handler.New(grant_time_usecase.New(
		opening, clock, db, grant_time_usecase.Stores{
			Grants: paidTime, Submissions: submitted, Judgements: postgres_judgement_store.New(db), Flags: flags,
		},
		cpoutbox.New(db),
	))
	released, err := cpredis.Subscribe(t.Context(), streams, "flags-release-held",
		approved_subscriber.New(release_held_time_usecase.New(opening, clock, db,
			release_held_time_usecase.Stores{Grants: paidTime, Submissions: submitted, Flags: flags}, cpoutbox.New(db),
		), logger))
	require.NoError(t, err)
	running(t, opened, released, cpoutbox.NewRelay("flags-outbox", db, streams, logger))

	_, err = grant.GrantTime(t.Context(), connect.NewRequest(&flagsv1.GrantTimeRequest{
		GrantId: "stripe:in_1", Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(now),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_SubmissionId{SubmissionId: id.String()}},
		AccountId: catalog.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(now),
	}))
	require.NoError(t, err)
	paid, err := submitted.Submission(t.Context(), id)
	require.NoError(t, err)
	assert.True(t, paid.TakeSnapshot().Paid, "paid, it waits for its review")

	clock.Advance(48 * time.Hour)
	_, err = approve_submission_usecase.New(clock, gallery, db,
		approve_submission_usecase.Stores{Submissions: submitted, Flags: flags}, cpoutbox.New(db),
	).Execute(t.Context(), approve_submission_usecase.In{Submission: id.String()})
	require.NoError(t, err)

	flag := <-page
	assert.Equal(t, catalog.Open, flag.State, "the page hears it opened")
	assert.Equal(t, now.Add(48*time.Hour).AddDate(0, 1, 0), flag.EndsAt, "a month from its approval")
	kept, err := submitted.Submission(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, submissions.Opened, kept.TakeSnapshot().State)
	assert.False(t, kept.TakeSnapshot().Paid, "its time went to its flag")
}
