package stakes

import "context"

type Store interface {
	Stake(ctx context.Context, id ID) (Stake, bool, error)
	Open(ctx context.Context) ([]Stake, error)
	Save(ctx context.Context, stakes ...Stake) error
}
