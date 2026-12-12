package save_inputs_usecase_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/usecases/save_inputs_usecase"
)

type recorder struct{ start time.Time }

func (r *recorder) Save(_ context.Context, start time.Time, _ save_inputs_usecase.In) error {
	r.start = start
	return nil
}

func TestOnlyCompleteUTCMonthsAndExplicitValidFigures(t *testing.T) {
	now := time.Date(2027, 1, 1, 1, 0, 0, 0, time.FixedZone("local", 2*60*60))
	clock := cptime.NewFixedClock(now)
	saved := &recorder{}
	save := save_inputs_usecase.New(saved, clock)
	valid := save_inputs_usecase.In{Month: "2026-11", Currency: "eur", Operator: cpsession.AccountID{15: 1}}
	for _, month := range []string{"", "2026-1", "2026-00", "2026-13", "2026-12", "2027-01", "2026-11-01", "0000-01"} {
		in := valid
		in.Month = month
		require.ErrorIs(t, save.Execute(t.Context(), in), save_inputs_usecase.ErrInvalid, month)
	}
	for _, code := range []string{"", "EUR", "u$d", "zzz", "xxx"} {
		in := valid
		in.Currency = code
		require.ErrorIs(t, save.Execute(t.Context(), in), save_inputs_usecase.ErrInvalid, code)
	}
	for _, costs := range [][]save_inputs_usecase.Cost{
		nil,
		{{Name: ""}},
		{{Name: " Host "}},
		{{Name: "x\ny"}},
		{{Name: strings.Repeat("x", 61)}},
		{{Name: "A"}, {Name: "a"}},
		{{Name: "Host", Amount: -1}},
		{{Name: "Host", Amount: 1 << 60}},
		make([]save_inputs_usecase.Cost, save_inputs_usecase.MaxCosts+1),
	} {
		in := valid
		in.Complete, in.Costs = true, costs
		require.ErrorIs(t, save.Execute(t.Context(), in), save_inputs_usecase.ErrInvalid)
	}
	in := valid
	in.Net = proto.Int64(-1 << 60)
	require.ErrorIs(t, save.Execute(t.Context(), in), save_inputs_usecase.ErrInvalid)
	assert.True(t, saved.start.IsZero())
	clock.Advance(time.Hour)
	in.Month, in.Net = "2026-12", proto.Int64(-1)
	require.NoError(t, save.Execute(t.Context(), in))
	assert.Equal(t, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), saved.start)
}
