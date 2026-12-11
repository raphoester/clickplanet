// Package call_facts reads a call's facts out of the calls table, for the reads that show them.
package call_facts

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

var (
	ErrUnknownTask   = errors.New("a task the wire does not name")
	ErrUnknownOrigin = errors.New("an origin the wire does not name")
)

var tasks = map[string]arbitrationv1.Task{
	"flag_submission": arbitrationv1.Task_TASK_FLAG_SUBMISSION,
	"chat_report":     arbitrationv1.Task_TASK_CHAT_REPORT,
}

var origins = map[string]arbitrationv1.Origin{
	"live":       arbitrationv1.Origin_ORIGIN_LIVE,
	"backfilled": arbitrationv1.Origin_ORIGIN_BACKFILLED,
}

// The columns Scan reads, in its order.
const Columns = `calls.id, calls.task, calls.subject, calls.origin, calls.model, calls.effort, calls.stop_reason,
	calls.input_tokens, calls.cache_write_tokens, calls.cache_read_tokens, calls.output_tokens, calls.dollars,
	calls.asked_at, calls.answered_at, calls.erased_at`

type Row interface {
	Scan(dest ...any) error
}

// Scan reads Columns, then the extra columns the caller selected after them.
func Scan(row Row, extra ...any) (*arbitrationv1.CallFacts, error) {
	var (
		facts                                arbitrationv1.CallFacts
		id                                   uuid.UUID
		task, origin                         string
		input, cacheWrite, cacheRead, output int64
		askedAt, answeredAt                  time.Time
		erasedAt                             sql.NullTime
	)
	columns := append([]any{
		&id, &task, &facts.Subject, &origin, &facts.Model, &facts.Effort, &facts.StopReason, &input, &cacheWrite,
		&cacheRead, &output, &facts.Dollars, &askedAt, &answeredAt, &erasedAt,
	}, extra...)
	if err := row.Scan(columns...); err != nil {
		return nil, err //nolint:wrapcheck // the caller names what it read.
	}
	var known bool
	if facts.Task, known = tasks[task]; !known {
		return nil, fmt.Errorf("%w: %q", ErrUnknownTask, task)
	}
	if facts.Origin, known = origins[origin]; !known {
		return nil, fmt.Errorf("%w: %q", ErrUnknownOrigin, origin)
	}
	facts.CallId = id.String()
	facts.InputTokens, facts.CacheWriteTokens = uint64(input), uint64(cacheWrite) //nolint:gosec // the API's counts, never negative.
	facts.CacheReadTokens, facts.OutputTokens = uint64(cacheRead), uint64(output) //nolint:gosec // as above.
	facts.AskedAt, facts.AnsweredAt = timestamppb.New(askedAt), timestamppb.New(answeredAt)
	if erasedAt.Valid {
		facts.ErasedAt = timestamppb.New(erasedAt.Time)
	}
	return &facts, nil
}
