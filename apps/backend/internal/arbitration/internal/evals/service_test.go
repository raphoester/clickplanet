package evals

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/postgres_call_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type fakeModel struct {
	questions []calls.Question
	settings  []calls.Settings
	err       error
}

func (m *fakeModel) Ask(_ context.Context, settings calls.Settings, q calls.Question) (calls.Reply, error) {
	m.questions = append(m.questions, q)
	m.settings = append(m.settings, settings)
	return calls.Reply{Texted: true, Text: `{"verdict":"approve"}`, StopReason: "end_turn", Usage: calls.Usage{Input: 1000, Output: 100}}, m.err
}

type fixture struct {
	*Service
	model *fakeModel
	store *postgres_call_store.Store
	clock *cptime.FixedClock
}

func setup(t *testing.T) *fixture {
	t.Helper()
	cfg := cppgtest.StartServer(t).ConfigFor("arbitration")
	cfg.Pool.MaxOpenConns = new(1)
	db := cppg.New(cfg)
	require.NoError(t, db.ConnectCtx(t.Context()))
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	require.NoError(t, db.Migrate(t.Context(), migrations.FS))
	clock := cptime.NewFixedClock(time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC))
	model := &fakeModel{}
	advice := Advice{Model: "claude-sonnet-5-5", DailySample: 1}
	config := Config{Enabled: true, MonthlyDollars: 2, ArbitrationDollars: 10, MaxRunDollars: 1, AdvicePerHour: 2, FlagSubmission: advice, ChatReport: advice, CheatingReport: Advice{Model: advice.Model}}
	require.NoError(t, config.Validate())
	set := calls.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}
	return &fixture{New(db, model, clock, config, map[calls.Task]calls.Settings{calls.FlagSubmission: set, calls.ChatReport: set}), model, postgres_call_store.New(db), clock}
}

func (f *fixture) seed(t *testing.T, task v1.Task, old bool, replay []byte) calls.Snapshot {
	t.Helper()
	subject := uuid.NewString()
	s := calls.TestCall(calls.CallID(uuid.New()), taskName(task), calls.Subject(subject), f.clock.Now().Add(-time.Hour))
	if old {
		s.Origin = calls.Backfilled
	}
	s.ReplayContext = replay
	call, err := s.Restore()
	require.NoError(t, err)
	require.NoError(t, f.store.Save(t.Context(), call))
	return s
}

func (f *fixture) sync(t *testing.T, task v1.Task, obs []*v1.Observation, grades ...*v1.Projection) *v1.SyncEvaluationsResponse {
	t.Helper()
	res, err := f.Sync(t.Context(), &v1.SyncEvaluationsRequest{Task: task, Instructions: []*v1.Instruction{{Text: "Deployed instructions"}}, AnswerSchema: `{"type":"object"}`, Observations: obs, Projections: grades})
	require.NoError(t, err)
	return res
}

func (f *fixture) review(t *testing.T, id string, d decision, pin bool) *v1.GetEvaluationResponse {
	t.Helper()
	before, err := f.Get(t.Context(), id)
	require.NoError(t, err)
	after, err := f.Review(t.Context(), &v1.ReviewEvaluationRequest{Id: id, Revision: before.GetItem().GetRevision(), Reference: d, Pinned: pin, Note: "  a reason  "})
	require.NoError(t, err)
	return after.GetReview()
}

func TestReviewHidesTheAnswerUntilSubmissionAndNeverGradesAnAutomaticApprovalAgainstItself(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	live := f.seed(t, flags, false, nil)
	old := f.seed(t, flags, true, nil)
	work := f.sync(t, flags, nil)
	require.ElementsMatch(t, []string{string(live.Subject), string(old.Subject)}, work.GetSubjects())
	facts := []*v1.Observation{
		{Subject: string(live.Subject), Original: approve, Resolved: approve, Summary: "the game's reason"},
		{Subject: string(old.Subject), Original: reject, Resolved: approve},
	}
	require.Empty(t, f.sync(t, flags, facts).GetSubjects())
	result, err := f.List(ctx, &v1.ListEvaluationsRequest{Task: flags})
	require.NoError(t, err)
	require.Len(t, result.GetItems(), 1)
	require.EqualValues(t, 1, result.GetScore().GetBlind())
	require.EqualValues(t, 1, result.GetScore().GetBackfilled())
	require.Zero(t, result.GetScore().GetReviewed())
	unseen := result.GetItems()[0]
	require.Empty(t, unseen.GetOriginal())
	before, err := f.Get(ctx, unseen.GetId())
	require.NoError(t, err)
	require.True(t, proto.Equal(live.Content, before.GetEvidence()))
	require.Empty(t, before.GetModel())
	require.Empty(t, before.GetSubject())
	require.Empty(t, before.GetExplanation())
	require.Empty(t, before.GetPolicy())
	require.True(t, unseen.GetCanPin())
	after := f.review(t, unseen.GetId(), reject, true)
	require.Equal(t, approve, after.GetItem().GetOriginal())
	require.Equal(t, "blind", after.GetItem().GetSource())
	require.Equal(t, "a reason", after.GetNote())
	require.Equal(t, "the game's reason", after.GetExplanation())
	_, err = f.Review(ctx, &v1.ReviewEvaluationRequest{Id: unseen.GetId(), Revision: unseen.GetRevision(), Reference: approve})
	require.ErrorIs(t, err, ErrChanged)
	f.sync(t, flags, facts)
	list, err := f.List(ctx, &v1.ListEvaluationsRequest{Task: flags, Queue: v1.Queue_QUEUE_REVIEWED, IncludeBackfilled: true})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 2)
	s := list.GetScore()
	require.EqualValues(t, 1, s.GetImported())
	require.EqualValues(t, 1, s.GetIndependent().GetTotal())
	require.EqualValues(t, 1, s.GetOriginal().GetWrongApprovals())
	require.EqualValues(t, 1, s.GetOriginal().GetWrongRejections())
	require.EqualValues(t, 1, s.GetPinned())
	require.Zero(t, s.GetTuning()+s.GetHoldout())
	require.Equal(t, "correction", f.review(t, unseen.GetId(), approve, false).GetItem().GetSource())
	require.Empty(t, f.model.questions)
}

func TestGateFreezesBothArmsAndThreePassesAndInvalidatesErasedTrials(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	hold := f.seed(t, chat, false, []byte(`{"Summary":"prior offence"}`))
	pin := f.seed(t, chat, false, nil)
	tune := f.seed(t, chat, false, nil)
	hidden := f.seed(t, chat, false, nil)
	f.sync(t, chat, []*v1.Observation{
		{Subject: string(hold.Subject), Original: remove},
		{Subject: string(pin.Subject), Original: review, Resolved: dismiss},
		{Subject: string(tune.Subject), Original: review},
		{Subject: string(hidden.Subject), Original: review, Sensitive: true, NeedsOpinion: true, Resolved: dismiss},
	})
	old, err := f.Get(ctx, pin.ID.String())
	require.NoError(t, err)
	_, err = f.Review(ctx, &v1.ReviewEvaluationRequest{Id: old.GetItem().GetId(), Revision: old.GetItem().GetRevision(), Reference: mute15})
	require.ErrorIs(t, err, ErrInvalid)
	f.review(t, pin.ID.String(), dismiss, true)
	require.Equal(t, "prior offence", f.review(t, hold.ID.String(), mute15, false).GetSummary())
	f.sync(t, chat, []*v1.Observation{{Subject: string(tune.Subject), Original: review, Resolved: act}})
	require.False(t, f.review(t, hidden.ID.String(), review, false).GetItem().GetCanPin())
	req := &v1.StartEvaluationRunRequest{Id: uuid.NewString(), Task: chat, Instructions: []*v1.Instruction{{Text: "Candidate"}}, MaxDollars: 1, DryRun: true}
	preview, err := f.Start(ctx, req)
	require.NoError(t, err)
	r := preview.GetRun()
	require.EqualValues(t, 12, r.GetCalls())
	require.EqualValues(t, 1, r.GetExactSteps())
	require.EqualValues(t, 1, r.GetPinned())
	require.EqualValues(t, 1, r.GetHoldout())
	require.Empty(t, f.model.questions)
	req.Tuning = true
	training, err := f.Start(ctx, req)
	require.NoError(t, err)
	require.EqualValues(t, 2, training.GetRun().GetCalls())
	req.DryRun, req.Tuning = false, false
	req.BasePolicy = "stale"
	_, err = f.Start(ctx, req)
	require.ErrorIs(t, err, ErrChanged)
	req.BasePolicy = r.GetBasePolicy()
	for range 2 {
		started, err := f.Start(ctx, req)
		require.NoError(t, err)
		require.Equal(t, "running", started.GetRun().GetStatus())
	}
	f.review(t, hold.ID.String(), dismiss, false)
	for i := range 12 {
		ok, err := f.step(ctx)
		require.NoError(t, err)
		require.True(t, ok)
		q := f.model.questions[i]
		require.Empty(t, q.ReplayContext)
		require.Contains(t, []calls.Subject{hold.Subject, pin.Subject}, q.Subject)
		todo := f.sync(t, chat, nil).GetAnswers()
		require.Len(t, todo, 1)
		d := dismiss
		if q.Subject == hold.Subject {
			require.Equal(t, hold.ReplayContext, todo[0].GetReplayContext())
			if q.Instructions[0].Text == "Candidate" {
				d = mute15
			} else {
				d = remove
			}
		}
		f.sync(t, chat, nil, &v1.Projection{AttemptId: todo[0].GetAttemptId(), Decision: d, Reason: "derived text"})
	}
	done, err := f.RunByID(ctx, req.GetId())
	require.NoError(t, err)
	require.Equal(t, "pass", done.GetStatus())
	require.EqualValues(t, 1, done.GetImprovements())
	require.EqualValues(t, 3, done.GetBaseline().GetWrongSteps())
	require.EqualValues(t, 6, done.GetCandidate().GetCorrect())
	require.Empty(t, done.GetFlips(), "no case identifier from the unseen set")
	require.Positive(t, done.GetDollars())
	require.Less(t, done.GetDollars(), req.GetMaxDollars())
	call, err := f.store.Call(ctx, hold.ID)
	require.NoError(t, err)
	require.NoError(t, f.store.Save(ctx, call.Erased(f.clock.Now())))
	_, err = f.Get(ctx, hold.ID.String())
	require.ErrorIs(t, err, ErrMissing)
	list, err := f.List(ctx, &v1.ListEvaluationsRequest{Task: chat})
	require.NoError(t, err)
	require.Equal(t, "incomplete", list.GetRuns()[0].GetStatus())
	var leaked int
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FROM eval_cases e JOIN eval_attempts a ON e.id=a.case_id WHERE e.id=$1 AND (e.note<>'' OR e.summary<>'' OR a.reason<>'' OR a.answer<>'')`, hold.ID.String()).Scan(&leaked))
	require.Zero(t, leaked)
}

func TestAdvisoryAndAuditJobsHaveSeparatePurposesAndNoAuthority(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	live := f.seed(t, flags, false, nil)
	other := f.seed(t, flags, false, nil)
	f.sync(t, flags, []*v1.Observation{{Subject: string(live.Subject), Original: approve}, {Subject: string(other.Subject), Original: approve}})
	id := uuid.NewString()
	evidence := `{"accounts":[{"label":"A1","takes":50}]}`
	work := f.sync(t, cheating, []*v1.Observation{{Subject: id, Evidence: evidence, CapturedAt: timestamppb.New(f.clock.Now()), NeedsOpinion: true}})
	require.Equal(t, id, work.GetLastSubject())
	for range 2 {
		require.NoError(t, f.schedule(ctx))
	}
	for _, task := range []v1.Task{cheating, flags} {
		took, err := f.step(ctx)
		require.NoError(t, err)
		require.True(t, took)
		answers := f.sync(t, task, nil).GetAnswers()
		require.Len(t, answers, 1)
		d := reject
		if task == cheating {
			d = investigate
			require.Equal(t, evidence, f.model.questions[0].Content.GetBlocks()[0].GetText())
		}
		f.sync(t, task, nil, &v1.Projection{AttemptId: answers[0].GetAttemptId(), Decision: d, Reason: "reason"})
	}
	require.NoError(t, f.schedule(ctx))
	f.clock.Advance(2 * time.Hour)
	took, err := f.step(ctx)
	require.NoError(t, err)
	require.False(t, took)
	require.Len(t, f.model.questions, 2)
	require.Equal(t, "claude-sonnet-5-5", f.model.settings[0].Model)
	require.Zero(t, f.model.settings[0].Retries)
	advisory, err := f.Opinion(ctx, &v1.GetOpinionRequest{Task: cheating, Subject: id})
	require.NoError(t, err)
	require.Equal(t, investigate, advisory.GetOpinion())
	require.JSONEq(t, evidence, advisory.GetActivity())
	audit, err := f.Opinion(ctx, &v1.GetOpinionRequest{Task: flags, Subject: string(f.model.questions[1].Subject)})
	require.NoError(t, err)
	require.Empty(t, audit.GetOpinion())
	list, err := f.List(ctx, &v1.ListEvaluationsRequest{Task: flags, Queue: v1.Queue_QUEUE_DISAGREEMENTS})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	require.Empty(t, list.GetItems()[0].GetOpinion())
	require.Zero(t, list.GetScore().GetOriginal().GetTotal())
	require.Positive(t, list.GetMonthCost())
	require.Positive(t, list.GetLiveCost())
	f.sync(t, cheating, []*v1.Observation{{Subject: id, Resolved: clearCase}})
	list, err = f.List(ctx, &v1.ListEvaluationsRequest{Task: cheating, Queue: v1.Queue_QUEUE_REVIEWED})
	require.NoError(t, err)
	require.EqualValues(t, 1, list.GetScore().GetSenior().GetWrongActions())
	require.Zero(t, list.GetScore().GetOriginal().GetTotal())
	overview, err := f.Overview(ctx)
	require.NoError(t, err)
	require.True(t, overview.GetNeedsFirstFlagReview())
	require.EqualValues(t, 1, overview.GetFlagDisagreements())
	require.Zero(t, overview.GetChatDisagreements())
}
