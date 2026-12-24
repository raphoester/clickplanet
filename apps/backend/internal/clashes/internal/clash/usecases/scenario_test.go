package usecases_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/inprocess_clash_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/postgres_clash_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/cancel_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/change_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/create_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/drain_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/join_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/kick_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/leave_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/lock_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/mark_ready_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/mark_result_seen_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/set_bet_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	server cppgtest.Server

	ada  = clash.AccountID{15: 1}
	bob  = clash.AccountID{15: 2}
	cleo = clash.AccountID{15: 3}
	dan  = clash.AccountID{15: 4}
	eve  = clash.AccountID{15: 5}
)

func TestMain(m *testing.M) { server.Run(m) }

type game struct {
	t          *testing.T
	db         *cppg.Postgres
	store      *postgres_clash_store.Store
	rules      *postgres_rules_store.Store
	planet     *planet
	matches    *matches
	clock      *cptime.FixedClock
	levels     levels
	flags      allegiances
	held       regions
	heard      <-chan clash.Fact
	presence   presenceFunc
	limits     advance_clashes_usecase.Limits
	drained    []clash.Kind
	playPaused func(context.Context) (bool, error)

	create  *create_clash_usecase.UseCase
	join    *join_clash_usecase.UseCase
	leave   *leave_clash_usecase.UseCase
	bet     *set_bet_usecase.UseCase
	ready   *mark_ready_usecase.UseCase
	seen    *mark_result_seen_usecase.UseCase
	kick    *kick_player_usecase.UseCase
	change  *change_clash_usecase.UseCase
	lock    *lock_clash_usecase.UseCase
	cancel  *cancel_clash_usecase.UseCase
	advance *advance_clashes_usecase.UseCase
	drain   *drain_clashes_usecase.UseCase
}

func newGame(t *testing.T) *game {
	t.Helper()
	db := server.OpenNewSchema(t, "clashes", migrations.FS)
	g := &game{
		t: t, db: db, store: postgres_clash_store.New(db), rules: postgres_rules_store.New(db), planet: newPlanet(),
		matches: newMatches(), clock: cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)),
		levels: levels{ada: 12, bob: 12, cleo: 3}, flags: allegiances{ada: "fr", bob: "de", cleo: "fr", dan: "de", eve: "it"},
		held: regions{ada: 300, bob: 250}, limits: advance_clashes_usecase.Limits{Step: stepTimeout, Patience: time.Minute},
		presence: func(context.Context, clash.AccountID) (time.Time, error) { return time.Time{}, nil },
		drained:  []clash.Kind{clash.KindReal, clash.KindTest},
	}
	g.planet.give(ada, "fr", 1000, 1001, 1002, 1003, 1004, 1005)
	g.planet.give(bob, "de", 2000, 2001, 2002, 2003, 2004)
	g.planet.give(cleo, "fr", 3000, 3001, 3002)
	g.planet.give(dan, "de", 4000, 4001)
	g.boot()
	return g
}

func (g *game) boot() {
	feed := inprocess_clash_feed.New()
	heard, stop := feed.Listen()
	g.t.Cleanup(stop)
	g.heard = heard
	runner := clashtx.New(g.db, g.store, feed, cpoutbox.New(g.db), g.clock)
	g.create = create_clash_usecase.New(runner,
		create_clash_usecase.Stores{Rules: g.rules, Allowances: g.store, Outbox: cpoutbox.New(g.db)},
		create_clash_usecase.Ports{Levels: g.levels, Allegiances: g.flags, Regions: g.held, Tiles: g.planet}, g.clock)
	g.join = join_clash_usecase.New(runner, g.rules, g.store,
		join_clash_usecase.Ports{Allegiances: g.flags, Levels: g.levels, Tiles: g.planet}, g.clock)
	g.leave = leave_clash_usecase.New(runner, g.clock)
	g.bet = set_bet_usecase.New(runner, g.store, g.rules, g.planet)
	g.ready = mark_ready_usecase.New(runner, g.store, g.planet)
	g.seen = mark_result_seen_usecase.New(runner)
	g.kick = kick_player_usecase.New(runner)
	g.change = change_clash_usecase.New(runner, g.rules)
	g.lock = lock_clash_usecase.New(runner)
	g.cancel = cancel_clash_usecase.New(runner, g.clock)
	g.advance = advance_clashes_usecase.New(runner,
		advance_clashes_usecase.Stores{Clashes: g.store, Rules: g.rules, Outbox: cpoutbox.New(g.db)},
		advance_clashes_usecase.Ports{Planet: g.planet, Matches: g.matches, Allegiances: g.flags, Presence: g.presence}, g.clock, g.limits)
	g.drain = drain_clashes_usecase.New(runner, g.store, g.advance, g.clock, stepTimeout, g.drained, g.playPaused)
}

func (g *game) restart() {
	g.matches.forget()
	g.boot()
}

func (g *game) ctx() context.Context { return g.t.Context() }

func (g *game) open(organiser clash.AccountID, teamSize, count uint32) clash.ID {
	g.t.Helper()
	id, err := g.create.Execute(g.ctx(), create_clash_usecase.Request{
		Organiser: organiser, Province: 173, Game: clash.GamePlane, TeamSize: teamSize, Count: count,
	})
	require.NoError(g.t, err)
	return id
}

func (g *game) seat(id clash.ID, account clash.AccountID, bet clash.Bet) {
	g.t.Helper()
	require.NoError(g.t, g.join.Execute(g.ctx(), account, id, nil))
	require.NoError(g.t, g.bet.Execute(g.ctx(), account, id, bet))
}

func (g *game) readyAll(id clash.ID) {
	g.t.Helper()
	for _, player := range g.clash(id).Players {
		require.NoError(g.t, g.ready.Execute(g.ctx(), player.Account, id))
	}
}

func (g *game) clash(id clash.ID) clash.Snapshot {
	g.t.Helper()
	l, err := g.store.Clash(g.ctx(), id)
	require.NoError(g.t, err)
	return l.Snapshot()
}

const stepTimeout = 2 * time.Second

func (g *game) tick() error {
	var err error
	for range 4 {
		err = g.advance.Execute(g.ctx())
	}
	return err
}

func (g *game) phase(id clash.ID) clash.Phase {
	g.t.Helper()
	return g.clash(id).Phase
}

func (g *game) duel() clash.ID {
	g.t.Helper()
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(g.t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(g.t, g.tick())
	require.Equal(g.t, clash.PhaseLocked, g.phase(id))
	g.clock.Advance(5 * time.Second)
	require.NoError(g.t, g.tick())
	require.Equal(g.t, clash.PhasePlaying, g.phase(id))
	return id
}

func TestEachPlayerMarksTheResultOfItsEndedClashSeen(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	require.ErrorIs(t, g.seen.Execute(g.ctx(), bob, id), clash.ErrNotOver)
	g.matches.end(id, "de", "fr")
	require.NoError(t, g.tick())
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseFinished, g.phase(id))

	require.NoError(t, g.seen.Execute(g.ctx(), bob, id))
	require.NoError(t, g.seen.Execute(g.ctx(), bob, id), "seen twice is seen")

	players := g.clash(id).Players
	assert.Equal(t, []bool{false, true}, []bool{players[0].ResultSeen, players[1].ResultSeen})
	require.ErrorIs(t, g.seen.Execute(g.ctx(), cleo, id), clash.ErrNotSeated)
}

func (g *game) facts() []clash.Fact {
	var facts []clash.Fact
	for {
		select {
		case fact := <-g.heard:
			facts = append(facts, fact)
		default:
			return facts
		}
	}
}

func (g *game) outbox() int {
	g.t.Helper()
	live, _ := g.openedAndEnded()
	return live
}

func (g *game) openedAndEnded() (live int, test int) {
	g.t.Helper()
	rows, err := g.db.On(g.ctx()).QueryContext(g.ctx(),
		`SELECT event, payload FROM outbox WHERE event IN ('clashes.v1.ClashOpened', 'clashes.v1.ClashEnded')`)
	require.NoError(g.t, err)
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			event   string
			payload []byte
		)
		require.NoError(g.t, rows.Scan(&event, &payload))
		var opened clashesv1.ClashOpened
		var ended clashesv1.ClashEnded
		dry := false
		if event == "clashes.v1.ClashOpened" {
			require.NoError(g.t, proto.Unmarshal(payload, &opened))
			dry = opened.GetTest()
		} else {
			require.NoError(g.t, proto.Unmarshal(payload, &ended))
			dry = ended.GetTest()
		}
		if dry {
			test++
		} else {
			live++
		}
	}
	require.NoError(g.t, rows.Err())
	return live, test
}

func (g *game) roomFacts() []proto.Message {
	g.t.Helper()
	rows, err := g.db.On(g.ctx()).QueryContext(g.ctx(), `
		SELECT event, payload FROM outbox
		WHERE event <> 'clashes.v1.ClashOpened'
		ORDER BY position`)
	require.NoError(g.t, err)
	defer func() { _ = rows.Close() }()
	told := []proto.Message{}
	for rows.Next() {
		var (
			event   string
			payload []byte
		)
		require.NoError(g.t, rows.Scan(&event, &payload))
		name := protoreflect.FullName(event)
		kind, err := protoregistry.GlobalTypes.FindMessageByName(name)
		require.NoError(g.t, err)
		message := kind.New().Interface()
		require.NoError(g.t, proto.Unmarshal(payload, message))
		if ended, ok := message.(*clashesv1.ClashEnded); ok && ended.GetCancelReason() == clashesv1.CancelReason_CANCEL_REASON_UNSPECIFIED && !ended.GetTest() {
			continue
		}
		told = append(told, message)
	}
	require.NoError(g.t, rows.Err())
	return told
}

func TestJoinUsesTheOpeningBetOnceAndOnlyFreeTiles(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 2, 3)
	require.NoError(t, g.bet.Execute(g.ctx(), ada, id, clash.Bet{Count: 1}))
	g.restart()

	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, id, proto.Uint32(3)), clash.ErrFixedBuyIn)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
	room := g.clash(id)
	assert.Equal(t, clash.Bet{Epicentre: room.Centre, Count: 3}, room.Players[1].Bet)
	assert.Equal(t, []clash.TileID{2000, 2001, 2002}, room.Players[1].Stake)

	custom := clash.Bet{Epicentre: 2004, Count: 1}
	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, custom))
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
	assert.Equal(t, custom, g.clash(id).Players[1].Bet)

	require.NoError(t, g.join.Execute(g.ctx(), dan, id, nil))
	danSeat := g.clash(id).Players[2]
	assert.Equal(t, clash.Bet{Epicentre: room.Centre, Count: 2}, danSeat.Bet)
	assert.Equal(t, []clash.TileID{4000, 4001}, danSeat.Stake)
	require.NoError(t, g.ready.Execute(g.ctx(), dan, id))

	require.NoError(t, g.join.Execute(g.ctx(), eve, id, nil))
	assert.Zero(t, g.clash(id).Players[3].Bet.Count)
	require.NoError(t, g.ready.Execute(g.ctx(), eve, id))
}

func TestFixedBuyInSeatsOnlyPlayersWhoCanCoverItAndRechecksAtLock(t *testing.T) {
	g := newGame(t)
	request := create_clash_usecase.Request{
		Organiser: ada, Province: 173, Game: clash.GamePlane, TeamSize: 1, Count: 7, FixedBuyIn: true,
	}
	_, err := g.create.Execute(g.ctx(), request)
	require.ErrorIs(t, err, clash.ErrShortBet)
	request.Count = 5
	id, err := g.create.Execute(g.ctx(), request)
	require.NoError(t, err)
	g.restart()

	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, id, nil), clash.ErrFixedBuyIn)
	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, id, proto.Uint32(4)), clash.ErrFixedBuyIn)
	require.ErrorIs(t, g.join.Execute(g.ctx(), dan, id, &request.Count), clash.ErrShortBet)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, &request.Count))
	room := g.clash(id)
	require.Len(t, room.Players, 2)
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 1003, 1004}, room.Players[0].Stake)
	assert.Equal(t, []clash.TileID{2000, 2001, 2002, 2003, 2004}, room.Players[1].Stake)
	for _, player := range room.Players {
		assert.True(t, player.Ready)
		assert.Equal(t, clash.Bet{Epicentre: room.Centre, Count: 5}, player.Bet)
	}
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.give(eve, "it", 2000)
	require.NoError(t, g.tick())

	reopened := g.clash(id)
	require.Equal(t, clash.PhaseOpen, reopened.Phase)
	assert.True(t, reopened.Players[0].Ready)
	assert.True(t, reopened.Players[1].Short)
	assert.False(t, reopened.Players[1].Ready)
	assert.Zero(t, g.planet.held())
	require.ErrorIs(t, g.lock.Execute(g.ctx(), ada, id), clash.ErrNotReady)
	require.ErrorIs(t, g.ready.Execute(g.ctx(), bob, id), clash.ErrShortBet)

	g.planet.give(bob, "de", 1999)
	require.NoError(t, g.ready.Execute(g.ctx(), bob, id))
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseLocked, g.phase(id))
	assert.Equal(t, []clash.TileID{1999, 2001, 2002, 2003, 2004}, g.clash(id).Players[1].Stake)
}

func TestTheRoomHearsEachSeatChangeAndTheEnd(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 2, 2)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2004, Count: 4}))
	require.NoError(t, g.change.Execute(g.ctx(), ada, id, clash.GamePlane, 3))
	require.NoError(t, g.join.Execute(g.ctx(), dan, id, nil))
	require.NoError(t, g.kick.Execute(g.ctx(), ada, id, dan))
	require.NoError(t, g.leave.Execute(g.ctx(), bob, id))
	_, err := g.cancel.Execute(g.ctx(), id)
	require.NoError(t, err)
	require.NoError(t, g.tick())

	room := id.String()
	at := timestamppb.New(g.clock.Now())
	told := g.roomFacts()
	require.Len(t, told, 9)
	assertProto(t, &clashesv1.ClashPlayerJoined{ClashId: room, Version: 2, AccountId: bob.String(), CountryId: "de", At: at}, told[0])
	assertProto(t, &clashesv1.ClashBetChanged{ClashId: room, Version: 3, AccountId: bob.String(), PreviousCount: 0, Count: 2, At: at}, told[1])
	assertProto(t, &clashesv1.ClashBetChanged{ClashId: room, Version: 4, AccountId: bob.String(), PreviousCount: 2, Count: 4, At: at}, told[2])
	assertProto(t, &clashesv1.ClashRulesChanged{
		ClashId: room, Version: 5, Game: minigamesv1.Game_GAME_PLANE, TeamSize: 3,
		WasGame: minigamesv1.Game_GAME_PLANE, WasTeamSize: 2, At: at,
	}, told[3])
	assertProto(t, &clashesv1.ClashPlayerJoined{ClashId: room, Version: 6, AccountId: dan.String(), CountryId: "de", At: at}, told[4])
	assertProto(t, &clashesv1.ClashBetChanged{ClashId: room, Version: 7, AccountId: dan.String(), Count: 2, At: at}, told[5])
	assertProto(t, &clashesv1.ClashPlayerKicked{ClashId: room, Version: 8, AccountId: dan.String(), At: at}, told[6])
	assertProto(t, &clashesv1.ClashPlayerLeft{ClashId: room, Version: 9, AccountId: bob.String(), Reason: clashesv1.LeaveReason_LEAVE_REASON_CHOSE, At: at}, told[7])
	ended, ok := told[8].(*clashesv1.ClashEnded)
	require.True(t, ok)
	assert.Equal(t, clashesv1.CancelReason_CANCEL_REASON_OPERATOR, ended.GetCancelReason())
	assert.Empty(t, ended.GetRanking())
}

func assertProto(t *testing.T, want proto.Message, got proto.Message) {
	t.Helper()
	assert.True(t, proto.Equal(want, got), "want %v, got %v", want, got)
}

func TestTheChatHearsTheTilesAtStakeWhenAShortOrganiserOpens(t *testing.T) {
	g := newGame(t)
	g.open(ada, 2, 9)

	var payload []byte
	require.NoError(t, g.db.On(g.ctx()).QueryRowContext(g.ctx(),
		`SELECT payload FROM outbox WHERE event = 'clashes.v1.ClashOpened'`).Scan(&payload))
	var told clashesv1.ClashOpened
	require.NoError(t, proto.Unmarshal(payload, &told))
	assert.Equal(t, uint32(6), told.GetCount(), "ada asked 9 and holds 6: the pot is 6")
}

func TestAFullClashGivesTheLosersBetsToTheWinners(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 2, 3)
	g.seat(id, cleo, clash.Bet{Epicentre: 3000, Count: 0})
	g.seat(id, bob, clash.Bet{Epicentre: 2004, Count: 2})
	g.seat(id, dan, clash.Bet{Epicentre: 4000, Count: 1})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))

	require.NoError(t, g.tick())
	assert.Equal(t, 3, g.planet.held(), "ada's, bob's and dan's bets; cleo bet nothing")
	assert.Equal(t, clash.PhaseLocked, g.phase(id))
	g.clock.Advance(4 * time.Second)
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseLocked, g.phase(id), "the clash starts 5 seconds after the lock")
	g.clock.Advance(time.Second)
	require.NoError(t, g.tick())
	teams, booked := g.matches.teams(id)
	require.True(t, booked)
	assert.Equal(t, []clash.Team{{Country: "fr", Players: []clash.AccountID{ada, cleo}}, {Country: "de", Players: []clash.AccountID{bob, dan}}}, teams)

	g.matches.end(id, "fr", "de")
	require.NoError(t, g.tick())

	ended := g.clash(id)
	assert.Equal(t, clash.PhaseFinished, ended.Phase)
	assert.Equal(t, []clash.Gift{{From: bob, To: ada, Tiles: 2}, {From: dan, To: ada, Tiles: 1}}, ended.Gifts,
		"cleo bet nothing: ada takes the whole of de's bets")
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 1003, 1004, 1005, 2003, 2004, 4000}, g.planet.heldBy(ada),
		"bob's two tiles nearest its epicentre 2004, dan's one nearest 4000")
	assert.Equal(t, clash.Country("fr"), g.planet.countryOf(2004))
	assert.Equal(t, []clash.TileID{2000, 2001, 2002}, g.planet.heldBy(bob))
	assert.Zero(t, g.planet.held(), "the transfer freed every lock")
	assert.Equal(t, 2, g.outbox(), "the clash opened and the clash ended, for the chat")

	facts := g.facts()
	require.NotEmpty(t, facts)
	assert.Equal(t, clash.Fact(clash.Finished{
		Clash: id, Version: ended.Version, Ranking: []clash.Country{"fr", "de"},
		Outcomes: []clash.Outcome{{Account: ada, Won: 3}, {Account: cleo}, {Account: bob, Lost: 2}, {Account: dan, Lost: 1}},
		Gifts:    ended.Gifts,
	}), facts[len(facts)-1])
}

func TestAFourCountryClashWhoseCallsHangLocksAndSettles(t *testing.T) {
	t.Parallel()
	g := newGame(t)
	seats := []struct {
		country clash.Country
		bet     uint32
	}{{"fr", 150}, {"fr", 10}, {"de", 40}, {"de", 0}, {"it", 30}, {"it", 0}, {"br", 35}, {"br", 12}}
	players := make([]clash.AccountID, len(seats))
	for i, seat := range seats {
		players[i] = clash.AccountID{14: 1, 15: byte(i)}
		g.flags[players[i]], g.levels[players[i]], g.held[players[i]] = seat.country, 12, 300
		first := clash.TileID(10_000 * (i + 1))
		for tile := first; tile < first+150; tile++ {
			g.planet.give(players[i], seat.country, tile)
		}
	}
	id := g.open(players[0], 2, seats[0].bet)
	for i, seat := range seats[1:] {
		g.seat(id, players[i+1], clash.Bet{Epicentre: clash.TileID(10_000 * (i + 2)), Count: seat.bet})
	}
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), players[0], id))

	g.planet.hangLock = 1
	require.ErrorIs(t, g.advance.Execute(g.ctx()), context.DeadlineExceeded)
	assert.Equal(t, clash.PhaseLocking, g.phase(id))
	require.NoError(t, g.tick())
	assert.Equal(t, 6, g.planet.held(), "every seat that bet a tile")
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhasePlaying, g.phase(id))

	g.matches.end(id, "de", "it", "fr", "br")
	require.NoError(t, g.advance.Execute(g.ctx()))
	require.Equal(t, clash.PhaseSettling, g.phase(id))
	g.planet.hangTransfer = 1
	require.ErrorIs(t, g.advance.Execute(g.ctx()), context.DeadlineExceeded)
	assert.Equal(t, clash.PhaseSettling, g.phase(id))
	require.NoError(t, g.tick())

	ended := g.clash(id)
	assert.Equal(t, clash.PhaseFinished, ended.Phase)
	require.Len(t, ended.Gifts, 5)
	given := uint32(0)
	for _, gift := range ended.Gifts {
		assert.Equal(t, players[2], gift.To, "the German who bet nothing takes nothing")
		given += gift.Tiles
	}
	assert.Equal(t, uint32(237), given)
	assert.Len(t, g.planet.heldBy(players[2]), 150+237)
	assert.Zero(t, g.planet.held(), "the transfer freed every lock")
}

func TestOnlyALevel12PlayerWithAFlagWhoHoldsMostOfTheRegionOrganises(t *testing.T) {
	g := newGame(t)
	request := create_clash_usecase.Request{Game: clash.GamePlane, Organiser: cleo, Province: 173, TeamSize: 1, Count: 1}
	_, err := g.create.Execute(g.ctx(), request)
	require.ErrorIs(t, err, clash.ErrLevel)

	g.levels[cleo] = 12
	_, err = g.create.Execute(g.ctx(), request)
	require.ErrorIs(t, err, clash.ErrRegion, "cleo holds none of the region")

	g.held[cleo] = 201
	delete(g.flags, cleo)
	_, err = g.create.Execute(g.ctx(), request)
	require.ErrorIs(t, err, clash.ErrNoFlag)

	g.flags[cleo] = "fr"
	_, err = g.create.Execute(g.ctx(), request)
	require.NoError(t, err)
}

func TestAnOrganiserWhoHoldsHalfItsRegionOrLessIsRefused(t *testing.T) {
	g := newGame(t)
	g.levels[cleo] = 12
	request := create_clash_usecase.Request{Game: clash.GamePlane, Organiser: cleo, Province: 173, TeamSize: 1, Count: 1}
	for _, held := range []uint32{8, 77, 200} {
		g.held[cleo] = held
		_, err := g.create.Execute(g.ctx(), request)
		require.ErrorIs(t, err, clash.ErrRegion, "%d of the region's 400 tiles", held)
	}

	g.held[cleo] = 201
	_, err := g.create.Execute(g.ctx(), request)

	require.NoError(t, err, "201 of 400 is more than half")
}

func TestABetIsCappedByAllTheTilesItsPlayerHoldsUpToTheMostBet(t *testing.T) {
	g := newGame(t)
	for tile := clash.TileID(10_000); tile < 10_600; tile++ {
		g.planet.give(bob, "de", tile)
	}
	id := g.open(ada, 1, 0)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))

	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2000, Count: 500}))
	seated := g.clash(id).Players[1]
	assert.Len(t, seated.Stake, 500, "more than the region's 400 tiles: a bet reads every tile its player holds")
	assert.False(t, seated.Short)

	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2000, Count: 1000}))
	seated = g.clash(id).Players[1]
	assert.Len(t, seated.Stake, 605, "bob holds 605 tiles in all")
	assert.True(t, seated.Short)

	require.ErrorIs(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2000, Count: 1001}), clash.ErrInvalidBet,
		"the rules' most bet is 1,000")
}

func TestAPlayerWaitsInOneClashAtATime(t *testing.T) {
	g := newGame(t)
	first := g.open(ada, 1, 0)
	second := g.open(bob, 1, 0)
	require.NoError(t, g.join.Execute(g.ctx(), eve, first, nil))

	require.NoError(t, g.join.Execute(g.ctx(), eve, second, nil))

	assert.Len(t, g.clash(first).Players, 1, "eve left the clash it waited in")
	assert.Len(t, g.clash(second).Players, 2)

	third := g.open(ada, 1, 0)
	assert.Equal(t, clash.PhaseCancelled, g.phase(first), "the organiser opening another clash left its own")
	assert.Equal(t, clash.OrganiserLeft, g.clash(first).Cancel)
	assert.Equal(t, clash.PhaseOpen, g.phase(third))
}

func TestCrossedJoinsNeverWaitOnEachOther(t *testing.T) {
	g := newGame(t)
	g.flags[eve] = "de"
	first, second := g.open(ada, 3, 0), g.open(bob, 3, 0)
	require.NoError(t, g.join.Execute(g.ctx(), eve, first, nil))
	require.NoError(t, g.join.Execute(g.ctx(), dan, second, nil))

	for round := range 20 {
		from, to := first, second
		if round%2 == 1 {
			from, to = second, first
		}
		var wg sync.WaitGroup
		failed := make([]error, 2)
		wg.Go(func() { failed[0] = g.join.Execute(g.ctx(), eve, to, nil) })
		wg.Go(func() { failed[1] = g.join.Execute(g.ctx(), dan, from, nil) })
		wg.Wait()
		require.NoError(t, errors.Join(failed...), "round %d", round)
	}

	assert.Equal(t, []clash.AccountID{ada, eve}, accounts(g.clash(first).Players))
	assert.Equal(t, []clash.AccountID{bob, dan}, accounts(g.clash(second).Players))
}

func TestAPlayerInALockedClashStaysThere(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	other := g.open(cleo2(g), 1, 0)

	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, other, nil), clash.ErrBusy)
	_, err := g.create.Execute(g.ctx(), create_clash_usecase.Request{Game: clash.GamePlane, Organiser: ada, Province: 173, TeamSize: 1})
	require.ErrorIs(t, err, clash.ErrBusy)
	require.ErrorIs(t, g.leave.Execute(g.ctx(), bob, id), clash.ErrNotOpen)
}

func TestAKickedPlayerNeverComesBack(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 0)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
	require.ErrorIs(t, g.kick.Execute(g.ctx(), bob, id, ada), clash.ErrNotOrganiser)

	require.NoError(t, g.kick.Execute(g.ctx(), ada, id, bob))

	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, id, nil), clash.ErrKicked)
}

func TestAJoinOrABetClearsEveryReadyMark(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 2, 0)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
	g.readyAll(id)
	require.NoError(t, g.join.Execute(g.ctx(), dan, id, nil))
	for _, player := range g.clash(id).Players {
		assert.False(t, player.Ready)
	}

	g.readyAll(id)
	require.NoError(t, g.bet.Execute(g.ctx(), dan, id, clash.Bet{Epicentre: 4000, Count: 1}))

	for _, player := range g.clash(id).Players {
		assert.False(t, player.Ready)
	}
	assert.Contains(t, g.facts(), clash.Fact(clash.BetChanged{
		Clash: id, Version: g.clash(id).Version, Account: dan, Bet: clash.Bet{Epicentre: 4000, Count: 1},
		Stake: []clash.TileID{4000},
	}))
}

func TestALeaveOrAKickClearsEveryReadyMark(t *testing.T) {
	for name, out := range map[string]func(g *game, id clash.ID) error{
		"leave": func(g *game, id clash.ID) error { return g.leave.Execute(g.ctx(), eve, id) },
		"kick":  func(g *game, id clash.ID) error { return g.kick.Execute(g.ctx(), ada, id, eve) },
	} {
		t.Run(name, func(t *testing.T) {
			g := newGame(t)
			id := g.open(ada, 1, 0)
			g.seat(id, bob, clash.Bet{})
			g.seat(id, eve, clash.Bet{})
			g.readyAll(id)

			require.NoError(t, out(g, id))

			for _, player := range g.clash(id).Players {
				assert.False(t, player.Ready)
			}
			require.ErrorIs(t, g.lock.Execute(g.ctx(), ada, id), clash.ErrNotReady,
				"a clash of three is no duel without a new yes")
			assert.Contains(t, g.facts(), clash.Fact(clash.ReadyCleared{Clash: id, Version: g.clash(id).Version}))
		})
	}
}

func TestEachPlayerSitsWithItsLevel(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 2, 0)

	g.seat(id, cleo, clash.Bet{})

	players := g.clash(id).Players
	assert.Equal(t, []uint32{12, 3}, []uint32{players[0].Level, players[1].Level})
}

func TestABetsStakeIsPickedAsTheLockPicksItAndShowsShort(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 9})

	players := g.clash(id).Players
	assert.Equal(t, []clash.TileID{1000, 1001, 1002}, players[0].Stake, "the organiser's around the region's centre")
	assert.False(t, players[0].Short)
	assert.Equal(t, []clash.TileID{2000, 2001, 2002, 2003, 2004}, players[1].Stake)
	assert.True(t, players[1].Short, "bob holds 5 tiles for a bet of 9")
}

func TestAPlayerShortOfItsBetIsRefusedReadyAndShowsWhatItHolds(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 5})
	g.planet.give(eve, "it", 2000)

	require.ErrorIs(t, g.ready.Execute(g.ctx(), bob, id), clash.ErrShortBet)

	seated := g.clash(id).Players[1]
	assert.False(t, seated.Ready)
	assert.True(t, seated.Short)
	assert.Equal(t, []clash.TileID{2001, 2002, 2003, 2004}, seated.Stake, "the stake as it can be staked now")
	g.planet.give(bob, "de", 2000)
	require.NoError(t, g.ready.Execute(g.ctx(), bob, id))
	assert.True(t, g.clash(id).Players[1].Ready)
	assert.False(t, g.clash(id).Players[1].Short)
}

func TestAShortBetOpensTheClashAgainWithItsLocksGivenBack(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 5})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.stealFrom = bob

	require.NoError(t, g.tick())

	reopened := g.clash(id)
	assert.Equal(t, clash.PhaseOpen, reopened.Phase)
	assert.True(t, reopened.Players[1].Short)
	assert.Equal(t, []clash.TileID{2001, 2002, 2003, 2004}, reopened.Players[1].Stake, "the stake shows what it held")
	assert.False(t, reopened.Players[0].Ready)
	assert.Zero(t, g.planet.held(), "ada's lock was given back")
	facts := g.facts()
	assert.Contains(t, facts, clash.Fact(clash.BetShort{
		Clash: id, Version: reopened.Version - 1, Account: bob, Count: 5, Held: 4,
		Stake: []clash.TileID{2001, 2002, 2003, 2004},
	}))
	assert.Contains(t, facts, clash.Fact(clash.ReadyCleared{Clash: id, Version: reopened.Version}))

	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2000, Count: 4}))
	assert.False(t, g.clash(id).Players[1].Short)
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseLocked, g.phase(id))
	assert.Equal(t, 2, g.planet.held())
}

func TestATileTakenBetweenThePickAndTheLockIsPickedAgain(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.stealFrom = bob

	require.NoError(t, g.tick())

	locked := g.clash(id)
	assert.Equal(t, clash.PhaseLocked, locked.Phase)
	assert.False(t, locked.Players[1].Short, "bob still held 4 tiles for a bet of 2")
	held, ok := clash.ClashOf(locked).LockOf(bob)
	require.True(t, ok)
	assert.Equal(t, []clash.TileID{2001, 2002}, held.Tiles, "tile 2000 was taken: the next two nearest")
	assert.Equal(t, 2, g.planet.held())
}

func TestAPlayerLeftWithFewerTilesThanItsBetFallsShort(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 5})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.stealFrom = bob

	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhaseOpen, g.phase(id))
	assert.True(t, g.clash(id).Players[1].Short)
	assert.Zero(t, g.planet.held())
}

func TestAMapThatTakesNoLockOpensTheClashAgainWithNoBetShort(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.busy = true

	require.NoError(t, g.tick())

	reopened := g.clash(id)
	assert.Equal(t, clash.PhaseOpen, reopened.Phase)
	for _, player := range reopened.Players {
		assert.False(t, player.Short)
		assert.False(t, player.Ready)
	}
	assert.Contains(t, g.facts(), clash.Fact(clash.LockingStopped{
		Clash: id, Version: reopened.Version - 1, Reason: clash.StoppedMapBusy,
	}))

	g.planet.busy = false
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseLocked, g.phase(id))
}

func TestAPlayerLosingStakeRightsBeforeTheLockCannotJoinAgainUntilTheyReturn(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	// A temporary allegiance without stake rights has no eligible flag.
	g.flags[bob] = ""
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseOpen, g.phase(id))
	require.Equal(t, []clash.AccountID{ada}, accounts(g.clash(id).Players))
	require.Zero(t, g.planet.held())
	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, id, nil), clash.ErrNoFlag)
	g.flags[bob] = "de"
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
}

func TestAPlayerWhoPledgedAnotherFlagBeforeTheLockLeaves(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.flags[bob] = "it"

	require.NoError(t, g.tick())

	reopened := g.clash(id)
	assert.Equal(t, clash.PhaseOpen, reopened.Phase)
	assert.Equal(t, []clash.AccountID{ada}, accounts(reopened.Players))
	assert.False(t, reopened.Players[0].Ready)
	assert.Zero(t, g.planet.held())
	facts := g.facts()
	assert.Contains(t, facts, clash.Fact(clash.Left{
		Clash: id, Version: reopened.Version - 1, Account: bob, Reason: clash.AllegianceChanged,
	}))
	assert.Contains(t, facts, clash.Fact(clash.LockingStopped{
		Clash: id, Version: reopened.Version - 1, Reason: clash.StoppedAllegiance,
	}))
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil), "bob may sit again, for its new flag")
	assert.Equal(t, clash.Country("it"), g.clash(id).Players[1].Country)
}

func TestAnOrganiserWhoPledgedAnotherFlagBeforeTheLockCancelsItsClash(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.flags[ada] = "it"

	g.assertNothingMoved(id, clash.OrganiserLeft)
}

func TestAFlagPledgedAfterTheLockChangesNothingInTheClash(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.flags[bob] = "it"
	g.matches.end(id, "de", "fr")

	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhaseFinished, g.phase(id))
	assert.Equal(t, clash.Country("de"), g.planet.countryOf(1000), "bob won for the flag it sat for")
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob))
}

func TestABetAroundATileOfNoBoardIsRefused(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))

	err := g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 4_000_000_000, Count: 2})

	require.ErrorIs(t, err, clash.ErrInvalidBet)
	assert.Equal(t, clash.Bet{Epicentre: 1000, Count: 3}, g.clash(id).Players[1].Bet)
}

func TestWithTheSwitchOffEveryClashIsCancelledAndItsLocksGivenBack(t *testing.T) {
	g := newGame(t)
	playing := g.duel()
	open := g.open(cleo2(g), 1, 0)
	require.NoError(t, g.join.Execute(g.ctx(), dan, open, nil))

	for range 3 {
		require.NoError(t, g.drain.Execute(g.ctx()))
	}

	for _, id := range []clash.ID{playing, open} {
		assert.Equal(t, clash.PhaseCancelled, g.phase(id))
		assert.Equal(t, clash.SwitchedOff, g.clash(id).Cancel)
	}
	assert.Zero(t, g.planet.held(), "ada's and bob's locks given back")
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 1003, 1004, 1005}, g.planet.heldBy(ada))
	assert.Equal(t, []clash.TileID{2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob))
}

func TestWithTheSwitchOffAClashWhoseTilesMoveEnds(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.matches.end(id, "de", "fr")
	require.NoError(t, g.advance.Execute(g.ctx()))
	require.Equal(t, clash.PhaseSettling, g.phase(id))

	require.NoError(t, g.drain.Execute(g.ctx()))

	assert.Equal(t, clash.PhaseFinished, g.phase(id))
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob))
	assert.Zero(t, g.planet.held())
}

func TestAPauseCancelsWaitingAndPlayingClashesAndReleasesTheirBets(t *testing.T) {
	g := newGame(t)
	g.drained = []clash.Kind{clash.KindTest}
	paused := false
	g.playPaused = func(context.Context) (bool, error) { return paused, nil }
	g.boot()
	playing := g.duel()
	waiting := g.open(cleo2(g), 1, 0)

	require.NoError(t, g.drain.Execute(g.ctx()))
	assert.Equal(t, clash.PhasePlaying, g.phase(playing))
	assert.Equal(t, clash.PhaseOpen, g.phase(waiting))

	paused = true
	for range 3 {
		require.NoError(t, g.drain.Execute(g.ctx()))
	}

	assert.Equal(t, clash.PhaseCancelled, g.phase(playing))
	assert.Equal(t, clash.PhaseCancelled, g.phase(waiting))
	assert.True(t, g.matches.wasStopped(playing))
	assert.Zero(t, g.planet.held())
}

func TestEveryVersionOfAClashIsToldInOrder(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 2, 3)
	g.seat(id, cleo, clash.Bet{Epicentre: 3000, Count: 0})
	g.seat(id, bob, clash.Bet{Epicentre: 2004, Count: 5})
	g.seat(id, dan, clash.Bet{Epicentre: 4000, Count: 1})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.stealFrom = bob
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseOpen, g.phase(id), "bob's bet fell short")
	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2004, Count: 2}))
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())
	g.matches.end(id, "fr", "de")
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseFinished, g.phase(id))

	versions := []uint64{}
	for _, fact := range g.facts() {
		if stamp := fact.Stamp(); stamp.Clash == id && (len(versions) == 0 || versions[len(versions)-1] != stamp.Version) {
			versions = append(versions, stamp.Version)
		}
	}

	require.NotEmpty(t, versions)
	for i, version := range versions {
		assert.Equal(t, uint64(i+1), version, "every version told once, in order")
	}
	assert.Equal(t, g.clash(id).Version, versions[len(versions)-1])
}

func accounts(players []clash.Player) []clash.AccountID {
	out := make([]clash.AccountID, 0, len(players))
	for _, player := range players {
		out = append(out, player.Account)
	}
	return out
}

func TestALockWhoseAnswerWasLostIsKeptOnTheNextTick(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.lostLock = 1

	require.ErrorIs(t, g.advance.Execute(g.ctx()), errAway)
	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhaseLocked, g.phase(id))
	assert.Equal(t, 2, g.planet.held(), "the lock asked twice under one id is one lock")
}

func TestTheOrganiserLeavingCancelsItsClash(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))

	require.NoError(t, g.leave.Execute(g.ctx(), ada, id))

	assert.Equal(t, clash.PhaseCancelled, g.phase(id))
	other := g.open(bob, 1, 0)
	assert.Equal(t, clash.PhaseOpen, g.phase(other), "bob was freed from the cancelled clash")
}

func TestAnAbandonedClashIsCancelledAfterTheGracePeriodEvenAfterRestart(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))

	g.clock.Advance(5*time.Minute - time.Second)
	require.NoError(t, g.advance.Execute(g.ctx()))
	require.Equal(t, clash.PhaseOpen, g.phase(id))

	g.clock.Advance(time.Second)
	g.restart()
	g.assertNothingMoved(id, clash.OrganiserLeft)
	assert.Equal(t, 2, g.outbox(), "one opening and one cancellation")
	assert.Equal(t, clash.PhaseOpen, g.phase(g.open(bob, 1, 0)))
}

func TestAnOrganiserSeenRecentlyKeepsAnOldClashOpen(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.clock.Advance(10 * time.Hour)
	seen := g.clock.Now()
	g.presence = func(_ context.Context, account clash.AccountID) (time.Time, error) {
		assert.Equal(t, ada, account)
		return seen, nil
	}
	g.boot()

	require.NoError(t, g.advance.Execute(g.ctx()))
	require.Equal(t, clash.PhaseOpen, g.phase(id))

	g.clock.Advance(5 * time.Minute)
	g.assertNothingMoved(id, clash.OrganiserLeft)
}

func TestAnUnavailablePresenceCheckLeavesTheClashOpen(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.clock.Advance(5 * time.Minute)
	g.presence = func(context.Context, clash.AccountID) (time.Time, error) { return time.Time{}, errAway }
	g.boot()

	require.ErrorIs(t, g.advance.Execute(g.ctx()), errAway)
	assert.Equal(t, clash.PhaseOpen, g.phase(id))
	assert.Equal(t, 1, g.outbox())
}

func TestAnIdleCheckCannotCancelAClashThatStartsLocking(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	g.clock.Advance(5 * time.Minute)
	g.presence = func(ctx context.Context, account clash.AccountID) (time.Time, error) {
		return time.Time{}, g.lock.Execute(ctx, account, id)
	}
	g.boot()

	require.NoError(t, g.advance.Execute(g.ctx()))
	require.Equal(t, clash.PhaseLocking, g.phase(id))
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseLocked, g.phase(id))
}

func (g *game) assertNothingMoved(id clash.ID, reason clash.CancelReason) {
	g.t.Helper()
	require.NoError(g.t, g.tick())
	cancelled := g.clash(id)
	assert.Equal(g.t, clash.PhaseCancelled, cancelled.Phase)
	assert.Equal(g.t, reason, cancelled.Cancel)
	assert.Zero(g.t, g.planet.held(), "every lock given back")
	assert.Equal(g.t, []clash.TileID{1000, 1001, 1002, 1003, 1004, 1005}, g.planet.heldBy(ada))
	assert.Equal(g.t, []clash.TileID{2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob))
	assert.Contains(g.t, g.facts(), clash.Fact(clash.Cancelled{Clash: id, Version: cancelled.Version, Reason: reason}))
}

func TestTheOperatorCancelsALockedClash(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())

	phase, err := g.cancel.Execute(g.ctx(), id)

	require.NoError(t, err)
	assert.Equal(t, clash.PhaseCancelling, phase)
	g.assertNothingMoved(id, clash.OperatorCalled)
	phase, err = g.cancel.Execute(g.ctx(), id)
	require.NoError(t, err)
	assert.Equal(t, clash.PhaseCancelled, phase, "a cancel told twice is answered as it is")
}

func TestTheOperatorCancellingAPlayingClashStopsItsMatchBeforeTheBetsUnlock(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.matches.failStop = 1

	phase, err := g.cancel.Execute(g.ctx(), id)

	require.NoError(t, err)
	assert.Equal(t, clash.PhaseCancelling, phase)
	require.ErrorIs(t, g.advance.Execute(g.ctx()), errAway)
	assert.Equal(t, 2, g.planet.held(), "no bet unlocks while its match may fly on")
	g.assertNothingMoved(id, clash.OperatorCalled)
	assert.True(t, g.matches.wasStopped(id))
	_, booked := g.matches.teams(id)
	assert.False(t, booked, "ada and bob are free for another match")
	assert.False(t, g.clash(id).StopMatch)
}

func TestAPlayingClashWithNoBetCancelledStopsItsMatchFirst(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 0)
	g.seat(id, bob, clash.Bet{})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhasePlaying, g.phase(id))

	phase, err := g.cancel.Execute(g.ctx(), id)

	require.NoError(t, err)
	assert.Equal(t, clash.PhaseCancelling, phase, "it holds no lock, but its match flies")
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseCancelled, g.phase(id))
	assert.True(t, g.matches.wasStopped(id))
}

func TestAnOpenClashCancelledStopsNoMatch(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 0)

	phase, err := g.cancel.Execute(g.ctx(), id)

	require.NoError(t, err)
	assert.Equal(t, clash.PhaseCancelled, phase)
	assert.False(t, g.clash(id).StopMatch)
}

func TestAWinnersFlagClosedDuringTheMatchCancelsTheClashWithAReason(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.planet.closed = "de"
	g.matches.end(id, "de", "fr")

	require.NoError(t, g.tick())

	var told []clash.Fact
	for _, fact := range g.facts() {
		switch fact.(type) {
		case clash.Settling, clash.Cancelling, clash.Cancelled, clash.Finished:
			told = append(told, fact)
		}
	}
	require.Len(t, told, 3, "the page hears the ranking, then the cancel and its reason, and never a finish")
	assert.IsType(t, clash.Settling{}, told[0])
	assert.Equal(t, clash.PlanetRefused, told[1].(clash.Cancelling).Reason)
	assert.Equal(t, clash.PlanetRefused, told[2].(clash.Cancelled).Reason)
	assert.Equal(t, clash.PhaseCancelled, g.phase(id))
	assert.Zero(t, g.planet.held(), "every lock given back")
	assert.Equal(t, []clash.TileID{2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob), "nothing moved")
}

func TestARefusedMatchCancelsTheClash(t *testing.T) {
	g := newGame(t)
	g.matches.refuse = true
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())
	g.clock.Advance(5 * time.Second)

	g.assertNothingMoved(id, clash.MatchLost)
}

func TestAMatchTheMinigameLostCancelsTheClash(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.matches.forget()

	g.assertNothingMoved(id, clash.MatchLost)
}

func TestARankingThatDoesNotNameTheClashsCountriesCancelsTheClash(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.matches.end(id, "fr", "it")

	g.assertNothingMoved(id, clash.MatchLost)
}

func TestASeasonResetDuringTheClashCancelsIt(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.planet.reset()
	g.matches.end(id, "de", "fr")

	g.assertNothingMoved(id, clash.PlanetRefused)
}

func TestARestartWhileLockingLocksOnFromWhereItWas(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.failLock = 2
	require.Error(t, g.advance.Execute(g.ctx()))
	assert.Equal(t, clash.PhaseLocking, g.phase(id))

	g.restart()
	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhaseLocked, g.phase(id))
	assert.Equal(t, 2, g.planet.held())
}

func TestALockThatHangsIsCutAndTheClashLocksOnTheNextTry(t *testing.T) {
	t.Parallel()
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.hangLock = 1

	err := g.advance.Execute(g.ctx())

	require.ErrorIs(t, err, context.DeadlineExceeded)
	var step advance_clashes_usecase.StepFailed
	require.ErrorAs(t, err, &step)
	assert.Equal(t, advance_clashes_usecase.StepFailed{
		Clash: id, Phase: clash.PhaseLocking, Failures: 1, Next: g.clock.Now(), Err: step.Err,
	}, step)
	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseLocked, g.phase(id))
	assert.Equal(t, 2, g.planet.held())
}

func TestATransferThatHangsIsCutAndTheClashSettlesOnTheNextTry(t *testing.T) {
	t.Parallel()
	g := newGame(t)
	id := g.duel()
	g.matches.end(id, "de", "fr")
	require.NoError(t, g.advance.Execute(g.ctx()))
	g.planet.hangTransfer = 1

	require.ErrorIs(t, g.advance.Execute(g.ctx()), context.DeadlineExceeded)
	assert.Equal(t, clash.PhaseSettling, g.phase(id))

	require.NoError(t, g.tick())
	assert.Equal(t, clash.PhaseFinished, g.phase(id))
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob))
}

func TestAClashWhoseStepKeepsFailingIsTriedLessOften(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.matches.end(id, "de", "fr")
	require.NoError(t, g.advance.Execute(g.ctx()))
	g.planet.failTransfer = 5

	for range 3 {
		require.ErrorIs(t, g.advance.Execute(g.ctx()), errAway)
	}
	err := g.advance.Execute(g.ctx())
	var step advance_clashes_usecase.StepFailed
	require.ErrorAs(t, err, &step)
	assert.Equal(t, 4, step.Failures)
	assert.Equal(t, g.clock.Now().Add(2*time.Second), step.Next)

	require.NoError(t, g.advance.Execute(g.ctx()), "the clash waits its turn")
	assert.Equal(t, 1, g.planet.failTransfer)
	g.clock.Advance(2 * time.Second)
	require.ErrorAs(t, g.advance.Execute(g.ctx()), &step)
	assert.Equal(t, 5, step.Failures)
	assert.Equal(t, g.clock.Now().Add(4*time.Second), step.Next)

	g.clock.Advance(3 * time.Second)
	require.NoError(t, g.advance.Execute(g.ctx()))
	assert.Equal(t, clash.PhaseSettling, g.phase(id))
	g.clock.Advance(time.Second)
	require.NoError(t, g.advance.Execute(g.ctx()))
	assert.Equal(t, clash.PhaseFinished, g.phase(id))
}

func TestAClashWhoseStepHangsHoldsNoOtherBack(t *testing.T) {
	t.Parallel()
	g := newGame(t)
	settling := g.duel()
	g.matches.end(settling, "de", "fr")
	require.NoError(t, g.advance.Execute(g.ctx()))
	require.Equal(t, clash.PhaseSettling, g.phase(settling))
	g.levels[cleo], g.held[cleo] = 12, 300
	locking := g.open(cleo, 1, 2)
	g.seat(locking, dan, clash.Bet{Epicentre: 4000, Count: 1})
	g.readyAll(locking)
	require.NoError(t, g.lock.Execute(g.ctx(), cleo, locking))
	g.planet.hangTransfer = 1
	g.limits.Patience = 200 * time.Millisecond
	g.boot()

	began := time.Now()
	require.NoError(t, g.advance.Execute(g.ctx()))
	assert.Less(t, time.Since(began), time.Second, "the tick waits its patience, not the hung step")
	require.Eventually(t, func() bool { return g.phase(locking) == clash.PhaseLocked }, time.Second, 20*time.Millisecond,
		"the other clash locks while the first one's transfer hangs")
	require.NoError(t, g.advance.Execute(g.ctx()))
	assert.Equal(t, clash.PhaseSettling, g.phase(settling), "a clash whose step runs is not stepped twice")

	var cut bool
	require.Eventually(t, func() bool {
		err := g.advance.Execute(g.ctx())
		cut = cut || errors.Is(err, context.DeadlineExceeded)
		return cut && g.phase(settling) == clash.PhaseFinished
	}, 3*stepTimeout, 50*time.Millisecond, "the hung step is cut, and the next try lands")
}

func TestANewPhaseClearsTheWaitOfTheOldOne(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	g.planet.failLock = 4
	var step advance_clashes_usecase.StepFailed
	for range 4 {
		require.ErrorAs(t, g.advance.Execute(g.ctx()), &step)
	}
	require.Equal(t, g.clock.Now().Add(2*time.Second), step.Next)

	_, err := g.cancel.Execute(g.ctx(), id)
	require.NoError(t, err)
	require.NoError(t, g.advance.Execute(g.ctx()))

	assert.Equal(t, clash.PhaseCancelled, g.phase(id), "a cancel waits for no failure of the locking before it")
}

type unreadable struct{ *postgres_clash_store.Store }

func (unreadable) Clash(context.Context, clash.ID) (*clash.Clash, error) { return nil, errAway }

func TestAClashThatCannotBeReadIsTriedLessOften(t *testing.T) {
	g := newGame(t)
	g.duel()
	advance := advance_clashes_usecase.New(clashtx.New(g.db, g.store, inprocess_clash_feed.New(), cpoutbox.New(g.db), g.clock),
		advance_clashes_usecase.Stores{Clashes: unreadable{g.store}, Rules: g.rules, Outbox: cpoutbox.New(g.db)},
		advance_clashes_usecase.Ports{Planet: g.planet, Matches: g.matches, Allegiances: g.flags, Presence: g.presence}, g.clock, g.limits)

	var step advance_clashes_usecase.StepFailed
	for range 4 {
		require.ErrorAs(t, advance.Execute(g.ctx()), &step)
	}

	assert.Equal(t, 4, step.Failures)
	assert.Equal(t, clash.PhasePlaying, step.Phase)
	require.NoError(t, advance.Execute(g.ctx()), "the clash waits its turn")
}

func TestARestartWhileLockedStartsTheClashAtItsTime(t *testing.T) {
	g := newGame(t)
	id := g.open(ada, 1, 3)
	g.seat(id, bob, clash.Bet{Epicentre: 2000, Count: 2})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
	require.NoError(t, g.tick())

	g.restart()
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhasePlaying, g.phase(id))
}

func TestARestartWhilePlayingCancelsTheClash(t *testing.T) {
	g := newGame(t)
	id := g.duel()

	g.restart()

	g.assertNothingMoved(id, clash.MatchLost)
}

func TestARestartWhileSettlingMovesTheTilesOnce(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	g.matches.end(id, "de", "fr")
	g.planet.failTransfer = 1
	require.NoError(t, g.advance.Execute(g.ctx()))
	require.ErrorIs(t, g.advance.Execute(g.ctx()), errAway)
	assert.Equal(t, clash.PhaseSettling, g.phase(id))

	g.restart()
	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhaseFinished, g.phase(id))
	assert.Equal(t, []clash.TileID{1000, 1001, 1002, 2000, 2001, 2002, 2003, 2004}, g.planet.heldBy(bob))
}

func TestARestartWhileCancellingGivesTheLocksBack(t *testing.T) {
	g := newGame(t)
	id := g.duel()
	_, err := g.cancel.Execute(g.ctx(), id)
	require.NoError(t, err)
	g.planet.failUnlock = 1
	require.ErrorIs(t, g.advance.Execute(g.ctx()), errAway)
	assert.Equal(t, clash.PhaseCancelling, g.phase(id))

	g.restart()

	g.assertNothingMoved(id, clash.OperatorCalled)
}

func TestAClashBooksTheGameItsOrganiserPicked(t *testing.T) {
	for _, picked := range []clash.Game{clash.GamePlane, clash.GameLoop, clash.GameFlag} {
		t.Run(string(picked), func(t *testing.T) {
			g := newGame(t)
			id, err := g.create.Execute(g.ctx(), create_clash_usecase.Request{
				Organiser: ada, Province: 173, Game: picked, TeamSize: 1,
			})
			require.NoError(t, err)
			assert.Equal(t, picked, g.clash(id).Game)
			g.seat(id, bob, clash.Bet{Epicentre: 2004, Count: 0})
			g.readyAll(id)
			require.NoError(t, g.lock.Execute(g.ctx(), ada, id))
			require.NoError(t, g.tick())
			g.clock.Advance(5 * time.Second)
			require.NoError(t, g.tick())

			_, booked := g.matches.teams(id)
			require.True(t, booked)
			assert.Equal(t, picked, g.matches.game(id))
		})
	}
}

func TestAGameTheRulesDoNotOfferIsRefused(t *testing.T) {
	g := newGame(t)
	kept, err := g.rules.Rules(g.ctx())
	require.NoError(t, err)
	snapshot := kept.Snapshot()
	snapshot.Games = []clash.Game{clash.GamePlane}
	planeOnly, err := clash.RulesOf(snapshot)
	require.NoError(t, err)
	require.NoError(t, g.rules.Save(g.ctx(), planeOnly))

	for _, game := range []clash.Game{clash.GameLoop, clash.GameFlag, ""} {
		_, err = g.create.Execute(g.ctx(), create_clash_usecase.Request{Organiser: ada, Province: 173, Game: game, TeamSize: 1})
		require.ErrorIs(t, err, clash.ErrGameRefused)
	}
	assert.Equal(t, 0, g.outbox(), "a refused open tells the chat nothing")
}

func TestTheDaysFreeClashesAreCountedAndACancelGivesThemBack(t *testing.T) {
	g := newGame(t)
	kept, err := g.rules.Rules(g.ctx())
	require.NoError(t, err)
	snapshot := kept.Snapshot()
	snapshot.FreeOrganised, snapshot.FreeJoined = 1, 1
	few, err := clash.RulesOf(snapshot)
	require.NoError(t, err)
	require.NoError(t, g.rules.Save(g.ctx(), few))

	first := g.duel()
	g.matches.end(first, "fr", "de")
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseFinished, g.phase(first))

	_, err = g.create.Execute(g.ctx(), create_clash_usecase.Request{Game: clash.GamePlane, Organiser: ada, Province: 173, TeamSize: 1})
	require.ErrorIs(t, err, clash.ErrDailyLimit)
	other := g.open(cleo2(g), 1, 0)
	require.ErrorIs(t, g.join.Execute(g.ctx(), bob, other, nil), clash.ErrDailyLimit)

	g.clock.Advance(9 * time.Hour)
	require.NoError(t, g.join.Execute(g.ctx(), bob, other, nil), "a new game day began at 21:00 UTC")
}

func TestACancelledClashIsNotCounted(t *testing.T) {
	g := newGame(t)
	kept, err := g.rules.Rules(g.ctx())
	require.NoError(t, err)
	snapshot := kept.Snapshot()
	snapshot.FreeOrganised, snapshot.FreeJoined = 1, 1
	few, err := clash.RulesOf(snapshot)
	require.NoError(t, err)
	require.NoError(t, g.rules.Save(g.ctx(), few))

	first := g.duel()
	g.matches.forget()
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseCancelled, g.phase(first))

	id := g.open(ada, 1, 0)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
}

func cleo2(g *game) clash.AccountID {
	g.levels[cleo], g.held[cleo] = 12, 300
	return cleo
}

func TestChangingFlagsLeavesOldTilesOutOfTheStake(t *testing.T) {
	g := newGame(t)
	g.flags[bob] = "fr"
	g.planet.give(bob, "fr", 2010, 2011)
	id := g.open(ada, 2, 3)
	require.NoError(t, g.join.Execute(g.ctx(), bob, id, nil))
	assert.Equal(t, []clash.TileID{2010, 2011}, g.clash(id).Players[1].Stake)
	require.NoError(t, g.bet.Execute(g.ctx(), bob, id, clash.Bet{Epicentre: 2000, Count: 3}))
	seat := g.clash(id).Players[1]
	assert.True(t, seat.Short)
	assert.Equal(t, []clash.TileID{2010, 2011}, seat.Stake)
	require.ErrorIs(t, g.ready.Execute(g.ctx(), bob, id), clash.ErrShortBet)
}
