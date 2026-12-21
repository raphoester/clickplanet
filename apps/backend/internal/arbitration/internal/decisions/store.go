package decisions

import "context"

type Storage interface {
	Save(ctx context.Context, saved ...Decision) error
	Decision(ctx context.Context, id DecisionID) (Decision, error)
}
