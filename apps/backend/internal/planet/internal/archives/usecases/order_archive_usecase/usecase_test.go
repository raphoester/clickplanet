package order_archive_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/order_archive_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	seasonTwo = time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)
	now       = seasonTwo.Add(80 * time.Hour)
)

type store struct {
	head    ledger.Position
	orders  []archives.Order
	counted []ledger.Position
}

func (s *store) Before(_ context.Context, at time.Time) (ledger.Position, error) {
	return ledger.Position(at.Sub(seasonTwo.Add(-24*time.Hour)) / time.Second), nil //nolint:gosec // never negative here.
}

func (s *store) Head(context.Context) (ledger.Position, error) { return s.head, nil }

func (s *store) Count(_ context.Context, before ledger.Position) (archives.Count, error) {
	s.counted = append(s.counted, before)
	return archives.Count{Before: before, Left: 120, Archived: int64(len(s.orders))}, nil
}

func (s *store) Order(_ context.Context, order archives.Order) error {
	s.orders = append(s.orders, order)
	return nil
}

func setup(t *testing.T, head ledger.Position) (*order_archive_usecase.UseCase, *store) {
	t.Helper()
	applied := resets.NewMemoryStore()
	_, err := applied.Keep(t.Context(), resets.Reset{ID: "season-2", At: seasonTwo})
	require.NoError(t, err)
	kept := &store{head: head}
	return order_archive_usecase.New(applied, kept, cptime.NewFixedClock(now)), kept
}

func TestAnOrderKeepsTheFirstPositionTheResetsMapKeptAndCountsWhatMoves(t *testing.T) {
	useCase, kept := setup(t, 200_000)

	dry, err := useCase.Execute(t.Context(), order_archive_usecase.Command{Reset: "season-2", DryRun: true})
	require.NoError(t, err)
	assert.Empty(t, kept.orders, "a dry run orders nothing")
	count, err := useCase.Execute(t.Context(), order_archive_usecase.Command{Reset: "season-2"})
	require.NoError(t, err)

	assert.Equal(t, archives.Count{Before: 86_400, Left: 120}, dry)
	assert.Equal(t, archives.Count{Before: 86_400, Left: 120, Archived: 1}, count)
	assert.Equal(t, []archives.Order{{Reset: "season-2", Before: 86_400, At: now}}, kept.orders)
}

func TestAResetTheLedgersHeadHasNotPassedIsRefused(t *testing.T) {
	useCase, kept := setup(t, 86_399)

	_, err := useCase.Execute(t.Context(), order_archive_usecase.Command{Reset: "season-2", DryRun: true})
	require.ErrorIs(t, err, archives.ErrTooRecent)
	_, err = useCase.Execute(t.Context(), order_archive_usecase.Command{Reset: "season-2"})
	require.ErrorIs(t, err, archives.ErrTooRecent)

	assert.Empty(t, kept.orders)
}

func TestAResetNeverAppliedIsUnknown(t *testing.T) {
	useCase, kept := setup(t, 200_000)

	_, err := useCase.Execute(t.Context(), order_archive_usecase.Command{Reset: "season-9"})

	require.ErrorIs(t, err, resets.ErrUnknown)
	assert.Empty(t, kept.orders)
}

func TestAnArchiveTurnedOffRefusesEveryOrder(t *testing.T) {
	_, err := order_archive_usecase.Off{}.Execute(t.Context(), order_archive_usecase.Command{Reset: "season-2", DryRun: true})

	require.ErrorIs(t, err, archives.ErrOff)
}
