package decision_marked_wrong_subscriber

import (
	"context"
	"fmt"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
)

type Reversal interface {
	Reverse(context.Context, judgements.ReportID, moderation.DecisionID) error
}

type Subscriber struct{ Reversal Reversal }

func (s Subscriber) Handle(ctx context.Context, event *v1.DecisionMarkedWrong) error {
	if event.GetTaskName() != judgements.Task || event.GetDecisionId() == "" {
		return nil
	}
	id, err := judgements.ReportIDOf(event.GetSubject())
	if err != nil {
		return nil
	}
	if err := s.Reversal.Reverse(ctx, id, moderation.DecisionID(event.GetDecisionId())); err != nil {
		return fmt.Errorf("reverse judgement: %w", err)
	}
	return nil
}
