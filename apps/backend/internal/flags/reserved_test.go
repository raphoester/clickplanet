package flags_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/approve_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// together makes every approval's picture public only once all of them have checked the names: each found the name
// free before its transaction.
type together struct {
	arrived sync.WaitGroup
}

func (g *together) Release(context.Context, string, pictures.Picture) error {
	g.arrived.Done()
	g.arrived.Wait()
	return nil
}

func (*together) Drop(context.Context, string) error {
	return nil
}

// Kurdistan was approved twice, 7 seconds apart: the judge's approval and the operator's of two flags of one name, at
// once, keep one.
func TestTwoApprovalsOfOneNameAtOnceKeepOne(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	flags, submitted := postgres_flag_store.New(db), postgres_submission_store.New(db)
	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	first := submissions.TestWaiting(submissions.SubmissionID{15: 1}, catalog.AccountID{15: 1}, now)
	first.Name = "Kurdistan"
	second := submissions.TestWaiting(submissions.SubmissionID{15: 2}, catalog.AccountID{15: 2}, now)
	second.Name = "KURDISTAN"
	require.NoError(t, submitted.Save(t.Context(), submissions.Restored(first), submissions.Restored(second)))

	gallery := &together{}
	gallery.arrived.Add(2)
	approve := approve_submission_usecase.New(cptime.NewFixedClock(now.Add(time.Hour)), gallery, db,
		approve_submission_usecase.Stores{Submissions: submitted, Flags: flags}, cpoutbox.New(db))
	errs := make([]error, 2)
	var approvals sync.WaitGroup
	for i, id := range []submissions.SubmissionID{first.ID, second.ID} {
		approvals.Go(func() {
			_, errs[i] = approve.Execute(t.Context(), approve_submission_usecase.In{Submission: id.String()})
		})
	}
	approvals.Wait()

	refused := 0
	for _, err := range errs {
		if err != nil {
			require.ErrorIs(t, err, catalog.ErrNameTaken)
			refused++
		}
	}
	assert.Equal(t, 1, refused, "the second reads the names once the first committed")
	reserved, err := submitted.Reserved(t.Context(), now)
	require.NoError(t, err)
	assert.Len(t, reserved, 1)
}
