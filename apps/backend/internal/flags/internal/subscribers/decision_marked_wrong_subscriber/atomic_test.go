package decision_marked_wrong_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/close_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/postgres_credit_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/reverse_approval_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/reject_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestCloseCommitsWithTheWithdrawalOrTheOperatorWins(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	clock, outbox := cptime.NewFixedClock(at.Add(time.Hour)), cpoutbox.New(db)
	flags, submitted, paid := postgres_flag_store.New(db), postgres_submission_store.New(db), postgres_grant_store.New(db)
	u := reverse_approval_usecase.UseCase{
		Tx: db, Clock: clock, Outbox: outbox,
		Stores:   reverse_approval_usecase.Stores{Flags: flags, Submissions: submitted, Grants: paid},
		Credits:  grant_credit_usecase.New(clock, db, postgres_credit_store.New(db)),
		TakeBack: take_back_time_usecase.New(clock, db, paid, flags, outbox),
		Close:    close_flag_usecase.New(clock, db, flags, submitted, outbox),
		Reject:   reject_submission_usecase.New(clock, db, submitted, outbox),
	}
	seed := func() {
		require.NoError(t, flags.Save(ctx, catalog.HeldFlag(flag, "Rennes", catalog.TestHolder, at)))
		s := submissions.TestWaiting(id, catalog.TestHolder, at)
		s.State, s.Flag, s.Held = submissions.Opened, flag, false
		require.NoError(t, submitted.Save(ctx, submissions.Restored(s)))
		g, err := grants.Snapshot{ID: "stripe:in_month", Granted: true, Flag: flag, GrantedAt: at, Added: 30 * 24 * time.Hour}.Restore()
		require.NoError(t, err)
		require.NoError(t, paid.Save(ctx, g))
	}
	assertFacts := func(wantClosed, wantWithdrawal int) {
		var closed, withdrawn int
		require.NoError(t, db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE event='flags.v1.FlagClosed'),
			count(*) FILTER(WHERE event='flags.v1.FlagApprovalWithdrawn') FROM outbox`).Scan(&closed, &withdrawn))
		require.Equal(t, wantClosed, closed)
		require.Equal(t, wantWithdrawal, withdrawn)
	}
	seed()
	_, err := db.On(ctx).ExecContext(ctx, `ALTER TABLE outbox ADD CONSTRAINT unavailable CHECK(event <> 'flags.v1.FlagApprovalWithdrawn')`)
	require.NoError(t, err)
	require.ErrorContains(t, u.Execute(ctx, id), "unavailable")
	assertFacts(0, 0)
	kept, err := flags.Flag(ctx, flag)
	require.NoError(t, err)
	require.Equal(t, catalog.Open, kept.TakeSnapshot().State)
	_, err = db.On(ctx).ExecContext(ctx, `ALTER TABLE outbox DROP CONSTRAINT unavailable`)
	require.NoError(t, err)
	done := make(chan error, 2)
	for range 2 {
		go func() { done <- u.Execute(ctx, id) }()
	}
	for range 2 {
		require.NoError(t, <-done)
	}
	assertFacts(1, 1)

	require.NoError(t, db.Purge(ctx))
	seed()
	listenerCtx := ctx
	require.NoError(t, db.InTx(ctx, func(ctx context.Context) error {
		_, err := u.Close.Execute(ctx, close_flag_usecase.In{Flag: flag, Note: "Closed by hand."})
		require.NoError(t, err)
		go func() { done <- u.Execute(listenerCtx, id) }()
		require.Eventually(t, func() bool {
			var blocked bool
			err := db.On(ctx).QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM pg_stat_activity WHERE pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&blocked)
			return err == nil && blocked
		}, 3*time.Second, 10*time.Millisecond)
		return nil
	}))
	require.NoError(t, <-done)
	assertFacts(1, 0)
}
