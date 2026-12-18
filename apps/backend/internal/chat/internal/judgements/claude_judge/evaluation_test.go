package claude_judge

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	support "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

type outcomes struct{ asked []string }

func (o *outcomes) GetReportOutcomes(_ context.Context, r *connect.Request[support.GetReportOutcomesRequest]) (*connect.Response[support.GetReportOutcomesResponse], error) {
	o.asked = append(o.asked, r.Msg.GetReportIds()...)
	result := map[string]support.ReportOutcome{}
	for _, id := range o.asked {
		result[id] = support.ReportOutcome_REPORT_OUTCOME_ACTED
	}
	return connect.NewResponse(&support.GetReportOutcomesResponse{Outcomes: result}), nil
}

func TestTheChatImportsModerationOutcomesButNeverEscalatesSensitiveCases(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "chat", migrations.FS)
	ctx := t.Context()
	for _, test := range []struct {
		verdict, why string
		expected     v1.Decision
		sensitive    bool
	}{
		{"dismissed", "no offence", v1.Decision_DECISION_DISMISS, false},
		{"acted", "offence 2 (chat): x; 1 message removed, muted 15 minutes", v1.Decision_DECISION_MUTE_15_MIN, false},
		{"acted", "offence 4 (gifs): x; 1 message removed, muted 24 hours from the GIFs", v1.Decision_DECISION_MUTE_24_HOURS, false},
		{"left_open", "child_safety: urgent", v1.Decision_DECISION_REVIEW, true},
		{"left_open", "self_harm: urgent", v1.Decision_DECISION_REVIEW, true},
		{"left_open", "unsure: the judge cannot judge it: the model refused", v1.Decision_DECISION_REVIEW, true},
		{"left_open", "unsure: ambiguous", v1.Decision_DECISION_REVIEW, false},
	} {
		id := uuid.NewString()
		o := &outcomes{}
		_, err := db.On(ctx).ExecContext(ctx, `INSERT INTO judgements(report_id,verdict,reason,judged_at,judged,flagged) VALUES($1,$2,$3,now(),true,false)`, id, test.verdict, test.why)
		require.NoError(t, err)
		list, err := observations(ctx, db, o, []string{id})
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, test.expected, list[0].GetOriginal())
		require.Equal(t, test.sensitive, list[0].GetSensitive())
		require.Equal(t, test.why == "unsure: ambiguous", list[0].GetNeedsOpinion())
		if !test.sensitive {
			require.Equal(t, v1.Decision_DECISION_ACT, list[0].GetResolved())
			require.Equal(t, []string{id}, o.asked)
		} else {
			require.Empty(t, o.asked)
			require.Zero(t, list[0].GetResolved())
		}
	}
}

func TestEarlierTranscriptsCannotInventAPlayerHistory(t *testing.T) {
	a := &v1.ToProject{Answer: `{"category":"offence","severe":true,"offending":["m1"],"what":"example","why":"example"}`}
	d, _ := project(a)
	require.Equal(t, v1.Decision_DECISION_ACT, d)
	a.ReplayContext = []byte(`{"Eligible":[{"ID":"m1"}]}`)
	d, _ = project(a)
	require.Equal(t, v1.Decision_DECISION_MUTE_1_HOUR, d)
	a.ReplayContext = []byte(`{"Eligible":[{"ID":"m2"}]}`)
	d, _ = project(a)
	require.Equal(t, v1.Decision_DECISION_REVIEW, d)
	a.Answer = "{}"
	d, _ = project(a)
	require.Equal(t, v1.Decision_DECISION_UNSPECIFIED, d)
}
