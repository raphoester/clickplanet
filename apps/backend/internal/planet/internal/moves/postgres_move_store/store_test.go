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
	_, err := db.On(ctx).ExecContext(ctx, `DROP TABLE season_moves`)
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
	sql, err := migrations.FS.ReadFile("20261212161753_season_moves.up.sql")
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, string(sql))
	require.NoError(t, err)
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
	require.NoError(t, store.Spend(ctx, other, w, "fr", now))
	require.ErrorIs(t, store.Spend(ctx, other, w, "de", now), moves.ErrUnavailable)
}
