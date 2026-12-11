package calls

import "context"

type Storage interface {
	Save(ctx context.Context, saved ...Call) error
	Call(ctx context.Context, id CallID) (Call, error)
	CallsOf(ctx context.Context, task Task, subject Subject) ([]Call, error)
}
