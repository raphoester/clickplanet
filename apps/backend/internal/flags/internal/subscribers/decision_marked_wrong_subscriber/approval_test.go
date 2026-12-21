package decision_marked_wrong_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/close_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/reverse_approval_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/approve_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/reject_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/decision_marked_wrong_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	at = time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	id = submissions.SubmissionID{15: 1}
)

const flag = "r-0000000001"

type fixture struct {
	decision_marked_wrong_subscriber.Subscriber
	submitted *submissions.MemoryStore
	flags     *catalog.MemoryStore
	credits   *credits.MemoryStore
	grants    *grants.MemoryStore
	outbox    *cpatomic.FakeOutbox
	event     *arbitrationv1.DecisionMarkedWrong
}

func setup(t *testing.T, verdict judgements.Verdict) fixture {
	t.Helper()
	tx, clock := cpatomic.FakeTransactioner{}, cptime.NewFixedClock(at.Add(time.Hour))
	f := fixture{
		submitted: submissions.NewMemoryStore(), flags: catalog.NewMemoryStore(), grants: grants.NewMemoryStore(),
		credits: credits.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{},
		event: &arbitrationv1.DecisionMarkedWrong{TaskName: judgements.Task, Subject: id.String(), DecisionId: "original"},
	}
	judged := judgements.NewMemoryStore()
	require.NoError(t, judged.Save(t.Context(), judgements.Judged(id, judgements.Ruling{DecisionID: "original", Verdict: verdict}, at)))
	gallery := pictures.NewGallery(pictures.NewMemoryBucket(), pictures.Rules{MaxBytes: 5 << 20})
	f.Subscriber = decision_marked_wrong_subscriber.Subscriber{
		Tx: tx, Judgements: judged,
		Approve: approve_submission_usecase.New(clock, gallery, tx, approve_submission_usecase.Stores{Submissions: f.submitted, Flags: f.flags}, f.outbox),
		ReverseApproval: reverse_approval_usecase.UseCase{
			Tx: tx, Clock: clock, Outbox: f.outbox,
			Stores:   reverse_approval_usecase.Stores{Submissions: f.submitted, Flags: f.flags, Grants: f.grants},
			Credits:  grant_credit_usecase.New(clock, tx, f.credits),
			TakeBack: take_back_time_usecase.New(clock, tx, f.grants, f.flags, f.outbox),
			Close:    close_flag_usecase.New(clock, tx, f.flags, f.submitted, f.outbox),
			Reject:   reject_submission_usecase.New(clock, tx, f.submitted, f.outbox),
		},
	}
	return f
}

func (f fixture) opened(t *testing.T, when time.Time) {
	t.Helper()
	s := submissions.TestWaiting(id, catalog.TestHolder, when)
	s.State, s.Flag, s.Held = submissions.Opened, flag, false
	f.submitted.Seed(s)
	require.NoError(t, f.flags.Save(t.Context(), catalog.HeldFlag(flag, "Rennes", catalog.TestHolder, when)))
}

func (f fixture) paid(t *testing.T, payment grants.GrantID, takenBack bool) {
	t.Helper()
	g, err := grants.Snapshot{ID: payment, Granted: true, Flag: flag, Added: 7 * 24 * time.Hour, GrantedAt: at, TakenBack: takenBack, TakenBackAt: at}.Restore()
	require.NoError(t, err)
	require.NoError(t, f.grants.Save(t.Context(), g))
}

func TestWrongApprovalBeforeOpeningRejectsOnceEvenWithAHeldPayment(t *testing.T) {
	for _, paid := range []bool{false, true} {
		f := setup(t, judgements.Approve)
		s := submissions.TestWaiting(id, catalog.TestHolder, at)
		s.State, s.Held, s.Paid = submissions.Approved, false, paid
		f.submitted.Seed(s)
		if paid {
			g, err := grants.Snapshot{ID: "stripe:cs_held", Held: true, Submission: id, Period: grants.Week, HeldAt: at}.Restore()
			require.NoError(t, err)
			require.NoError(t, f.grants.Save(t.Context(), g))
		}
		for range 2 {
			require.NoError(t, f.Handle(t.Context(), f.event))
		}
		require.Equal(t, submissions.Rejected, f.submitted.Kept()[0].State)
		require.Len(t, f.outbox.Recorded(), 1)
		require.IsType(t, &flagsv1.SubmissionRejected{}, f.outbox.Recorded()[0])
		held, err := f.grants.Held(t.Context(), id)
		require.NoError(t, err)
		require.Empty(t, held)
		rejection := f.outbox.Recorded()[0].(*flagsv1.SubmissionRejected)
		require.True(t, rejection.GetApprovalWithdrawn())
		if paid {
			require.Equal(t, []string{"stripe:cs_held"}, rejection.GetHeldGrantIds())
		} else {
			require.Empty(t, rejection.GetHeldGrantIds())
		}
	}
}

func TestWrongApprovalAfterOpeningReturnsEachOutstandingGrantOnce(t *testing.T) {
	f := setup(t, judgements.Approve)
	f.opened(t, at)
	const spent credits.CreditID = "earned"
	credit, err := credits.Snapshot{ID: spent, Account: catalog.TestHolder, Period: grants.Month, Source: credits.Coins, GrantedAt: at, Used: true, UsedAt: at}.Restore()
	require.NoError(t, err)
	require.NoError(t, f.credits.Save(t.Context(), credit))
	f.paid(t, spent.Grant(), false)
	f.paid(t, "stripe:in_month", false)
	f.paid(t, "shekels:order", false)
	f.paid(t, "stripe:cs_refunded", true)
	pending, err := grants.Snapshot{ID: "stripe:cs_waiting", Held: true, Submission: id, Period: grants.Week, HeldAt: at}.Restore()
	require.NoError(t, err)
	require.NoError(t, f.grants.Save(t.Context(), pending))
	for range 2 {
		require.NoError(t, f.Handle(t.Context(), f.event))
	}
	kept, err := f.flags.Flag(t.Context(), flag)
	require.NoError(t, err)
	require.Equal(t, catalog.Removed, kept.TakeSnapshot().State)
	restored, ok := f.credits.Kept(spent.Replacement())
	require.True(t, ok)
	require.Equal(t, credits.Snapshot{ID: spent.Replacement(), Account: catalog.TestHolder, Period: grants.Month, Source: credits.Coins, GrantedAt: at.Add(time.Hour)}, restored)
	facts := f.outbox.Recorded()
	require.Len(t, facts, 3)
	require.IsType(t, &flagsv1.FlagClosed{}, facts[0])
	removed := facts[1].(*flagsv1.FlagRemoved)
	require.Equal(t, []string{id.String()}, removed.GetSubmissionIds())
	require.True(t, proto.Equal(&flagsv1.FlagApprovalWithdrawn{
		SubmissionId: id.String(), Flag: flag, GrantIds: []string{"shekels:order", "stripe:in_month", "stripe:cs_waiting"}, WithdrawnAt: removed.GetRemovedAt(),
	}, facts[2]))
	remaining, err := f.grants.Held(t.Context(), id)
	require.NoError(t, err)
	require.Empty(t, remaining)
}

func TestAHandCloseBeforeTheMarkStopsSalesWithoutReturningPayment(t *testing.T) {
	f := setup(t, judgements.Approve)
	f.opened(t, at)
	f.paid(t, "stripe:in_month", false)
	_, err := f.ReverseApproval.Close.Execute(t.Context(), close_flag_usecase.In{Flag: flag, Note: "Closed by hand."})
	require.NoError(t, err)
	require.NoError(t, f.Handle(t.Context(), f.event))
	require.Len(t, f.outbox.Recorded(), 2)
	require.IsType(t, &flagsv1.FlagRemoved{}, f.outbox.Recorded()[1])
}

func TestOnlyTheCurrentApprovalAndItsOpeningCanBeWithdrawn(t *testing.T) {
	for _, tc := range []string{"unsure", "old decision", "another task", "rejected", "waiting", "expired", "swept", "reopened", "refunded", "opened by hand"} {
		t.Run(tc, func(t *testing.T) {
			verdict := judgements.Approve
			if tc == "unsure" {
				verdict = judgements.Unsure
			}
			f := setup(t, verdict)
			when := at
			if tc == "expired" || tc == "swept" {
				when = at.AddDate(0, -2, 0)
			}
			f.opened(t, when)
			if tc != "opened by hand" {
				f.paid(t, "stripe:in_month", tc == "refunded")
			}
			switch tc {
			case "old decision":
				f.event.DecisionId = "superseded"
			case "another task":
				f.event.TaskName = "chat.report"
			case "rejected", "waiting":
				s := submissions.TestWaiting(id, catalog.TestHolder, at)
				if tc == "rejected" {
					s.State = submissions.Rejected
					var err error
					s.Rejection, err = submissions.ParseRejection(submissions.Other, "Already rejected.")
					require.NoError(t, err)
				}
				f.submitted.Seed(s)
			case "reopened":
				require.NoError(t, f.flags.Save(t.Context(), catalog.HeldFlag(flag, "Rennes", catalog.TestHolder, at.Add(time.Minute))))
			case "swept":
				old, err := f.flags.Flag(t.Context(), flag)
				require.NoError(t, err)
				closed, ok := old.Expired(at)
				require.True(t, ok)
				require.NoError(t, f.flags.Save(t.Context(), closed))
			}
			before := f.submitted.Kept()
			require.NoError(t, f.Handle(t.Context(), f.event))
			require.Equal(t, before, f.submitted.Kept())
			require.Empty(t, f.outbox.Recorded())
		})
	}
}
