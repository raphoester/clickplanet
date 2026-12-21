package decision_marked_wrong_subscriber_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/backfill_decision_ids_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/postgres_judgement_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/usecases/reverse_judgement_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation/postgres_moderation_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes/postgres_mute_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes/usecases/unmute_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/removals"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/removals/postgres_removal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/subscribers/decision_marked_wrong_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type latest struct{ report string }

type reports struct {
	links []*supportv1.InternalDecideReportRequest
}

func (r *reports) LinkReportDecisions(
	_ context.Context, req *connect.Request[supportv1.LinkReportDecisionsRequest],
) (*connect.Response[supportv1.LinkReportDecisionsResponse], error) {
	r.links = append(r.links, req.Msg.GetDecisions()...)
	return connect.NewResponse(&supportv1.LinkReportDecisionsResponse{}), nil
}

func (l latest) LatestDecisions(_ context.Context, _ *connect.Request[v1.LatestDecisionsRequest]) (*connect.Response[v1.LatestDecisionsResponse], error) {
	return connect.NewResponse(&v1.LatestDecisionsResponse{DecisionIds: map[string]string{l.report: "original"}}), nil
}

func TestReversalRestoresOnlyTheJudgesActionsEvenAfterBackfill(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "chat", migrations.FS)
	store, history := postgres_judgement_store.New(db), postgres_moderation_store.New(db)
	muted, removed := postgres_mute_store.New(db), postgres_removal_store.New(db)
	at := time.Now().UTC().Truncate(time.Microsecond)
	now := at.Add(time.Minute)
	unmute := unmute_usecase.New(db, muted, history, cptime.NewFixedClock(now))
	sub := decision_marked_wrong_subscriber.Subscriber{Reversal: reverse_judgement_usecase.UseCase{Tx: db, Store: store, Unmute: unmute, History: history}}
	account := messages.AccountID{15: 1}
	report := judgements.ReportID{15: 1}
	caller := mutes.CallerOf(account, mutes.NoScope)
	mute := mutes.NewMute(mutes.MuteID{15: 1}, caller, mutes.Chat, at, time.Hour)
	const reason = "offence 3 (chat): severe"
	message := func(id messages.MessageID) messages.Message {
		return messages.Restored(t, messages.Snapshot{ID: id, Account: account, SentAt: at, Text: "line"})
	}
	judged := judgements.Decided(judgements.Report{ID: report, Message: "one"}, judgements.Acted, true, true, reason+"; 2 messages removed, muted 1 hour", at).Judgement
	require.NoError(t, db.InTx(ctx, func(ctx context.Context) error {
		for _, id := range []messages.MessageID{"one", "two"} {
			require.NoError(t, removed.Save(ctx, removals.Snapshot{MessageID: id, RemovedAt: at}))
			require.NoError(t, history.Record(ctx, moderation.NewRemoval(message(id), at, reason, judgements.By)))
		}
		require.NoError(t, muted.Save(ctx, mute))
		require.NoError(t, history.Record(ctx, moderation.NewMute(mute, reason, judgements.By)))
		require.NoError(t, store.Save(ctx, judged))
		return nil
	}))
	support := &reports{}
	backfill := backfill_decision_ids_handler.BackfillHandler{DB: db, Client: latest{report.String()}, Support: support}
	for _, dry := range []bool{true, false} {
		res, err := backfill.BackfillChatDecisionIds(ctx, connect.NewRequest(&chatv1.BackfillChatDecisionIdsRequest{DryRun: dry}))
		require.NoError(t, err)
		require.EqualValues(t, 1, res.Msg.GetFilled())
		kept, err := store.OfReport(ctx, report)
		require.NoError(t, err)
		require.Equal(t, dry, kept.TakeSnapshot().DecisionID == "")
		require.Equal(t, dry, kept.TakeSnapshot().MuteID == (mutes.MuteID{}))
		if dry {
			require.Empty(t, support.links)
		}
	}
	require.Len(t, support.links, 1)
	require.Equal(t, report.String(), support.links[0].GetReportId())
	require.Equal(t, "original", support.links[0].GetDecisionId())
	require.Equal(t, judged.Comment(), support.links[0].GetComment())
	require.Equal(t, supportv1.ReportOutcome_REPORT_OUTCOME_ACTED, support.links[0].GetOutcome())
	followed := judgements.ReportID{15: 2}
	require.NoError(t, store.Save(ctx, judged.WithDecision("original").Followed(judgements.Report{ID: followed, Message: "one"}, now)))
	event := &v1.DecisionMarkedWrong{TaskName: judgements.Task, Subject: report.String(), DecisionId: "original"}
	for _, other := range []*v1.DecisionMarkedWrong{
		{TaskName: "other.review", Subject: event.Subject, DecisionId: "original"},
		{TaskName: judgements.Task, Subject: "invalid", DecisionId: "original"},
		{TaskName: judgements.Task, Subject: judgements.ReportID{15: 3}.String(), DecisionId: "original"},
		{TaskName: judgements.Task, Subject: followed.String(), DecisionId: "original"},
		{TaskName: judgements.Task, Subject: event.Subject, DecisionId: "older"},
	} {
		require.NoError(t, sub.Handle(ctx, other))
	}
	_, err := db.On(ctx).ExecContext(ctx, "ALTER TABLE judgements ADD CONSTRAINT unavailable CHECK (NOT reversed)")
	require.NoError(t, err)
	require.ErrorContains(t, sub.Handle(ctx, event), "unavailable")
	active, err := muted.Mute(ctx, caller, mutes.Chat, now)
	require.NoError(t, err)
	require.Equal(t, mute.ID(), active.ID())
	before, err := history.ActionsOn(ctx, account, at)
	require.NoError(t, err)
	require.Len(t, before, 3)
	for _, action := range before {
		require.Equal(t, moderation.DecisionID("original"), action.By.DecisionID)
	}
	_, err = db.On(ctx).ExecContext(ctx, "ALTER TABLE judgements DROP CONSTRAINT unavailable")
	require.NoError(t, err)
	operator := moderation.OperatorOf(messages.AccountID{15: 2}, "operator")
	manual := mutes.NewMute(mutes.MuteID{15: 2}, caller, mutes.Chat, now, time.Hour)
	done := make(chan error, 1)
	listenerCtx := ctx
	require.NoError(t, db.InTx(ctx, func(ctx context.Context) error {
		require.NoError(t, removed.Save(ctx, removals.Snapshot{MessageID: "two", RemovedAt: now}))
		go func() { done <- sub.Handle(listenerCtx, event) }()
		require.NoError(t, history.Record(ctx, moderation.NewRemoval(message("two"), now, "manual", operator)))
		require.NoError(t, muted.Save(ctx, manual))
		return nil
	}))
	require.NoError(t, <-done)
	require.NoError(t, sub.Handle(ctx, event))
	var kept string
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, "SELECT (SELECT message_id FROM removals)").Scan(&kept))
	require.Equal(t, "two", kept)
	active, err = muted.Mute(ctx, caller, mutes.Chat, now)
	require.NoError(t, err)
	require.Equal(t, manual.ID(), active.ID())
	given, err := muted.MutesOf(ctx, account, mutes.Chat)
	require.NoError(t, err)
	require.Len(t, given, 2)
	for _, m := range given {
		require.Equal(t, m.ID() == mute.ID(), m.Ended(now))
	}
	after, err := history.ActionsOn(ctx, account, at)
	require.NoError(t, err)
	require.Len(t, after, 2)
	require.Equal(t, 1, judgements.SlateOf(after, mutes.Chat, at).Next(false).Offence)
	for _, action := range after {
		require.Empty(t, action.By.DecisionID)
	}
	_, err = store.OfMessage(ctx, "one", at)
	require.ErrorIs(t, err, judgements.ErrNotJudged)
}

func TestAFutureReportDoesNotFollowAWrongDismissal(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "chat", migrations.FS)
	store, history := postgres_judgement_store.New(db), postgres_moderation_store.New(db)
	unmute := unmute_usecase.New(db, postgres_mute_store.New(db), history, cptime.SystemClock{})
	sub := decision_marked_wrong_subscriber.Subscriber{Reversal: reverse_judgement_usecase.UseCase{Tx: db, Store: store, Unmute: unmute, History: history}}
	at := time.Now().UTC().Truncate(time.Microsecond)
	report := judgements.Report{ID: judgements.ReportID{15: 1}, Message: "one"}
	dismissed := judgements.Decided(report, judgements.Dismissed, true, false, "no offence", at).Judgement.WithDecision("dismissed")
	require.NoError(t, store.Save(ctx, dismissed))
	_, err := store.OfMessage(ctx, report.Message, at)
	require.NoError(t, err)
	require.NoError(t, sub.Handle(ctx, &v1.DecisionMarkedWrong{TaskName: judgements.Task, Subject: report.ID.String(), DecisionId: "dismissed"}))
	_, err = store.OfMessage(ctx, report.Message, at)
	require.ErrorIs(t, err, judgements.ErrNotJudged)
}
