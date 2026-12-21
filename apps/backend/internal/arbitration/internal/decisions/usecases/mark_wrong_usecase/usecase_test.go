package mark_wrong_usecase_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/postgres_decision_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/erase_decision_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/mark_wrong_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestConcurrentMarksAndErasureKeepOneMarkAndOneEvent(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	store := postgres_decision_store.New(db)
	id := decisions.DecisionID{15: 1}
	original, err := decisions.TestDecision(id, "example.review", "case", time.Now().Add(-time.Hour)).Restore()
	require.NoError(t, err)
	require.NoError(t, store.Save(ctx, original))
	clock := cptime.SystemClock{}
	mark := mark_wrong_usecase.New(db, store, cpoutbox.New(db), clock)
	erase := erase_decision_usecase.New(db, store, clock)
	var writes errgroup.Group
	var results [2]decisions.Snapshot
	for i, note := range []string{"first", "second"} {
		writes.Go(func() error {
			result, err := mark.Execute(ctx, id, note, i == 0)
			results[i] = result
			return err
		})
	}
	writes.Go(func() error {
		_, err := erase.Execute(ctx, id)
		return err
	})
	require.NoError(t, writes.Wait())
	kept, err := store.Decision(ctx, id)
	require.NoError(t, err)
	s := kept.TakeSnapshot()
	require.NotEmpty(t, s.MarkedAt)
	require.NotEmpty(t, s.ErasedAt)
	require.Empty(t, s.Answer)
	require.Empty(t, s.Content.GetBlocks())
	require.Contains(t, []string{"first", "second"}, s.Note)
	require.Equal(t, s.Note == "first", s.Learn)
	for _, result := range results {
		require.Equal(t, s.Note, result.Note)
		require.Equal(t, s.Learn, result.Learn)
		require.True(t, s.MarkedAt.Equal(result.MarkedAt))
	}
	var count int
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, "SELECT count(*) FROM outbox").Scan(&count))
	require.Equal(t, 1, count)
}

func TestAFailedOutboxWriteLeavesNoMark(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	store := postgres_decision_store.New(db)
	id := decisions.DecisionID{15: 1}
	original, err := decisions.TestDecision(id, "example.review", "case", time.Now().Add(-time.Hour)).Restore()
	require.NoError(t, err)
	require.NoError(t, store.Save(ctx, original))
	mark := mark_wrong_usecase.New(db, store, cpoutbox.New(db), cptime.SystemClock{})
	note := strings.Repeat("ж", 500)
	_, err = mark.Execute(ctx, id, note+"!", false)
	require.ErrorIs(t, err, decisions.ErrLongNote)
	_, err = db.On(ctx).ExecContext(ctx, "ALTER TABLE outbox ADD CONSTRAINT unavailable CHECK (false)")
	require.NoError(t, err)
	_, err = mark.Execute(ctx, id, note, false)
	require.Error(t, err)
	before, err := store.Decision(ctx, id)
	require.NoError(t, err)
	require.Zero(t, before.TakeSnapshot().MarkedAt)
	_, err = db.On(ctx).ExecContext(ctx, "ALTER TABLE outbox DROP CONSTRAINT unavailable")
	require.NoError(t, err)
	saved, err := mark.Execute(ctx, id, note, false)
	require.NoError(t, err)
	require.Equal(t, note, saved.Note)
	var count int
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, "SELECT count(*) FROM outbox").Scan(&count))
	require.Equal(t, 1, count)
}
