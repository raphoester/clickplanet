package keep_totals_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/usecases/keep_totals_usecase"
)

var (
	seasonZeroEnds = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)
	seasonOneEnds  = seasonZeroEnds.Add(16*time.Hour + 28*24*time.Hour)
)

type plans struct{ reset []moments.BookID }

func (p plans) Plan(context.Context) (moments.Plan, error) {
	calendar := season.NewCalendar(
		season.Snapshot{Number: 0, Length: seasonZeroEnds.Sub(season.Origin)}.Restore(),
		season.Snapshot{Number: 1, Break: 16 * time.Hour, Length: 28 * 24 * time.Hour}.Restore(),
		season.Snapshot{Number: 2, Break: 16 * time.Hour, Length: 21 * 24 * time.Hour}.Restore(),
	)
	return moments.NewPlan(calendar, season.Cutoff(21*time.Hour), seasonOneEnds.Add(24*time.Hour), nil).
		With(moments.NewKnown(moments.Kept{Reset: p.reset}, moments.ArenasKept{})), nil
}

type store struct {
	kept map[season.Number]*planetv1.LedgerTotals
}

func (s *store) Kept(context.Context) ([]season.Number, error) {
	kept := make([]season.Number, 0, len(s.kept))
	for number := range s.kept {
		kept = append(kept, number)
	}
	return kept, nil
}

func (s *store) Keep(_ context.Context, number season.Number, totals *planetv1.LedgerTotals) error {
	s.kept[number] = totals
	return nil
}

type planet struct {
	asked   []season.Window
	failing error
}

func (p *planet) Totals(_ context.Context, window season.Window) (*planetv1.LedgerTotals, error) {
	p.asked = append(p.asked, window)
	if p.failing != nil {
		return nil, p.failing
	}
	return &planetv1.LedgerTotals{Takes: 1000 + uint64(window.Number)}, nil
}

func setup(reset ...moments.BookID) (*keep_totals_usecase.UseCase, *store, *planet) {
	kept, asked := &store{kept: map[season.Number]*planetv1.LedgerTotals{}}, &planet{}
	return keep_totals_usecase.New(plans{reset: reset}, kept, asked), kept, asked
}

func TestEachSealedSeasonsTotalsAreKeptOnceOldestFirst(t *testing.T) {
	useCase, kept, asked := setup("season-1", "season-2")

	done, err := useCase.Execute(t.Context())
	require.NoError(t, err)
	again, err := useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.Equal(t, []season.Number{0, 1}, done)
	assert.Empty(t, again)
	require.Len(t, asked.asked, 2)
	assert.Equal(t, season.Origin, asked.asked[0].StartsAt)
	assert.Equal(t, seasonZeroEnds, asked.asked[0].EndsAt)
	assert.Equal(t, uint64(1001), kept.kept[1].GetTakes())
}

func TestASeasonsTotalsWaitForTheMapAfterItToBeReset(t *testing.T) {
	useCase, kept, asked := setup("season-1")

	done, err := useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.Equal(t, []season.Number{0}, done)
	assert.Len(t, asked.asked, 1, "a revert may still change season 1")
	assert.NotContains(t, kept.kept, season.Number(1))
}

func TestTotalsPlanetDidNotAnswerAreAskedAtTheNextRun(t *testing.T) {
	useCase, kept, asked := setup("season-1", "season-2")
	asked.failing = errors.New("planet timed out")

	done, err := useCase.Execute(t.Context())
	require.ErrorIs(t, err, asked.failing)
	assert.Empty(t, done)
	assert.Len(t, asked.asked, 1, "the seasons after it wait")

	asked.failing = nil
	done, err = useCase.Execute(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []season.Number{0, 1}, done)
	assert.Len(t, kept.kept, 2)
}
