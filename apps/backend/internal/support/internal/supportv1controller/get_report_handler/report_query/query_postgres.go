package report_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var (
	ErrUnknownReport = errors.New("no report is kept under this id")
	ErrUnknownReason = errors.New("a reason the wire does not name")
)

var reasons = map[string]supportv1.ReportReason{
	"cheating":   supportv1.ReportReason_REPORT_REASON_CHEATING,
	"chat_abuse": supportv1.ReportReason_REPORT_REASON_CHAT_ABUSE,
	"bad_name":   supportv1.ReportReason_REPORT_REASON_BAD_NAME,
	"other":      supportv1.ReportReason_REPORT_REASON_OTHER,
}

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Report(ctx context.Context, id uuid.UUID) (*supportv1.GetReportResponse, error) {
	var (
		reporter, reported uuid.UUID
		reason             string
		at                 time.Time
		report             = supportv1.GetReportResponse{ReportId: id.String()}
	)
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT reporter_account_id, reported_account_id, reason, text, message_id, created_at FROM reports WHERE id = $1
	`, id).Scan(&reporter, &reported, &reason, &report.Text, &report.MessageId, &at)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("%w: %s", ErrUnknownReport, id)
	case err != nil:
		return nil, fmt.Errorf("failed to read the report: %w", err)
	}
	var known bool
	if report.Reason, known = reasons[reason]; !known {
		return nil, fmt.Errorf("%w: %q", ErrUnknownReason, reason)
	}
	report.ReporterAccountId, report.ReportedAccountId = reporter.String(), reported.String()
	report.ReportedAt = timestamppb.New(at)
	return &report, nil
}
