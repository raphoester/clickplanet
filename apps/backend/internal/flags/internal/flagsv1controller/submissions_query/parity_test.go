package submissions_query_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/flagmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissionmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissions_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/get_payable_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

// The page reads a name taken exactly when GetPayable refuses the submission for it, and promo hears of an approved one
// exactly when GetPayable sells it: the two copies of catalog.Names, over the same rows.
func TestANameTakenIsWhatGetPayableRefusesForIt(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	store, flags := postgres_submission_store.New(db), postgres_flag_store.New(db)
	query := submissions_query.NewPostgresQuery(db,
		submissionmessage.New(flagmessage.New("https://media.test"), links{}), submissions_query.EveryWaiting)

	ended, ok := catalog.HeldFlag("r-0000000002", "Nantes", bob, at).Expired(at.AddDate(0, 1, 0))
	require.True(t, ok)
	removed, err := catalog.HeldFlag("r-0000000003", "Brest", bob, at).Removed("A test.", at.Add(time.Hour))
	require.NoError(t, err)
	for _, flag := range []catalog.Flag{
		catalog.HeldFlag("r-0000000001", "HEILIGES RÖMISCHES REICH", bob, at), ended, removed,
		catalog.HeldFlag("r-0000000004", "Vannes", ada, at),
	} {
		require.NoError(t, flags.Save(t.Context(), flag))
	}

	sent := func(id byte, name catalog.Name, state submissions.State) {
		t.Helper()
		row := submissions.TestWaiting(submissions.SubmissionID{15: id}, ada, at.Add(time.Duration(id)*time.Minute))
		row.Name, row.State, row.Held = name, state, state == submissions.Waiting || state == submissions.Rejected
		switch state {
		case submissions.Rejected:
			row.Rejection = submissions.Rejection{Reason: submissions.Exists}
		case submissions.Opened:
			row.Flag = "r-0000000004"
		case submissions.Waiting, submissions.Approved:
		}
		require.NoError(t, store.Save(t.Context(), submissions.Restored(row)))
	}
	sent(1, "Heiliges Römisches Reich", submissions.Approved)
	sent(2, "Nantes", submissions.Waiting)
	sent(3, "Brest", submissions.Approved)
	sent(4, "France", submissions.Approved)
	sent(5, "Vannes", submissions.Opened)
	sent(6, "Nantes", submissions.Rejected)
	sent(7, "Quimper", submissions.Waiting)

	mine, err := query.Mine(t.Context(), ada)
	require.NoError(t, err)
	read := map[string]bool{}
	for _, submission := range mine.GetSubmissions() {
		read[submission.GetId()[34:]] = submission.GetNameTaken()
	}
	assert.Equal(t, map[string]bool{
		"01": true, "02": true, "03": false, "04": true, "05": false, "06": false, "07": false,
	}, read, "an open flag's name whatever its case, a closed one's, the game's own; a removed flag's is free, "+
		"its own flag's is its own, a rejected one opens none")

	unpaid, err := query.Unpaid(t.Context(), at.Add(-time.Hour))
	require.NoError(t, err)
	listed := cpcolls.NewSet[string]()
	for _, submission := range unpaid.GetSubmissions() {
		listed.Add(submission.GetId())
	}

	payable := get_payable_usecase.New(store, flags)
	for _, submission := range mine.GetSubmissions() {
		target, err := grants.ParseTarget(submission.GetId(), "")
		require.NoError(t, err)
		_, err = payable.Execute(t.Context(), get_payable_usecase.In{Account: ada.String(), Target: target})
		assert.Equal(t, submission.GetNameTaken(), errors.Is(err, catalog.ErrNameTaken), submission.GetName())
		assert.Equal(t, submission.GetState() == flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED && err == nil,
			listed.Contains(submission.GetId()), "promo mails of an approved flag exactly when it may be paid for: %s",
			submission.GetName())
	}
}
