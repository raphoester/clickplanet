package decision_facts

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
)

var ErrUnknownOrigin = errors.New("an origin the wire does not name")

var origins = map[string]arbitrationv1.Origin{
	"live":       arbitrationv1.Origin_ORIGIN_LIVE,
	"backfilled": arbitrationv1.Origin_ORIGIN_BACKFILLED,
}

const Columns = `decisions.id, decisions.task, decisions.subject, decisions.origin, decisions.model, decisions.effort, decisions.stop_reason,
	decisions.input_tokens, decisions.cache_write_tokens, decisions.cache_read_tokens, decisions.output_tokens, decisions.dollars,
	decisions.asked_at, decisions.answered_at, decisions.erased_at, decisions.marked_at, decisions.note, decisions.learn`

func Of(s decisions.Snapshot) *arbitrationv1.DecisionFacts {
	facts := &arbitrationv1.DecisionFacts{
		DecisionId: s.ID.String(), TaskName: string(s.Task), Subject: string(s.Subject),
		Origin: origins[string(s.Origin)], Model: s.Model, Effort: s.Effort, StopReason: s.StopReason,
		InputTokens: uint64(max(0, s.Usage.Input)), CacheWriteTokens: uint64(max(0, s.Usage.CacheWrite)),
		CacheReadTokens: uint64(max(0, s.Usage.CacheRead)), OutputTokens: uint64(max(0, s.Usage.Output)),
		Dollars: s.Dollars, AskedAt: timestamppb.New(s.AskedAt), AnsweredAt: timestamppb.New(s.AnsweredAt),
	}
	if !s.ErasedAt.IsZero() {
		facts.ErasedAt = timestamppb.New(s.ErasedAt)
	}
	if !s.MarkedAt.IsZero() {
		facts.Mark = &arbitrationv1.WrongMark{MarkedAt: timestamppb.New(s.MarkedAt), Note: s.Note, Learn: s.Learn}
	}
	return facts
}

type Row interface {
	Scan(dest ...any) error
}

func Scan(row Row, extra ...any) (*arbitrationv1.DecisionFacts, error) {
	var (
		s                  decisions.Snapshot
		id                 uuid.UUID
		erasedAt, markedAt sql.NullTime
	)
	columns := append([]any{
		&id, &s.Task, &s.Subject, &s.Origin, &s.Model, &s.Effort, &s.StopReason, &s.Usage.Input, &s.Usage.CacheWrite,
		&s.Usage.CacheRead, &s.Usage.Output, &s.Dollars, &s.AskedAt, &s.AnsweredAt, &erasedAt, &markedAt, &s.Note, &s.Learn,
	}, extra...)
	if err := row.Scan(columns...); err != nil {
		return nil, fmt.Errorf("read decision facts: %w", err)
	}
	if _, known := origins[string(s.Origin)]; !known {
		return nil, fmt.Errorf("%w: %q", ErrUnknownOrigin, s.Origin)
	}
	s.ID = decisions.DecisionID(id)
	s.ErasedAt = erasedAt.Time
	s.MarkedAt = markedAt.Time
	return Of(s), nil
}
