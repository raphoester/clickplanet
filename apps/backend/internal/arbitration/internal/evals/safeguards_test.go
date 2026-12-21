package evals

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

func TestRemovalOfTheApprovedFlagCountsUntilTheOperatorRestoresIt(t *testing.T) {
	f := setup(t)
	item := f.seed(t, flags, false, nil)
	o := &v1.Observation{Subject: string(item.Subject), Original: approve, Resolved: reject}
	f.sync(t, flags, []*v1.Observation{o})
	list, err := f.List(t.Context(), &v1.ListEvaluationsRequest{Task: flags})
	require.NoError(t, err)
	require.EqualValues(t, 1, list.GetScore().GetOriginal().GetWrongApprovals())
	o.Resolved = none
	f.sync(t, flags, []*v1.Observation{o})
	list, err = f.List(t.Context(), &v1.ListEvaluationsRequest{Task: flags})
	require.NoError(t, err)
	require.Zero(t, list.GetScore().GetReviewed())
	require.EqualValues(t, 1, list.GetScore().GetBlind())
}

func TestBudgetIsReservedBeforeIOAndFailuresCannotBuyARetryOrPass(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	live := f.seed(t, flags, false, nil)
	f.sync(t, flags, []*v1.Observation{{Subject: string(live.Subject), Original: reject, Resolved: approve}})
	base, err := f.current(ctx, flags)
	require.NoError(t, err)
	start := func(limit float64) string {
		req := &v1.StartEvaluationRunRequest{Id: uuid.NewString(), Task: flags, BasePolicy: base.fingerprint(), Effort: "high", MaxDollars: limit}
		_, err := f.Start(ctx, req)
		require.NoError(t, err)
		return req.GetId()
	}
	unfunded := start(0.00001)
	ok, err := f.step(ctx)
	require.NoError(t, err)
	require.False(t, ok)
	stopped, err := f.RunByID(ctx, unfunded)
	require.NoError(t, err)
	require.Equal(t, "incomplete", stopped.GetStatus())
	require.EqualValues(t, 6, stopped.GetFailed())
	require.Empty(t, f.model.questions)
	run := start(1)
	f.model.err = calls.ErrUnavailable
	ok, err = f.step(ctx)
	require.True(t, ok)
	require.ErrorIs(t, err, ErrUnavailable)
	first, err := f.RunByID(ctx, run)
	require.NoError(t, err)
	require.Positive(t, first.GetDollars())
	require.EqualValues(t, 1, first.GetFailed())
	f.config.MonthlyDollars = first.GetDollars()
	ok, err = f.step(ctx)
	require.NoError(t, err)
	require.False(t, ok)
	require.Len(t, f.model.questions, 1)
	last, err := f.RunByID(ctx, run)
	require.NoError(t, err)
	require.EqualValues(t, 6, last.GetFailed())
	require.InDelta(t, first.GetDollars(), last.GetDollars(), 1e-10)
	f.config.MonthlyDollars = 2
	f.config.ArbitrationDollars = 0.0001
	start(1)
	ok, err = f.step(ctx)
	require.NoError(t, err)
	require.False(t, ok)
	require.Len(t, f.model.questions, 1)
}

func TestTwoLabelsGiveBothSetsAndOnlyTuningIsUsedToCalibrateTheSecondJudge(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	f.config.FlagSubmission.CalibrationLimit = 3
	a, b := f.seed(t, flags, false, nil), f.seed(t, flags, false, nil)
	facts := []*v1.Observation{
		{Subject: string(a.Subject), Original: reject, Resolved: approve},
		{Subject: string(b.Subject), Original: reject, Resolved: reject},
	}
	f.sync(t, flags, facts)
	before, err := f.selectCases(ctx, flags, false)
	require.NoError(t, err)
	require.Len(t, before, 1)
	training, err := f.selectCases(ctx, flags, true)
	require.NoError(t, err)
	require.Len(t, training, 1)
	require.NotEqual(t, before[0].id, training[0].id)
	for range 2 {
		require.NoError(t, f.schedule(ctx))
	}
	trial, err := f.take(ctx, f.clock.Now())
	require.NoError(t, err)
	var caseID uuid.UUID
	require.NoError(t, f.db.On(ctx).QueryRowContext(ctx, `SELECT case_id FROM eval_attempts WHERE id=$1 AND kind='calibration'`, trial.id).Scan(&caseID))
	require.Equal(t, training[0].id, caseID)
	noneLeft, err := f.take(ctx, f.clock.Now())
	require.NoError(t, err)
	require.Equal(t, uuid.Nil, noneLeft.id)
	newer := f.seed(t, flags, false, nil)
	f.sync(t, flags, []*v1.Observation{{Subject: string(newer.Subject), Original: review, Resolved: approve}})
	after, err := f.selectCases(ctx, flags, false)
	require.NoError(t, err)
	require.Contains(t, after, before[0])
	require.NotContains(t, after, training[0])
	f.review(t, before[0].id.String(), approve, true)
	f.review(t, before[0].id.String(), approve, false)
	after, err = f.selectCases(ctx, flags, false)
	require.NoError(t, err)
	for _, c := range after {
		require.NotEqual(t, before[0].id, c.id, "an exposed pin must not return to holdout")
	}
}

func TestAnOperatorWhoResolvedTheDoubtBeforeTheWorkerPreventsTheCall(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	item := f.seed(t, chat, false, nil)
	o := &v1.Observation{Subject: string(item.Subject), Original: review, NeedsOpinion: true}
	f.sync(t, chat, []*v1.Observation{o})
	require.NoError(t, f.schedule(ctx))
	o.Resolved = dismiss
	f.sync(t, chat, []*v1.Observation{o})
	ok, err := f.step(ctx)
	require.NoError(t, err)
	require.False(t, ok)
	require.Empty(t, f.model.questions)
	opinion, err := f.Opinion(ctx, &v1.GetOpinionRequest{Task: chat, Subject: string(item.Subject)})
	require.NoError(t, err)
	require.Zero(t, opinion.GetOpinion())
}

func TestAModerationCorrectionUpdatesTheImportedOutcomeButNeverOverwritesAnExplicitReview(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	item := f.seed(t, chat, false, nil)
	o := &v1.Observation{Subject: string(item.Subject), Original: dismiss, Resolved: act}
	f.sync(t, chat, []*v1.Observation{o})
	f.clock.Advance(7 * time.Hour)
	require.Equal(t, []string{o.GetSubject()}, f.sync(t, chat, nil).GetSubjects())
	o.Resolved = dismiss
	f.sync(t, chat, []*v1.Observation{o})
	o.Resolved = none
	f.sync(t, chat, []*v1.Observation{o})
	record, err := f.Get(ctx, item.ID.String())
	require.NoError(t, err)
	require.Equal(t, dismiss, record.GetItem().GetReference())
	f.review(t, item.ID.String(), review, false)
	o.Resolved = act
	f.sync(t, chat, []*v1.Observation{o})
	record, err = f.Get(ctx, item.ID.String())
	require.NoError(t, err)
	require.Equal(t, review, record.GetItem().GetReference())
	require.Equal(t, "correction", record.GetItem().GetSource())
}

func TestAbandonedAndUnreadableOpinionsDoNotHoldUpTheQueue(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	obs := make([]*v1.Observation, 0, 4)
	for range 4 {
		current := f.seed(t, flags, false, nil)
		obs = append(obs, &v1.Observation{Subject: string(current.Subject), Original: review, NeedsOpinion: true})
	}
	f.sync(t, flags, obs)
	require.NoError(t, f.schedule(ctx))
	work, err := f.take(ctx, f.clock.Now())
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, work.id)
	ok, err := f.step(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = f.step(ctx)
	require.NoError(t, err)
	require.False(t, ok, "two hourly slots were already spent")
	f.clock.Advance(4 * time.Minute)
	require.NoError(t, f.schedule(ctx))
	answers := f.sync(t, flags, nil).GetAnswers()
	require.Len(t, answers, 1)
	f.sync(t, flags, nil, &v1.Projection{AttemptId: answers[0].GetAttemptId()})
	list, err := f.List(ctx, &v1.ListEvaluationsRequest{Task: flags})
	require.NoError(t, err)
	require.EqualValues(t, 2, list.GetPending())
	require.EqualValues(t, 2, list.GetFailed())
	require.Zero(t, list.GetScore().GetOpinions())
	f.clock.Advance(time.Hour)
	ok, err = f.step(ctx)
	require.NoError(t, err)
	require.True(t, ok)
	require.NotEqual(t, work.question.Subject, f.model.questions[1].Subject)
}

func TestScoreDistinguishesAReferralFromAWrongSeverityAndACoarseOutcome(t *testing.T) {
	s := &v1.Score{}
	count(s, none, reject)
	count(s, reject, none)
	count(s, review, approve)
	count(s, dismiss, review)
	count(s, act, severe)
	count(s, severe, act)
	count(s, offence, act)
	count(s, offence, severe)
	count(s, dismiss, severe)
	count(s, act, dismiss)
	require.EqualValues(t, 8, s.GetTotal())
	require.EqualValues(t, 3, s.GetCorrect())
	require.EqualValues(t, 1, s.GetDeferred())
	require.EqualValues(t, 1, s.GetUnsafe())
	require.EqualValues(t, 1, s.GetWrongActions())
	require.EqualValues(t, 1, s.GetMissedActions())
	require.EqualValues(t, 1, s.GetWrongSeverity())
	require.EqualValues(t, 2, s.GetWrongSevere())
}

func TestGateRefusesAHiddenRegressionAnEmptySplitOrASingleWrongPin(t *testing.T) {
	r := &v1.EvaluationRun{Calls: 12, Complete: 12, Baseline: &v1.Score{Total: 6, Correct: 5}, Candidate: &v1.Score{Total: 6, Correct: 5}}
	comparison{pinned: true, baseWins: 2, candidateWins: 2, id: "pin"}.apply(r)
	comparison{baseWins: 3, candidateWins: 3, id: "private"}.apply(r)
	require.Equal(t, "fail", status(r))
	require.Len(t, r.GetFlips(), 1)
	require.Equal(t, "pin", r.GetFlips()[0].GetId())
	r.BrokenPins = 0
	r.Regressions = 1
	require.Equal(t, "fail", status(r))
	r.Regressions = 0
	r.Candidate.WrongSevere = 1
	require.Equal(t, "fail", status(r))
	r.Candidate.WrongSevere = 0
	r.Holdout = 0
	require.Equal(t, "incomplete", status(r))
}

func TestSkippingDoesNotBecomeAReferenceAndAnActualAppealReopensIt(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	live := f.seed(t, flags, false, nil)
	o := &v1.Observation{Subject: string(live.Subject), Original: reject}
	f.sync(t, flags, []*v1.Observation{o})
	before, err := f.Get(ctx, live.ID.String())
	require.NoError(t, err)
	skipped, err := f.Review(ctx, &v1.ReviewEvaluationRequest{Id: live.ID.String(), Revision: before.GetItem().GetRevision(), Skip: true})
	require.NoError(t, err)
	require.True(t, skipped.GetReview().GetItem().GetSkipped())
	require.Empty(t, skipped.GetReview().GetItem().GetOriginal())
	o.Resolved = approve
	f.sync(t, flags, []*v1.Observation{o})
	after, err := f.Get(ctx, live.ID.String())
	require.NoError(t, err)
	require.False(t, after.GetItem().GetSkipped())
	require.Equal(t, "moderation", after.GetItem().GetSource())
	require.Equal(t, approve, after.GetItem().GetReference())
}
