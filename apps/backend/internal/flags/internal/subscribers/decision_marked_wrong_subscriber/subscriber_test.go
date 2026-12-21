package decision_marked_wrong_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/postgres_appeal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/usecases/reopen_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/postgres_judgement_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/approve_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/reject_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/decision_marked_wrong_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestOnlyTheCurrentRejectionIsReversed(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	store, judged, appeals := postgres_submission_store.New(db), postgres_judgement_store.New(db), postgres_appeal_store.New(db)
	bucket := pictures.NewMemoryBucket()
	gallery := pictures.NewGallery(bucket, pictures.Rules{MaxBytes: 5 << 20})
	drawn, err := pictures.Redraw(pictures.TestPNG(300, 200))
	require.NoError(t, err)
	now := time.Now().UTC()
	clock := cptime.NewFixedClock(now)
	outbox := cpoutbox.New(db)
	reopen := reopen_submission_usecase.New(clock, db, reopen_submission_usecase.Stores{Submissions: store, Judgements: judged, Appeals: appeals})
	approve := approve_submission_usecase.New(clock, gallery, db, approve_submission_usecase.Stores{Submissions: store, Flags: catalog.NewMemoryStore()}, outbox)
	sub := decision_marked_wrong_subscriber.Subscriber{Tx: db, Judgements: judged, Approve: approve}
	seed := func(n byte) *v1.DecisionMarkedWrong {
		id := submissions.SubmissionID{15: n}
		row := submissions.TestWaiting(id, catalog.AccountID{15: n}, now.Add(-time.Hour))
		row.State, row.Picture, row.Rejection = submissions.Rejected, drawn.Picture.TakeSnapshot(), submissions.Rejection{Reason: submissions.NotAPlace}
		require.NoError(t, gallery.Hold(ctx, id.PictureKey(), drawn))
		require.NoError(t, store.Save(ctx, submissions.Restored(row)))
		require.NoError(t, judged.Save(ctx, judgements.Judged(id, judgements.Ruling{Verdict: judgements.Reject, DecisionID: judgements.DecisionID(id.String())}, now)))
		return &v1.DecisionMarkedWrong{TaskName: judgements.Task, Subject: id.String(), DecisionId: id.String()}
	}
	event := seed(1)
	id := submissions.SubmissionID{15: 1}
	for _, other := range []*v1.DecisionMarkedWrong{
		{TaskName: "other.review", Subject: event.Subject, DecisionId: event.DecisionId},
		{TaskName: judgements.Task, Subject: submissions.SubmissionID{15: 3}.String(), DecisionId: event.DecisionId},
		{TaskName: judgements.Task, Subject: event.Subject, DecisionId: "older"},
		{TaskName: judgements.Task, Subject: "invalid", DecisionId: event.DecisionId},
	} {
		require.NoError(t, sub.Handle(ctx, other))
	}
	require.Empty(t, bucket.Published())
	_, err = db.On(ctx).ExecContext(ctx, "INSERT INTO time_held VALUES ('held',$1,'week',now())", event.Subject)
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, `
		CREATE FUNCTION interrupt() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'interrupted'; END $$;
		CREATE CONSTRAINT TRIGGER fail_commit AFTER INSERT ON outbox DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION interrupt()`)
	require.NoError(t, err)
	require.ErrorContains(t, sub.Handle(ctx, event), "interrupted")
	kept, err := store.Submission(ctx, id)
	require.NoError(t, err)
	require.Equal(t, submissions.Rejected, kept.TakeSnapshot().State)
	earlier, err := appeals.Of(ctx, id)
	require.NoError(t, err)
	require.Empty(t, earlier)
	require.Contains(t, bucket.HeldPictures(), id.PictureKey())
	_, err = db.On(ctx).ExecContext(ctx, "DROP TRIGGER fail_commit ON outbox")
	require.NoError(t, err)
	require.NoError(t, sub.Handle(ctx, event))
	require.NoError(t, sub.Handle(ctx, event))
	kept, err = store.Submission(ctx, id)
	require.NoError(t, err)
	require.Equal(t, submissions.Approved, kept.TakeSnapshot().State)
	require.True(t, kept.TakeSnapshot().Paid)
	require.False(t, kept.TakeSnapshot().Appealed)
	earlier, err = appeals.Of(ctx, id)
	require.NoError(t, err)
	require.Empty(t, earlier)
	require.Empty(t, bucket.HeldPictures())
	var payload []byte
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, "SELECT (SELECT payload FROM outbox)").Scan(&payload))
	var approved flagsv1.SubmissionApproved
	require.NoError(t, proto.Unmarshal(payload, &approved))
	require.True(t, approved.GetReversedRejection())
	require.Equal(t, event.Subject, approved.GetSubmissionId())

	manual := seed(2)
	reject := reject_submission_usecase.New(clock, db, store, outbox)
	done := make(chan error, 1)
	listenerCtx := ctx
	require.NoError(t, db.InTx(ctx, func(ctx context.Context) error {
		_, err := reopen.Execute(ctx, reopen_submission_usecase.In{Submission: manual.Subject})
		require.NoError(t, err)
		go func() { done <- sub.Handle(listenerCtx, manual) }()
		_, err = reject.Execute(ctx, reject_submission_usecase.In{Submission: manual.Subject, Reason: submissions.Hateful})
		require.NoError(t, err)
		return nil
	}))
	require.NoError(t, <-done)
	kept, err = store.Submission(ctx, submissions.SubmissionID{15: 2})
	require.NoError(t, err)
	require.Equal(t, submissions.Hateful, kept.TakeSnapshot().Rejection.Reason)
}
