package submissions_query

import (
	"context"
	"fmt"
	"time"

	"github.com/lib/pq"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissionmessage"
)

// Unpaid is every submission approved at approvedAfter or later and not opened, with no time paid, whose name no other
// flag holds now, the newest approval first: each one its founder could pay for today. An approved submission's
// decided_at is its approval, and its picture is public.
func (q PostgresQuery) Unpaid(ctx context.Context, approvedAfter time.Time) (*flagsv1.ListUnpaidSubmissionsResponse, error) {
	rows, err := q.read(ctx, `SELECT `+columns+from+`
		WHERE s.state = 'approved' AND s.decided_at >= $1 AND NOT `+paid+` AND NOT `+nameTaken(2)+`
		ORDER BY s.decided_at DESC, s.id`,
		approvedAfter.UTC(), pq.Array(builtInNames))
	if err != nil {
		return nil, fmt.Errorf("failed to read the submissions approved and not paid for: %w", err)
	}
	unpaid := make([]*flagsv1.UnpaidSubmission, 0, len(rows))
	for _, row := range rows {
		message := q.messages.Submission(row, submissionmessage.Reviews{})
		unpaid = append(unpaid, &flagsv1.UnpaidSubmission{
			Id: row.ID.String(), AccountId: row.Account.String(), Name: row.Name.String(),
			PictureUrl: message.GetPicture().GetUrl(), ApprovedAt: timestamppb.New(row.DecidedAt),
		})
	}
	return &flagsv1.ListUnpaidSubmissionsResponse{Submissions: unpaid}, nil
}
