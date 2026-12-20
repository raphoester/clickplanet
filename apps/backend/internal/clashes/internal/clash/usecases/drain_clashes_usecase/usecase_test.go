package drain_clashes_usecase_test

import (
	"context"
	"errors"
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

type store struct{ kinds []clash.Kind }

func (s *store) Cancellable(_ context.Context, kinds []clash.Kind) ([]clash.ID, error) {
	s.kinds = kinds
	return nil, nil
}

func TestTheDrainRechecksThePauseBeforeEachTick(t *testing.T) {
	clashes, advance := &store{}, &reconciler{}
	paused, checkErr := false, errors.New("no freeze status")
	drain := drain_clashes_usecase.New(clashtx.Runner{}, clashes, advance, cptime.SystemClock{}, time.Second,
		[]clash.Kind{clash.KindTest}, func(context.Context) (bool, error) { return paused, checkErr })

	require.ErrorIs(t, drain.Execute(t.Context()), checkErr)
	assert.Nil(t, clashes.kinds)
	assert.False(t, advance.called)

	paused, checkErr = true, nil
	require.NoError(t, drain.Execute(t.Context()))
	assert.ElementsMatch(t, []clash.Kind{clash.KindReal, clash.KindTest}, clashes.kinds)
	assert.True(t, advance.called, "release the locks of cancelled clashes")

	paused = false
	require.NoError(t, drain.Execute(t.Context()))
	assert.Equal(t, []clash.Kind{clash.KindTest}, clashes.kinds)
}
