package backfill_judge_calls_usecase_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/backfill_judge_calls_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type arbitration struct {
	recorded *cpcolls.Set[string]
	asked    []*arbitrationv1.RecordPastRequest
}

func (a *arbitration) RecordPast(
	_ context.Context, req *connect.Request[arbitrationv1.RecordPastRequest],
) (*connect.Response[arbitrationv1.RecordPastResponse], error) {
	a.asked = append(a.asked, req.Msg)
	fresh := !a.recorded.Contains(req.Msg.GetSubject())
	if fresh && !req.Msg.GetDryRun() {
		a.recorded.Add(req.Msg.GetSubject())
	}
	return connect.NewResponse(&arbitrationv1.RecordPastResponse{Recorded: fresh}), nil
}

func judged(t *testing.T, store *judgements.MemoryStore, id submissions.SubmissionID, verdict judgements.Verdict) {
	t.Helper()
	judgement, err := judgements.Snapshot{Submission: id, Verdict: verdict, Why: "a reason", JudgedAt: now}.Restore()
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), judgement))
}

func TestEachSubmissionJudgedIsRecordedOnceWithItsPictureAndItsVerdict(t *testing.T) {
	bucket := pictures.NewMemoryBucket()
	gallery := pictures.NewGallery(bucket, pictures.Rules{MaxBytes: 5 << 20})
	drawn, err := pictures.Redraw(pictures.TestPNG(300, 200))
	require.NoError(t, err)
	stored := submissions.NewMemoryStore()
	waiting, approved, gone := submissions.SubmissionID{15: 1}, submissions.SubmissionID{15: 2}, submissions.SubmissionID{15: 3}
	require.NoError(t, gallery.Hold(t.Context(), waiting.PictureKey(), drawn))
	require.NoError(t, bucket.Publish(t.Context(), drawn))
	for i, id := range []submissions.SubmissionID{waiting, approved, gone} {
		row := submissions.TestWaiting(id, catalog.AccountID{15: byte(i + 1)}, now)
		row.Name, row.Picture = "Bavaria", drawn.Picture.TakeSnapshot()
		if id == approved {
			row.State, row.Held, row.DecidedAt = submissions.Approved, false, now
		}
		if id == gone {
			row.State, row.Held, row.DecidedAt = submissions.Rejected, false, now
			row.Rejection = submissions.Rejection{Reason: submissions.NotAPlace}
		}
		stored.Seed(row)
	}
	kept := judgements.NewMemoryStore()
	judged(t, kept, waiting, judgements.Unsure)
	judged(t, kept, approved, judgements.Approve)
	judged(t, kept, gone, judgements.Reject)
	api := &arbitration{recorded: cpcolls.NewSet[string]()}
	useCase := backfill_judge_calls_usecase.New(kept,
		judgements.Cases{Judgements: kept, Submissions: stored, Pictures: gallery, Flags: catalog.NewMemoryStore()}, api)

	dry, err := useCase.Execute(t.Context(), true)
	require.NoError(t, err)
	first, err := useCase.Execute(t.Context(), false)
	require.NoError(t, err)
	second, err := useCase.Execute(t.Context(), false)
	require.NoError(t, err)

	assert.Equal(t, backfill_judge_calls_usecase.Out{Judged: 3, Recorded: 2, Skipped: 1}, dry)
	assert.Equal(t, backfill_judge_calls_usecase.Out{Judged: 3, Recorded: 2, Skipped: 1}, first)
	assert.Equal(t, backfill_judge_calls_usecase.Out{Judged: 3, RecordedBefore: 2, Skipped: 1}, second)
	var recorded *arbitrationv1.RecordPastRequest
	for _, asked := range api.asked {
		if asked.GetSubject() == waiting.String() && !asked.GetDryRun() {
			recorded = asked
		}
	}
	require.NotNil(t, recorded)
	assert.Equal(t, arbitrationv1.Task_TASK_FLAG_SUBMISSION, recorded.GetTask())
	assert.Equal(t, drawn.PNG, recorded.GetContent().GetBlocks()[0].GetPicture().GetData())
	assert.True(t, now.Equal(recorded.GetDecidedAt().AsTime()))
	var answer map[string]string
	require.NoError(t, json.Unmarshal([]byte(recorded.GetAnswer()), &answer))
	assert.Equal(t, map[string]string{"verdict": "unsure", "why": "a reason"}, answer)
}
