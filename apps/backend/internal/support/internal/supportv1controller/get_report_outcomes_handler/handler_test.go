package get_report_outcomes_handler_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_report_outcomes_handler"
)

func TestOutcomesExcludeTheChatJudgesOwnClosuresAndAllCommentText(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "support", migrations.FS)
	ctx := t.Context()
	h := get_report_outcomes_handler.GetReportOutcomesHandler{DB: db}
	human, automatic := uuid.NewString(), uuid.NewString()
	for id, comment := range map[string]string{human: "private decision", automatic: "Claude judge: no offence"} {
		_, err := db.On(ctx).ExecContext(ctx, `INSERT INTO reports(id,reporter_account_id,reported_account_id,reason,text,message_id,created_at)
   VALUES($1,$2,$3,'other','private text','',now())`, id, uuid.New(), uuid.New())
		require.NoError(t, err)
		_, err = db.On(ctx).ExecContext(ctx, `INSERT INTO report_decisions(report_id,outcome,comment,decided_at) VALUES($1,'dismissed',$2,now())`, id, comment)
		require.NoError(t, err)
	}
	res, err := h.GetReportOutcomes(ctx, connect.NewRequest(&v1.GetReportOutcomesRequest{ReportIds: []string{human, automatic, uuid.NewString()}}))
	require.NoError(t, err)
	require.Equal(t, map[string]v1.ReportOutcome{human: v1.ReportOutcome_REPORT_OUTCOME_DISMISSED}, res.Msg.GetOutcomes())
	_, err = h.GetReportOutcomes(ctx, connect.NewRequest(&v1.GetReportOutcomesRequest{ReportIds: make([]string, 101)}))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
