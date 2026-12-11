package backfill_judge_calls_usecase_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/claude_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/inmemory_judgement_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/usecases/backfill_judge_calls_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	now      = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	raider   = messages.AccountID{15: 1}
	reporter = messages.AccountID{15: 2}
	window   = messages.NewWindow(200, 30*24*time.Hour)
)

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

type reports map[judgements.ReportID]judgements.Report

func (r reports) Report(_ context.Context, id judgements.ReportID) (judgements.Report, error) {
	report, ok := r[id]
	if !ok {
		return judgements.Report{}, judgements.ErrReportGone
	}
	return report, nil
}

type conversations struct {
	since, until []time.Time
}

func (c *conversations) ConversationAsOf(
	_ context.Context, message messages.MessageID, account messages.AccountID, since, until time.Time,
) (judgements.Conversation, error) {
	c.since, c.until = append(c.since, since), append(c.until, until)
	if message == "m-gone" {
		return judgements.Conversation{}, messages.ErrNotKept
	}
	line := judgements.Line{ID: message, Account: account, Room: messages.World, SentAt: until, Text: "<a slur>"}
	return judgements.Conversation{Reported: &line, Own: []judgements.Line{line}}, nil
}

func judged(t *testing.T, store *inmemory_judgement_storage.Storage, snapshot judgements.Snapshot) {
	t.Helper()
	judgement, err := snapshot.Restore()
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), judgement))
}

func reportOf(id judgements.ReportID, message messages.MessageID) judgements.Report {
	return judgements.Report{
		ID: id, Reporter: reporter, Reported: raider, Reason: judgements.ReasonChatAbuse, Message: message,
		At: now.Add(-time.Minute),
	}
}

func TestEachReportTheModelReadIsRecordedOnceAsItStoodThen(t *testing.T) {
	asked, refused, past, gone, unkept := judgements.ReportID{15: 1}, judgements.ReportID{15: 2},
		judgements.ReportID{15: 3}, judgements.ReportID{15: 4}, judgements.ReportID{15: 5}
	kept := inmemory_judgement_storage.New()
	judged(t, kept, judgements.Snapshot{
		Report: asked, Message: "m-1", Verdict: judgements.Acted, Judged: true, Flagged: true, Reason: "offence 1", At: now,
	})
	judged(t, kept, judgements.Snapshot{
		Report: refused, Message: "m-2", Verdict: judgements.LeftOpen, Judged: true, Flagged: true,
		Reason: "unsure: " + judgements.ErrRefused.Error(), At: now,
	})
	judged(t, kept, judgements.Snapshot{
		Report: past, Message: "m-3", Verdict: judgements.Dismissed, Judged: true, Reason: judgements.ReasonPastRetention, At: now,
	})
	judged(t, kept, judgements.Snapshot{Report: gone, Message: "m-4", Verdict: judgements.Acted, Judged: true, Reason: "r", At: now})
	judged(t, kept, judgements.Snapshot{Report: unkept, Message: "m-gone", Verdict: judgements.Acted, Judged: true, Reason: "r", At: now})
	support := reports{asked: reportOf(asked, "m-1"), refused: reportOf(refused, "m-2"), unkept: reportOf(unkept, "m-gone")}
	read := &conversations{}
	api := &arbitration{recorded: cpcolls.NewSet[string]()}
	useCase := backfill_judge_calls_usecase.New(kept, support, read, api, window)

	dry, err := useCase.Execute(t.Context(), true)
	require.NoError(t, err)
	first, err := useCase.Execute(t.Context(), false)
	require.NoError(t, err)
	second, err := useCase.Execute(t.Context(), false)
	require.NoError(t, err)

	assert.Equal(t, backfill_judge_calls_usecase.Out{Judged: 4, Recorded: 2, Skipped: 2}, dry)
	assert.Equal(t, backfill_judge_calls_usecase.Out{Judged: 4, Recorded: 2, Skipped: 2}, first)
	assert.Equal(t, backfill_judge_calls_usecase.Out{Judged: 4, RecordedBefore: 2, Skipped: 2}, second)
	assert.True(t, api.asked[0].GetDryRun())
	recorded := api.asked[2]
	assert.False(t, recorded.GetDryRun())
	assert.Equal(t, arbitrationv1.Task_TASK_CHAT_REPORT, recorded.GetTask())
	assert.Equal(t, asked.String(), recorded.GetSubject())
	assert.Equal(t, now, recorded.GetDecidedAt().AsTime())
	assert.JSONEq(t, `{"verdict":"acted","flagged":true,"reason":"offence 1"}`, recorded.GetAnswer())
	line := judgements.Line{ID: "m-1", Account: raider, Room: messages.World, SentAt: now, Text: "<a slur>"}
	assert.Equal(t, claude_judge.ContentOf(reportOf(asked, "m-1"),
		judgements.Conversation{Reported: &line, Own: []judgements.Line{line}}).String(), recorded.GetContent().String())
	assert.Equal(t, now, read.until[0], "the conversation as it stood when the model read it")
	assert.Equal(t, window.Since(now), read.since[0])
}
