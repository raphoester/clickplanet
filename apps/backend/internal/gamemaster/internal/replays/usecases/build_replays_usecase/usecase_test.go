package build_replays_usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/usecases/build_replays_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
)

var seasonZeroEnds = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)

type plans struct{ reset []moments.BookID }

func (p plans) Plan(context.Context) (moments.Plan, error) {
	calendar := season.NewCalendar(
		season.Snapshot{Number: 0, Length: seasonZeroEnds.Sub(season.Origin), Finale: season.Finale{
			Length: 2 * time.Hour, Set: "rush", Description: "Triple points.", Times: schedule.Times(3),
		}}.Restore(),
		season.Snapshot{Number: 1, Break: 16 * time.Hour, Length: 28 * 24 * time.Hour}.Restore(),
	)
	return moments.NewPlan(calendar, season.Cutoff(21*time.Hour), seasonZeroEnds.Add(24*time.Hour), nil).
		With(moments.NewKnown(moments.Kept{Reset: p.reset}, moments.ArenasKept{})), nil
}

type store struct{ kept map[replays.Part]replays.Key }

func (s *store) Built(context.Context) ([]replays.Part, error) {
	built := make([]replays.Part, 0, len(s.kept))
	for part := range s.kept {
		built = append(built, part)
	}
	return built, nil
}

func (s *store) Keep(_ context.Context, part replays.Part, key replays.Key) error {
	s.kept[part] = key
	return nil
}

type planet struct {
	asked   []replays.Frames
	failing error
}

func (p *planet) History(_ context.Context, frames replays.Frames) (*planetv1.MapHistory, error) {
	p.asked = append(p.asked, frames)
	if p.failing != nil {
		return nil, p.failing
	}
	return &planetv1.MapHistory{Eras: []*planetv1.BoardEra{{Board: frames.Step.String()}}}, nil
}

type bucket struct {
	written map[replays.Key]*planetv1.MapHistory
}

func (b *bucket) Write(_ context.Context, part replays.Part, history *planetv1.MapHistory) (replays.Key, error) {
	key := replays.Key(fmt.Sprintf("%d/%t", part.Season, part.Finale))
	b.written[key] = history
	return key, nil
}

func setup(reset ...moments.BookID) (*build_replays_usecase.UseCase, *store, *planet, *bucket) {
	kept, asked, written := &store{kept: map[replays.Part]replays.Key{}}, &planet{}, &bucket{written: map[replays.Key]*planetv1.MapHistory{}}
	return build_replays_usecase.New(plans{reset: reset}, kept, asked, written), kept, asked, written
}

func TestEachPartOfASealedSeasonIsBuiltOnceOneAfterTheOther(t *testing.T) {
	useCase, kept, asked, written := setup("season-1")

	built, err := useCase.Execute(t.Context())
	require.NoError(t, err)
	again, err := useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.Equal(t, []replays.Part{{Season: 0}, {Season: 0, Finale: true}}, built)
	assert.Empty(t, again)
	require.Len(t, asked.asked, 2)
	assert.Equal(t, replays.Frames{Since: season.Origin, Until: seasonZeroEnds, Step: 30 * time.Minute}, asked.asked[0])
	assert.Equal(t, map[replays.Part]replays.Key{{Season: 0}: "0/false", {Season: 0, Finale: true}: "0/true"}, kept.kept)
	assert.Equal(t, "10s", written.written["0/true"].GetEras()[0].GetBoard())
}

func TestASeasonIsNotBuiltBeforeTheMapAfterItIsReset(t *testing.T) {
	useCase, kept, asked, _ := setup()

	built, err := useCase.Execute(t.Context())
	require.NoError(t, err)

	assert.Empty(t, built)
	assert.Empty(t, asked.asked, "a revert may still change it")
	assert.Empty(t, kept.kept)
}

func TestAPartPlanetDidNotAnswerIsBuiltAtTheNextRun(t *testing.T) {
	useCase, kept, asked, _ := setup("season-1")
	asked.failing = errors.New("planet timed out")

	built, err := useCase.Execute(t.Context())
	require.ErrorIs(t, err, asked.failing)
	assert.Empty(t, built)
	assert.Len(t, asked.asked, 1, "the parts after it wait")

	asked.failing = nil
	built, err = useCase.Execute(t.Context())
	require.NoError(t, err)
	assert.Len(t, built, 2)
	assert.Len(t, kept.kept, 2)
}
