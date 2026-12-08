package submissions_query_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/flagmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissionmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissions_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

// Promo's flag-waiting audience: each submission its founder could pay for today, and none it could not.
func TestTheUnpaidAreTheApprovedSinceTheBoundWithNoTimePaidAndTheirNameFree(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	store, flags, paidTime := postgres_submission_store.New(db), postgres_flag_store.New(db), postgres_grant_store.New(db)
	query := submissions_query.NewPostgresQuery(db,
		submissionmessage.New(flagmessage.New("https://media.test"), links{}), submissions_query.EveryWaiting)

	require.NoError(t, flags.Save(t.Context(), catalog.HeldFlag("r-0000000001", "Kurdistan", bob, at)))
	sent := func(id byte, name catalog.Name, state submissions.State, decided time.Time) {
		t.Helper()
		row := submissions.TestWaiting(submissions.SubmissionID{15: id}, ada, at.Add(-time.Hour))
		row.Name, row.State, row.DecidedAt = name, state, decided
		row.Held = state == submissions.Waiting
		if state == submissions.Opened {
			row.Flag = "r-0000000002"
		}
		require.NoError(t, store.Save(t.Context(), submissions.Restored(row)))
	}
	bound := at.Add(-30 * 24 * time.Hour)
	sent(1, "Rennes", submissions.Approved, at)
	sent(2, "Nantes", submissions.Approved, bound.Add(-time.Second))
	sent(3, "KURDISTAN", submissions.Approved, at)
	sent(4, "Vannes", submissions.Opened, at)
	sent(5, "Brest", submissions.Waiting, at)
	sent(6, "Lorient", submissions.Approved, at.Add(time.Hour))
	sent(7, "Quimper", submissions.Approved, bound)
	sent(8, "Dinan", submissions.Approved, at)

	held, err := grants.Snapshot{
		ID: "stripe:in_8", Held: true, Submission: submissions.SubmissionID{15: 8}, Period: grants.Month, HeldAt: at,
	}.Restore()
	require.NoError(t, err)
	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error { return paidTime.Save(ctx, held) }))

	unpaid, err := query.Unpaid(t.Context(), bound)
	require.NoError(t, err)
	assert.Equal(t, []string{"06", "01", "07"}, ids(unpaid.GetSubmissions()),
		"the newest approval first, the bound itself in; one approved before it, one whose name an open flag holds "+
			"whatever its case, one opened, one waiting and one with time paid are not")

	first := unpaid.GetSubmissions()[1]
	assert.Equal(t, ada.String(), first.GetAccountId())
	assert.Equal(t, "Rennes", first.GetName())
	assert.Equal(t, "https://media.test/"+catalog.TestPicture.Key(), first.GetPictureUrl(), "public since its approval")
	assert.True(t, first.GetApprovedAt().AsTime().Equal(at))
}
