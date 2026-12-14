package postgres_move_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/postgres_move_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestPriorMovesArePreservedWithoutCountingWaitingKeptOrEmpty(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenNewSchema(t, "planet", migrations.FS)
	account := moves.AccountID{15: 1}
	other := moves.AccountID{15: 2}
	now := time.Date(2026, 12, 3, 11, 0, 0, 0, time.UTC)
	_, err := db.On(ctx).ExecContext(ctx, `DROP TABLE season_moves; DROP TYPE season_move_progress`)
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, `INSERT INTO move_offers VALUES
 ($1,'a','moved',$3),($1,'b','moved',$3),($1,'c','waiting',$3),
 ($2,'d','kept',$3),($2,'e','empty',$3),($2,'f','waiting',$3)`, account.String(), other.String(), now)
	require.NoError(t, err)
	interrupted := moves.AccountID{15: 3}
	_, err = db.On(ctx).ExecContext(ctx, `INSERT INTO move_offers VALUES ($1,'g','waiting',$2)`, interrupted.String(), now)
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, `INSERT INTO ledger_events(position,map,board,tile,scope,country,previous,taken_at,kind,account) VALUES (0,'world',1,1,'local','g','de',$2,'move',$1)`, interrupted.String(), now)
	require.NoError(t, err)
	for _, migration := range []string{"20261212161753_season_moves.up.sql", "20261214165033_season_moves_applied_later.up.sql"} {
		sql, err := migrations.FS.ReadFile(migration)
		require.NoError(t, err)
		_, err = db.On(ctx).ExecContext(ctx, string(sql))
		require.NoError(t, err)
	}
	store := postgres_move_store.New(db)
	w := moves.Window{Season: "s", StartedAt: now}
	usage, err := store.Usage(ctx, account, w)
	require.NoError(t, err)
	require.True(t, usage.Used)
	usage, err = store.Usage(ctx, interrupted, w)
	require.NoError(t, err)
	require.True(t, usage.Used)
	usage, err = store.Usage(ctx, other, w)
	require.NoError(t, err)
	require.False(t, usage.Used)
	prompts, err := store.Waiting(ctx, other, now)
	require.NoError(t, err)
	require.Equal(t, []string{"f"}, prompts)
	usage, err = store.Usage(ctx, account, moves.Window{Season: "t", StartedAt: now.Add(time.Hour)})
	require.NoError(t, err)
	require.False(t, usage.Used)
	require.NoError(t, store.Spend(ctx, pending(t, other, "s", "fr", now)))
	require.ErrorIs(t, store.Spend(ctx, pending(t, other, "s", "de", now)), moves.ErrUnavailable)
}

func TestTheOldestPendingMoveComesFirstAndItsAddressGoesWhenItEnds(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenNewSchema(t, "planet", migrations.FS)
	store := postgres_move_store.New(db)
	now := time.Date(2026, 12, 14, 11, 0, 0, 0, time.UTC)
	first, second := moves.AccountID{15: 1}, moves.AccountID{15: 2}
	require.NoError(t, store.Spend(ctx, pending(t, second, "s", "de", now.Add(time.Second))))
	require.NoError(t, store.Spend(ctx, pending(t, first, "s", "fr", now)))

	waiting, err := store.Pending(ctx, 10)

	require.NoError(t, err)
	require.Len(t, waiting, 2)
	require.Equal(t, moves.Snapshot{
		Account: first, Season: "s", Flag: "fr", Scope: "203.0.113.7", At: now, Until: now.Add(time.Hour), Progress: moves.Pending,
	}, waiting[0].TakeSnapshot())
	require.Equal(t, second, waiting[1].TakeSnapshot().Account)
	oldest, err := store.Pending(ctx, 1)
	require.NoError(t, err)
	require.Len(t, oldest, 1, "a read takes no more than it asks")
	require.NoError(t, store.Save(ctx, waiting[0].Applied()))
	waiting, err = store.Pending(ctx, 10)
	require.NoError(t, err)
	require.Len(t, waiting, 1)
	require.Equal(t, second, waiting[0].TakeSnapshot().Account)
	require.NoError(t, store.Save(ctx, waiting[0].Dropped()))
	waiting, err = store.Pending(ctx, 10)
	require.NoError(t, err)
	require.Empty(t, waiting)
	var addresses int
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, `SELECT count(scope) FROM season_moves`).Scan(&addresses))
	require.Zero(t, addresses, "no address outlives its move")
	for _, account := range []moves.AccountID{first, second} {
		usage, err := store.Usage(ctx, account, moves.Window{Season: "s", StartedAt: now.Add(-time.Hour)})
		require.NoError(t, err)
		require.True(t, usage.Used, "an applied or dropped move stays spent")
	}
	unknown, err := moves.Snapshot{Account: moves.AccountID{15: 3}, Season: "s", Flag: "fr", At: now, Progress: moves.Applied}.Restore()
	require.NoError(t, err)
	require.Error(t, store.Save(ctx, unknown), "no move to keep")
}

func pending(t *testing.T, account moves.AccountID, season, flag string, at time.Time) moves.Move {
	t.Helper()
	move, err := moves.Snapshot{
		Account: account, Season: season, Flag: flag, Scope: "203.0.113.7", At: at, Until: at.Add(time.Hour), Progress: moves.Pending,
	}.Restore()
	require.NoError(t, err)
	return move
}
