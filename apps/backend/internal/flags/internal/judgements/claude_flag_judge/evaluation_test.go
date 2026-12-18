package claude_flag_judge

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestOnlyHumanOutcomesBecomeReferencesAndOnlyPendingPaidDoubtsGetAdvice(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	ctx := t.Context()
	account := catalog.AccountID(uuid.New())
	id := submissions.SubmissionID(uuid.New())
	s := submissions.Restored(submissions.TestWaiting(id, account, time.Now()))
	require.NoError(t, postgres_submission_store.New(db).Save(ctx, s))
	read := func() *v1.Observation {
		result, err := observations(ctx, db, []string{id.String()})
		require.NoError(t, err)
		require.Len(t, result, 1)
		return result[0]
	}
	change := func(sql string, args ...any) {
		_, err := db.On(ctx).ExecContext(ctx, sql, args...)
		require.NoError(t, err)
	}
	change(`INSERT INTO judgements (submission_id,verdict,why,judged_at) VALUES($1,'unsure','unclear',now())`, id.String())
	require.False(t, read().GetNeedsOpinion())
	change(`INSERT INTO time_held (grant_id,submission_id,period,held_at) VALUES('a',$1,'month',now())`, id.String())
	require.True(t, read().GetNeedsOpinion())
	change(`UPDATE submissions SET state='rejected' WHERE id=$1`, id.String())
	require.Equal(t, v1.Decision_DECISION_REJECT, read().GetResolved())
	change(`UPDATE judgements SET verdict='reject' WHERE submission_id=$1`, id.String())
	require.Zero(t, read().GetResolved(), "an automatic rejection is no reference")
	change(`INSERT INTO appeals(submission_id,account_id,reason,note,state,asked_at,decided_at) VALUES($1,$2,'other','note','asked',now(),now())`, id.String(), uuid.UUID(account))
	require.True(t, read().GetSensitive())
	change(`UPDATE appeals SET state='answered' WHERE submission_id=$1`, id.String())
	require.Equal(t, v1.Decision_DECISION_REJECT, read().GetResolved())
	change(`UPDATE submissions SET state='approved' WHERE id=$1`, id.String())
	require.Equal(t, v1.Decision_DECISION_APPROVE, read().GetResolved())
	change(`DELETE FROM appeals WHERE submission_id=$1`, id.String())
	change(`UPDATE judgements SET verdict='approve' WHERE submission_id=$1`, id.String())
	change(`UPDATE submissions SET state='opened', flag='test' WHERE id=$1`, id.String())
	change(`INSERT INTO flags (id,name,state,decided_at,ends_at,picture_hash,picture_width,picture_height,
 picture_stretch,picture_focus_x,picture_focus_y,pin_latitude,pin_longitude)
 SELECT flag,name,'closed',now(),now(),picture_hash,picture_width,picture_height,picture_stretch,
 picture_focus_x,picture_focus_y,pin_latitude,pin_longitude FROM submissions WHERE id=$1`, id.String())
	require.Zero(t, read().GetResolved(), "automatic expiry is not a rejection")
	change(`UPDATE flags SET state='removed' WHERE id='test'`)
	require.Equal(t, v1.Decision_DECISION_REJECT, read().GetResolved())
	change(`UPDATE flags SET name=name||' edited' WHERE id='test'`)
	require.Zero(t, read().GetResolved(), "a different design cannot condemn this submission")
	// A paid submission cannot be replaced. A different, replaced draft has no row at all.
	id = submissions.SubmissionID(uuid.New())
	require.Zero(t, read().GetOriginal())
	require.Zero(t, read().GetResolved())
}

func TestProjectUsesTheGamesRejectionRules(t *testing.T) {
	for answer, want := range map[string]v1.Decision{
		`{"verdict":"approve","why":"fine"}`:                         v1.Decision_DECISION_APPROVE,
		`{"verdict":"reject","reason":"other","note":""}`:            v1.Decision_DECISION_REVIEW,
		`{"verdict":"reject","reason":"other","note":"explanation"}`: v1.Decision_DECISION_REJECT,
		`{}`: v1.Decision_DECISION_UNSPECIFIED,
	} {
		got, _ := project(&v1.ToProject{Answer: answer})
		require.Equal(t, want, got)
	}
}
