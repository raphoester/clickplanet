package lobbies_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbies_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/postgres_lobby_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada  = lobby.AccountID{15: 1}
	bob  = lobby.AccountID{15: 2}
	now  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ohio = lobby.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: 250, Centre: 77}
)

type equator struct{}

func (equator) Position(tile lobby.TileID) (lobby.Vec3, bool) {
	return lobby.Vec3{X: 1, Y: float64(tile) / 1000}, true
}

func rules(t *testing.T) lobby.Rules {
	t.Helper()
	kept, err := lobby.RulesOf(lobby.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
	})
	require.NoError(t, err)
	return kept
}

func TestTheQueryReadsTheLobbiesAsTheStoreKeptThem(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "lobbies", migrations.FS)
	store, query := postgres_lobby_store.New(db), lobbies_query.NewPostgresQuery(db)
	open, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 1, 2, rules(t), now)
	require.NoError(t, err)
	require.NoError(t, open.Join(bob, "de", rules(t)))
	require.NoError(t, open.SetBet(bob, lobby.Bet{Epicentre: 9, Count: 1}, "earth-2", rules(t)))
	require.NoError(t, open.MarkReady(bob))
	require.NoError(t, store.Save(t.Context(), open))

	lobbies, err := query.Open(t.Context())
	require.NoError(t, err)
	require.Len(t, lobbies, 1)
	assert.True(t, proto.Equal(lobbymessage.Lobby(open.Snapshot()), lobbies[0]), "%v", lobbies[0])
	mine, err := query.Mine(t.Context(), bob)
	require.NoError(t, err)
	assert.True(t, proto.Equal(lobbies[0], mine))
	none, err := query.Mine(t.Context(), lobby.AccountID{15: 9})
	require.NoError(t, err)
	assert.Nil(t, none)

	require.NoError(t, open.MarkReady(ada))
	require.NoError(t, open.Lock(ada))
	for _, player := range open.Unheld() {
		lock := lobby.NewLockID()
		require.NoError(t, open.Hold(player.Account, lock, []lobby.TileID{77, 78}[:player.Bet.Count]))
		require.NoError(t, open.Confirm(lock, now, rules(t)))
	}
	require.NoError(t, open.Start())
	require.NoError(t, open.Plan([]lobby.Country{"de", "fr"}, equator{}))
	require.NoError(t, open.Finish(now.Add(time.Minute)))
	require.NoError(t, store.Save(t.Context(), open))

	lobbies, err = query.Open(t.Context())
	require.NoError(t, err)
	assert.Empty(t, lobbies)
	battles, err := query.Ended(t.Context(), now, now.Add(time.Hour))
	require.NoError(t, err)
	require.Len(t, battles, 1)
	assert.True(t, proto.Equal(&lobbiesv1.Battle{
		Lobby: lobbymessage.Lobby(open.Snapshot()), Ranking: []string{"de", "fr"},
		Gifts: lobbymessage.Gifts(open.Snapshot().Gifts), EndedAt: timestamppb.New(now.Add(time.Minute)),
	}, battles[0]), "%v", battles[0])
	battles, err = query.Ended(t.Context(), now.Add(time.Hour), now.Add(2*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, battles)
}
