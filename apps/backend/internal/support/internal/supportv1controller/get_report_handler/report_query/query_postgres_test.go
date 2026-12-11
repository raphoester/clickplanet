package report_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports/postgres_report_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_report_handler/report_query"
)

func TestAReportIsReadAsPlayerReportedToldIt(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "support", migrations.FS)
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	id, reporter, reported := uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"), reports.AccountID{15: 1}, reports.AccountID{15: 2}
	report, err := reports.Snapshot{
		ID: reports.ReportID(id), Reporter: reporter, Reported: reported, At: at,
		Complaint: reports.Complaint{Reason: reports.ReasonChatAbuse, Text: "a slur", Message: "m-1"},
	}.Restore()
	require.NoError(t, err)
	require.NoError(t, postgres_report_store.New(db).Save(t.Context(), report))
	query := report_query.NewPostgresQuery(db)

	read, err := query.Report(t.Context(), id)
	require.NoError(t, err)

	assert.True(t, proto.Equal(&supportv1.GetReportResponse{
		ReportId: id.String(), ReporterAccountId: uuid.UUID(reporter).String(), ReportedAccountId: uuid.UUID(reported).String(),
		Reason: supportv1.ReportReason_REPORT_REASON_CHAT_ABUSE, Text: "a slur", MessageId: "m-1",
		ReportedAt: timestamppb.New(at),
	}, read), "%v", read)
	_, err = query.Report(t.Context(), uuid.New())
	require.ErrorIs(t, err, report_query.ErrUnknownReport)
}
