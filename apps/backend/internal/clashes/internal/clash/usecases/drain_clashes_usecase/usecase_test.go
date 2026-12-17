package drain_clashes_usecase_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/drain_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type hungStore struct{}

func (hungStore) Cancellable(ctx context.Context, _ []clash.Kind) ([]clash.ID, error) {
	<-ctx.Done()
	return nil, fmt.Errorf("the read hung: %w", ctx.Err())
}

type reconciler struct{ called bool }

func (r *reconciler) Execute(context.Context) error {
	r.called = true
	return nil
}

func TestADrainWhoseReadHangsIsCut(t *testing.T) {
	advance := &reconciler{}
	drain := drain_clashes_usecase.New(clashtx.Runner{}, hungStore{}, advance, cptime.SystemClock{}, 100*time.Millisecond,
		[]clash.Kind{clash.KindReal, clash.KindTest}, nil)

	began := time.Now()
	err := drain.Execute(t.Context())

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(began), time.Second)
	assert.False(t, advance.called)
}
