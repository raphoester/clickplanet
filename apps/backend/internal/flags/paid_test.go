package flags_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	grant_time_command "github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/commands/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed/usecases/tell_streams_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/get_payable_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/take_back_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/get_payable_usecase"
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
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis/cpredistest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// paidTime is the flags module's paid time as the shop reaches it: InternalService over HTTP, and the commands it sent
// before it called, for one release, through the same use cases.
type paidTime struct {
	calls     flagsv1connect.InternalServiceClient
	grantTime *grant_time_usecase.UseCase
}

func servePaidTime(
	t *testing.T, db *cppg.Postgres, clock cptime.Clock, opening catalog.Opening,
) paidTime {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	flags, submitted, kept := postgres_flag_store.New(db), postgres_submission_store.New(db), postgres_grant_store.New(db)
	grantTime := grant_time_usecase.New(opening, clock, db, grant_time_usecase.Stores{
		Grants: kept, Submissions: submitted, Judgements: postgres_judgement_store.New(db), Flags: flags,
	}, cpoutbox.New(db))
	path, handler := flagsv1connect.NewInternalServiceHandler(flagsv1controller.InternalService{
		GetPayableHandler: get_payable_handler.New(get_payable_usecase.New(submitted, flags)),
		GrantTimeHandler:  grant_time_handler.New(grantTime, logger),
		TakeBackTimeHandler: take_back_time_handler.New(
			take_back_time_usecase.New(clock, db, kept, flags, cpoutbox.New(db)), logger),
	})
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return paidTime{calls: flagsv1connect.NewInternalServiceClient(server.Client(), server.URL), grantTime: grantTime}
}

func (p paidTime) grant(t *testing.T, req *flagsv1.GrantTimeRequest) error {
	t.Helper()
	_, err := p.calls.GrantTime(t.Context(), connect.NewRequest(req))
	return err //nolint:wrapcheck // the test reads the call's own answer.
}

func (p paidTime) takeBack(t *testing.T, grant string, at time.Time) {
	t.Helper()
	_, err := p.calls.TakeBackTime(t.Context(), connect.NewRequest(&flagsv1.TakeBackTimeRequest{
		GrantId: grant, DecidedAt: timestamppb.New(at),
	}))
	require.NoError(t, err)
}

func monthFor(submission submissions.SubmissionID, grant string, paidAt time.Time) *flagsv1.GrantTimeRequest {
	return &flagsv1.GrantTimeRequest{
		GrantId: grant, Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(paidAt),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_SubmissionId{SubmissionId: submission.String()}},
		AccountId: catalog.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(paidAt.Add(-time.Minute)),
		// Stripe's period, from the payment, and a day of grace.
		OpenAtLeastUntil: timestamppb.New(paidAt.AddDate(0, 1, 1)),
	}
}

// The shop's calls for a founder's payments open the approved submission's flag for every open page, until the end of
// the period Stripe billed and its grace; a renewal called twice adds its month once; refunds take each month back, the
// first closing the flag, which another account then claims; the founder's late renewal is then refused, the same
// way each time it is asked; and a refund called before its payment leaves the payment granting nothing.
func TestTheShopsCallsOpenAndKeepAFlagAndARefundTakesItsTimeBack(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	logger := slog.New(slog.DiscardHandler)
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(now)
	flags, submitted := postgres_flag_store.New(db), postgres_submission_store.New(db)
	id := submissions.SubmissionID{15: 1}
	approved := submissions.TestWaiting(id, catalog.AccountID{15: 1}, now)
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
	running(t, opened, closed, cpoutbox.NewRelay("flags-outbox", db, streams, logger))
	shop := servePaidTime(t, db, clock, catalog.NewOpening(&catalog.Sequence{}, clock))

	require.NoError(t, shop.grant(t, monthFor(id, "stripe:in_1", now)))
	flag := <-page
	assert.Equal(t, catalog.Open, flag.State, "the page hears it opened")
	assert.Equal(t, now.AddDate(0, 1, 1), flag.EndsAt, "until the period Stripe billed ends, and its grace")

	require.NoError(t, shop.grant(t, monthFor(id, "stripe:in_2", now.AddDate(0, 1, 0))))
	require.NoError(t, shop.grant(t, monthFor(id, "stripe:in_2", now.AddDate(0, 1, 0))), "called again")
	kept, err := flags.Flag(t.Context(), flag.ID)
	require.NoError(t, err)
	assert.Equal(t, now.AddDate(0, 1, 1).AddDate(0, 1, 0), kept.TakeSnapshot().EndsAt, "the renewal's month, once")

	clock.Advance(time.Hour)
	shop.takeBack(t, "stripe:in_2", clock.Now())
	kept, err = flags.Flag(t.Context(), flag.ID)
	require.NoError(t, err)
	assert.Equal(t, now.AddDate(0, 1, 1), kept.TakeSnapshot().EndsAt, "the refund takes the renewal's month back")

	shop.takeBack(t, "stripe:in_1", clock.Now())
	closedFlag := <-page
	assert.Equal(t, catalog.Closed, closedFlag.State, "a refund of the first month closes the flag it opened")

	clock.Advance(time.Hour)
	claimer := catalog.AccountID{15: 2}
	require.NoError(t, shop.grant(t, &flagsv1.GrantTimeRequest{
		GrantId: "stripe:cs_3", Period: flagsv1.TimePeriod_TIME_PERIOD_WEEK, PaidAt: timestamppb.New(clock.Now()),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: flag.ID.String()}},
		AccountId: claimer.String(), OrderedAt: timestamppb.New(clock.Now()),
	}))
	claimed := <-page
	assert.Equal(t, catalog.Open, claimed.State, "another player claims the flag whose time ended")
	assert.Equal(t, claimer, claimed.Holder)

	late := monthFor(id, "stripe:in_4", now.AddDate(0, 2, 0))
	refused := shop.grant(t, late)
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(refused), "the old holder's late renewal")
	again := shop.grant(t, late)
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(again))
	assert.Equal(t, refused.Error(), again.Error(), "asked again, the same refusal")

	shop.takeBack(t, "stripe:cs_5", clock.Now())
	require.NoError(t, shop.grant(t, &flagsv1.GrantTimeRequest{
		GrantId: "stripe:cs_5", Period: flagsv1.TimePeriod_TIME_PERIOD_WEEK, PaidAt: timestamppb.New(clock.Now()),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: flag.ID.String()}},
		AccountId: claimer.String(), OrderedAt: timestamppb.New(clock.Now()),
	}), "refunded before it was heard: nothing to grant, nothing refused")
	kept, err = flags.Flag(t.Context(), flag.ID)
	require.NoError(t, err)
	assert.Equal(t, claimed.EndsAt, kept.TakeSnapshot().EndsAt, "the claim's week alone")
}

// A command the shop sent before it called is still handled, for one release, by the same use case: the call that
// names the same payment then grants nothing more.
func TestACommandSentBeforeTheCallsGrantsOnceWhicheverRoadItTakes(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(now)
	flags, submitted := postgres_flag_store.New(db), postgres_submission_store.New(db)
	id := submissions.SubmissionID{15: 1}
	approved := submissions.TestWaiting(id, catalog.AccountID{15: 1}, now)
	approved.State, approved.Held = submissions.Approved, false
	require.NoError(t, submitted.Save(t.Context(), submissions.Restored(approved)))
	shop := servePaidTime(t, db, clock, catalog.NewOpening(&catalog.Sequence{}, clock))
	granted, err := cpredis.Handle(t.Context(), streams,
		grant_time_command.New(shop.grantTime, slog.New(slog.DiscardHandler)))
	require.NoError(t, err)
	running(t, granted)

	require.NoError(t, streams.Commands().Send(t.Context(), &flagsv1.GrantTime{
		GrantId: "stripe:in_1", Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(now),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_SubmissionId{SubmissionId: id.String()}},
		AccountId: catalog.AccountID{15: 1}.String(), OrderedAt: timestamppb.New(now.Add(-time.Minute)),
	}))
	var opened catalog.FlagID
	require.Eventually(t, func() bool {
		kept, err := submitted.Submission(t.Context(), id)
		if err != nil {
			return false
		}
		opened, _ = kept.OpenedFlag()
		return opened != ""
	}, 10*time.Second, 20*time.Millisecond, "the command opens the flag")

	require.NoError(t, shop.grant(t, monthFor(id, "stripe:in_1", now)), "the call answers what the command did")

	kept, err := flags.Flag(t.Context(), opened)
	require.NoError(t, err)
	assert.Equal(t, now.AddDate(0, 1, 0), kept.TakeSnapshot().EndsAt, "granted once")
}

// A founder pays as it sends its flag: the time waits for the review, and the operator's approval opens the flag for
// every open page with it, from the approval, and never before the period Stripe billed ends.
func TestAFlagPaidForBeforeItsReviewOpensWhenItIsApproved(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	logger := slog.New(slog.DiscardHandler)
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	clock := cptime.NewFixedClock(now)
	flags, submitted, kept := postgres_flag_store.New(db), postgres_submission_store.New(db), postgres_grant_store.New(db)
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
	released, err := cpredis.Subscribe(t.Context(), streams, "flags-release-held",
		approved_subscriber.New(release_held_time_usecase.New(opening, clock, db,
			release_held_time_usecase.Stores{Grants: kept, Submissions: submitted, Flags: flags}, cpoutbox.New(db),
		), logger))
	require.NoError(t, err)
	running(t, opened, released, cpoutbox.NewRelay("flags-outbox", db, streams, logger))
	shop := servePaidTime(t, db, clock, opening)

	require.NoError(t, shop.grant(t, monthFor(id, "stripe:in_1", now)))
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
	approvedNow, err := submitted.Submission(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, submissions.Opened, approvedNow.TakeSnapshot().State)
	assert.False(t, approvedNow.TakeSnapshot().Paid, "its time went to its flag")
}
