package clashes_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/postgres_clash_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada  = clash.AccountID{15: 1}
	bob  = clash.AccountID{15: 2}
	cleo = clash.AccountID{15: 3}
	now  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ohio = clash.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: 250, Centre: 77}
)

type equator struct{}

func (equator) Position(tile clash.TileID) (clash.Vec3, bool) {
	return clash.Vec3{X: 1, Y: float64(tile) / 1000}, true
}

func rules(t *testing.T) clash.Rules {
	t.Helper()
	kept, err := clash.RulesOf(clash.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
		Games: []clash.Game{clash.GamePlane, clash.GameLoop},
	})
	require.NoError(t, err)
	return kept
}

func TestTheQueryReadsTheClashesAsTheStoreKeptThem(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	store, query := postgres_clash_store.New(db), clashes_query.NewPostgresQuery(db)
	open, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{Count: 2}, []clash.TileID{77, 78}, rules(t), now)
	require.NoError(t, err)
	require.NoError(t, open.Join(cleo, "de", 0, nil, rules(t)))
	require.NoError(t, open.Kick(ada, cleo))
	require.NoError(t, open.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, open.SetBet(bob, clash.Bet{Epicentre: 9, Count: 1}, "earth-2", []clash.TileID{9}, rules(t)))
	require.NoError(t, open.MarkReady(bob))
	require.NoError(t, store.Save(t.Context(), open))

	clashes, err := query.Open(t.Context())
	require.NoError(t, err)
	require.Len(t, clashes, 1)
	assert.True(t, proto.Equal(clashmessage.Clash(open.Snapshot()), clashes[0]), "%v", clashes[0])
	assert.Nil(t, clashes[0].BuyIn, "a custom opening bet is not a buy-in")
	assert.Equal(t, []string{cleo.String()}, clashes[0].GetKickedAccountIds())
	mine, err := query.Mine(t.Context(), bob)
	require.NoError(t, err)
	assert.True(t, proto.Equal(clashes[0], mine))
	none, err := query.Mine(t.Context(), clash.AccountID{15: 9})
	require.NoError(t, err)
	assert.Nil(t, none)

	require.NoError(t, open.MarkReady(ada))
	require.NoError(t, open.Lock(ada))
	for _, player := range open.Unheld() {
		lock := clash.NewLockID()
		require.NoError(t, open.Hold(player.Account, lock, []clash.TileID{77, 78}[:player.Bet.Count]))
		require.NoError(t, open.Confirm(lock, now, rules(t)))
	}
	require.NoError(t, open.Start())
	require.NoError(t, open.Plan([]clash.Country{"de", "fr"}, equator{}))
	require.NoError(t, open.Finish(now.Add(time.Minute)))
	require.NoError(t, store.Save(t.Context(), open))

	clashes, err = query.Open(t.Context())
	require.NoError(t, err)
	assert.Empty(t, clashes)
	ended, err := query.Ended(t.Context(), now, now.Add(time.Hour))
	require.NoError(t, err)
	require.Len(t, ended, 1)
	want := &clashesv1.EndedClash{
		Clash: clashmessage.Clash(open.Snapshot()), Ranking: []string{"de", "fr"},
		Gifts: clashmessage.Gifts(open.Snapshot().Gifts), EndedAt: timestamppb.New(now.Add(time.Minute)),
		Outcomes: []*clashesv1.Outcome{
			{AccountId: ada.String(), Lost: 2}, {AccountId: bob.String(), Won: 2},
		},
		Awards: []*clashesv1.Award{{AccountId: bob.String(), TileIds: clashmessage.TileIDs(open.Snapshot().Awards[0].Tiles)}},
	}
	assert.True(t, proto.Equal(want, ended[0]), "%v", ended[0])
	ended, err = query.Ended(t.Context(), now.Add(time.Hour), now.Add(2*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, ended)
	unseen, err := query.Unseen(t.Context(), bob)
	require.NoError(t, err)
	require.Len(t, unseen, 1)
	assert.True(t, proto.Equal(want, unseen[0]), "%v", unseen[0])
	kicked, err := query.Unseen(t.Context(), cleo)
	require.NoError(t, err)
	assert.Empty(t, kicked, "a kicked player has no result to see")

	require.NoError(t, open.SeeResult(bob))
	require.NoError(t, store.Save(t.Context(), open))

	unseen, err = query.Unseen(t.Context(), bob)
	require.NoError(t, err)
	assert.Empty(t, unseen, "a result seen on one device is seen on all")
	unseen, err = query.Unseen(t.Context(), ada)
	require.NoError(t, err)
	assert.Len(t, unseen, 1, "ada has not seen it")
}

func TestTheStoreQueryAndOpeningEventKeepAFixedBuyInEvenWhenZero(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	store, query := postgres_clash_store.New(db), clashes_query.NewPostgresQuery(db)
	for _, tc := range []struct {
		account clash.AccountID
		count   uint32
	}{
		{ada, 0},
		{bob, 2},
	} {
		bet := clash.OpeningBet{Count: tc.count, FixedBuyIn: true}
		open, err := clash.Open(clash.NewID(), tc.account, "fr", 12, ohio, clash.GamePlane, 1, bet, []clash.TileID{77, 78}, rules(t), now)
		require.NoError(t, err)
		require.NoError(t, store.Save(t.Context(), open))
		kept, err := store.Clash(t.Context(), open.Snapshot().ID)
		require.NoError(t, err)
		assert.Equal(t, open.Snapshot(), kept.Snapshot())

		mine, err := query.Mine(t.Context(), tc.account)
		require.NoError(t, err)
		require.NotNil(t, mine)
		assert.Equal(t, proto.Uint32(tc.count), mine.BuyIn)
		event := clashmessage.Event(open.Facts()[0]).GetOpened().GetClash()
		assert.True(t, proto.Equal(event, mine), "event %v, query %v", event, mine)
	}
}

func TestAPlayerReadsItsNewestTenUnseenResultsWithNoTimeLimit(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	store, query := postgres_clash_store.New(db), clashes_query.NewPostgresQuery(db)
	var newest clash.ID
	for day := range 12 {
		at := now.AddDate(0, 0, -30+day)
		l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), at)
		require.NoError(t, err)
		require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
		require.NoError(t, l.Cancel(clash.OperatorCalled, at))
		require.NoError(t, store.Save(t.Context(), l))
		newest = l.Snapshot().ID
	}
	waiting, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	require.NoError(t, waiting.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, store.Save(t.Context(), waiting))

	unseen, err := query.Unseen(t.Context(), bob)
	require.NoError(t, err)

	require.Len(t, unseen, 10)
	assert.Equal(t, newest.String(), unseen[0].GetClash().GetClashId())
	assert.Equal(t, clashesv1.CancelReason_CANCEL_REASON_OPERATOR, unseen[0].GetCancelReason())
	assert.Empty(t, unseen[0].GetOutcomes(), "a cancelled clash moved nothing")
}

func TestTheQueryCountsTheDaysClashesAsTheStore(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	store, query := postgres_clash_store.New(db), clashes_query.NewPostgresQuery(db)
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.MarkReady(ada))
	require.NoError(t, l.MarkReady(bob))
	require.NoError(t, l.Lock(ada))
	require.True(t, l.Seal(now, rules(t)))
	require.NoError(t, store.Save(t.Context(), l))

	for account, want := range map[clash.AccountID]clash.Allowance{
		ada: {Organised: 1}, bob: {Joined: 1}, cleo: {},
	} {
		fromStore, err := store.Allowance(t.Context(), account, now)
		require.NoError(t, err)
		fromQuery, err := query.Allowance(t.Context(), account, now)
		require.NoError(t, err)
		assert.Equal(t, want, fromQuery)
		assert.Equal(t, fromStore, fromQuery)
	}
}

func TestTheQueryTellsATestClashAsATest(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	store, query := postgres_clash_store.New(db), clashes_query.NewPostgresQuery(db)
	snapshot := clash.Snapshot{
		ID: clash.NewID(), Kind: clash.KindTest, Version: 1, Organiser: ada,
		Board: ohio.Board, Province: ohio.Province, Centre: ohio.Centre, TeamSize: 1,
		Game: clash.GamePlane, Phase: clash.PhaseOpen, OpenedAt: now,
	}
	open := clash.ClashOf(snapshot)
	require.NoError(t, store.Save(t.Context(), open))

	clashes, err := query.Open(t.Context())
	require.NoError(t, err)
	require.Len(t, clashes, 1)
	assert.True(t, clashes[0].GetTest())
	assert.True(t, proto.Equal(clashmessage.Clash(open.Snapshot()), clashes[0]), "%v", clashes[0])
}
