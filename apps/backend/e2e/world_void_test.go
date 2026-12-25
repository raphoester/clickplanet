package e2e_test

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1/voidv1connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
)

// The operator, the player and a spectator use the normal production
// listeners. An invitation to a rehearsal is never involved.
func (s *testSuite) TestWorldVoid() {
	t := s.T()
	ctx, cancel := context.WithTimeout(t.Context(), 80*time.Second)
	defer cancel()
	operator := s.game.newPlayer(t)
	operator.link("void-operator")
	operator.becomeOperator()
	player := s.game.newPlayer(t)
	player.link("void-fighter")
	// A previous invasion left this fighter three direct hits short of the first title.
	steps := player.track("void").GetSteps()
	require.Len(t, steps, 5)
	require.False(t, steps[0].GetEarned())
	scout := steps[0].GetThreshold()
	require.Greater(t, scout, uint64(3))
	_, err := s.game.schema(t, "planet").On(ctx).ExecContext(ctx, `
		INSERT INTO void_strikes(account_id, total, last_batch, last_count)
		VALUES ($1, $2, gen_random_uuid(), $2)`, player.account(), scout-3)
	require.NoError(t, err)
	api := player.clicks()
	const origin = uint32(79722)
	// Keep one claim on the other side of the world. The flag must
	// remain on the live ranking with half its original share.
	const flag = "mx"
	player.click(origin, flag)
	player.click(920000, flag)
	// The virus later targets the Void over this player's own flag.
	helper := s.game.newPlayer(t)
	helper.pledge("py")
	helper.click(457, "py")
	held := func() uint32 {
		r, err := api.GetHoldings(ctx, connect.NewRequest(&planetv1.GetHoldingsRequest{}))
		require.NoError(t, err)
		for _, row := range r.Msg.GetCountries() {
			if row.GetCountryId() == flag {
				return row.GetTiles()
			}
		}
		return 0
	}
	require.EqualValues(t, 2, held())
	desk := voidv1connect.NewAdminServiceClient(http.DefaultClient, s.game.adminURL)
	header := func(h http.Header) {
		h.Set("Origin", adminOrigin)
		h.Set("Cookie", operator.cookie+"; "+operator.adminCookie)
	}
	read := func(preview bool) (*voidv1.WorldVoidStatus, error) {
		req := connect.NewRequest(&voidv1.GetWorldVoidRequest{Preview: preview, Origin: origin})
		header(req.Header())
		res, err := desk.GetWorldVoid(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("read Void: %w", err)
		}
		return res.Msg.GetEvent(), nil
	}
	_, err = read(true)
	require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	operator.adminSignIn("void-operator")
	state, err := read(true)
	require.NoError(t, err)
	require.Equal(t, "earth-2", state.GetBoard())
	require.Positive(t, state.GetProjectedHeld())
	require.EqualValues(t, 800, state.GetProjectedArea())
	require.NotZero(t, state.GetSpore())
	require.EqualValues(t, 2, state.GetFronts())
	require.NotNil(t, state.GetOriginCoordinates())
	require.NotNil(t, state.GetSporeCoordinates())
	previewAt := func(fronts uint32, first, second *voidv1.VoidCoordinates) (*voidv1.WorldVoidStatus, error) {
		req := connect.NewRequest(&voidv1.GetWorldVoidRequest{Preview: true, Fronts: fronts, OriginCoordinates: first, SporeCoordinates: second})
		header(req.Header())
		res, e := desk.GetWorldVoid(ctx, req)
		if e != nil {
			return nil, fmt.Errorf("preview sites: %w", e)
		}
		return res.Msg.GetEvent(), nil
	}
	_, err = previewAt(1, &voidv1.VoidCoordinates{Latitude: state.GetOriginCoordinates().Latitude}, nil)
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	_, err = previewAt(2, state.GetOriginCoordinates(), state.GetOriginCoordinates())
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	pair, err := previewAt(2, state.GetOriginCoordinates(), state.GetSporeCoordinates())
	require.NoError(t, err)
	require.Equal(t, state.GetRevision(), pair.GetRevision())
	require.Equal(t, state.GetOrigin(), pair.GetOrigin())
	require.Equal(t, state.GetSpore(), pair.GetSpore())
	require.EqualValues(t, 2, held())
	command := func(action string, from *voidv1.WorldVoidStatus) (*voidv1.WorldVoidStatus, error) {
		m := &voidv1.ControlWorldVoidRequest{Revision: from.GetRevision(), Board: from.GetBoard(), Action: action}
		if action == "start" {
			m.Fronts = from.GetFronts()
			m.Origin = from.GetOrigin()
			m.Spore = from.GetSpore()
			m.Controls = from.GetControls()
		}
		if action == "tune" {
			m.Controls = &voidv1.VoidControls{Strength: 125, Automatic: true, Contain: true, MaxStrength: from.GetControls().GetMaxStrength()}
		}
		req := connect.NewRequest(m)
		header(req.Header())
		res, e := desk.ControlWorldVoid(ctx, req)
		if e != nil {
			return nil, fmt.Errorf("order Void: %w", e)
		}
		return res.Msg.GetEvent(), nil
	}
	events, err := api.ListenForEvents(ctx, connect.NewRequest(&planetv1.ListenForEventsRequest{}))
	require.NoError(t, err)
	defer func() { _ = events.Close() }()
	require.True(t, events.Receive())
	first, err := command("start", pair)
	require.NoError(t, err)
	require.Equal(t, "eruption", first.GetPhase())
	_, err = command("stop", state)
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	next := func() *planetv1.Occupation {
		for events.Receive() {
			if d := events.Msg().GetOccupation(); d != nil {
				return d
			}
		}
		t.Fatalf("no world patch: %v", events.Err())
		return nil
	}
	outbreak := func(d *planetv1.Occupation) *voidv1.Outbreak {
		t.Helper()
		require.Equal(t, "void", d.GetKind())
		var info voidv1.Outbreak
		require.NoError(t, proto.Unmarshal(d.GetAppearance(), &info))
		return &info
	}
	head := next()
	require.EqualValues(t, 1, head.GetArea())
	require.Equal(t, state.GetSpore(), outbreak(head).GetSpore())
	require.EqualValues(t, 4, outbreak(head).GetSporeInBeats())
	require.Equal(t, origin, head.GetCells()[0].GetTileId())
	strike := func(tile, born uint32) (*connect.Response[planetv1.ClickResponse], error) {
		req := connect.NewRequest(&planetv1.ClickRequest{CountryId: flag, TileId: tile, OccupationTarget: &planetv1.OccupationTarget{Opening: head.GetOpening(), Born: born}})
		player.send(req.Header())
		return api.Click(ctx, req)
	}
	_, err = strike(origin, 0)
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	for d := head; outbreak(d).GetRemainingBeats() > 0; {
		d = next()
	}
	tuned, err := command("tune", first)
	require.NoError(t, err)
	require.EqualValues(t, 125, tuned.GetControls().GetStrength())
	require.EqualValues(t, 800, tuned.GetArea())
	require.EqualValues(t, 12, tuned.GetHearts())
	require.Positive(t, tuned.GetCounterattackBeats())
	snapshot := func() *planetv1.GetMapResponse {
		batch, e := api.GetMap(ctx, connect.NewRequest(&planetv1.GetMapRequest{StartTileId: 1, EndTileId: origin}))
		require.NoError(t, e)
		return batch.Msg
	}
	batch := snapshot()
	require.Equal(t, head.GetOpening().GetEpoch(), batch.GetOccupation().GetOpening().GetEpoch())
	require.Equal(t, batch.GetVersion().GetSeq(), batch.GetOccupation().GetVersion().GetSeq())
	var target *planetv1.OccupiedTile
	for _, c := range batch.GetOccupation().GetCells() {
		if c.GetOpen() && c.GetHp() == 3 && c.GetTileId() > 1000 {
			target = c
			break
		}
	}
	require.NotNil(t, target)
	for range 3 {
		r, e := strike(target.GetTileId(), target.GetBorn())
		require.NoError(t, e)
		require.NotNil(t, r.Msg.GetBudget())
	}
	_, err = strike(target.GetTileId(), target.GetBorn())
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	paused, err := command("pause", tuned)
	require.NoError(t, err)
	require.True(t, paused.GetPaused())
	require.EqualValues(t, 3, paused.GetStrikes())
	require.EqualValues(t, 1, paused.GetLiberated())
	require.EqualValues(t, 1, held())
	during := s.game.roundStandingOf(t, flag)
	require.Positive(t, during.GetShare())
	require.EqualValues(t, 2, player.myTally().GetTiles(), "a strike grants no take")

	// A second player uses the live wallet on the same board. The
	// opening's northern edge is adjacent to 80290 and the bare tile
	// 297389 on earth-2. None of these takes belong to the first player.
	grant := connect.NewRequest(&planetv1.GrantChargesRequest{
		AccountId: helper.account(), SpreadClicks: 3, Enclosures: 1, Bombs: 1, Viruses: 1, Rallies: 1,
	})
	header(grant.Header())
	_, err = planetv1connect.NewAdminServiceClient(http.DefaultClient, s.game.adminURL).GrantCharges(ctx, grant)
	require.NoError(t, err)
	var resumed *voidv1.WorldVoidStatus
	s.exerciseVoidBonuses(ctx, helper, origin, head, func() {
		resumed, err = command("resume", paused)
		require.NoError(t, err)
	})

	// Enlistment opens once the defenders have had their counterattack.
	for next().GetAdvanceCost() == 0 {
	}
	checkReturn := s.playForVoid(ctx, head.GetOpening())
	stopped, err := command("stop", resumed)
	require.NoError(t, err)
	require.Zero(t, stopped.GetArea())
	checkReturn()
	require.Nil(t, snapshot().GetOccupation())
	_, err = strike(origin, 0)
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	require.EqualValues(t, 2, held())
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		track := player.on(c).track("void")
		require.Len(c, track.GetSteps(), 5)
		assert.Equal(c, scout, track.GetProgress())
		assert.Equal(c, scout, player.on(c).xp().GetVoidStrikes())
		assert.Equal(c, "void_scout", track.GetSteps()[0].GetTitle().GetId())
		assert.True(c, track.GetSteps()[0].GetEarned())
		assert.False(c, track.GetSteps()[1].GetEarned())
	}, 10*time.Second, 100*time.Millisecond, "the fighter keeps their direct hits, XP and title after the invasion")
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		after := s.game.roundStandingOf(tickOf(t, c), flag)
		assert.InEpsilon(c, 2*during.GetShare(), after.GetShare(), 1e-9)
	}, 10*time.Second, 100*time.Millisecond, "scoring sees the original territory again")
	holder, err := api.GetTileHolder(ctx, connect.NewRequest(&planetv1.GetTileHolderRequest{TileId: origin}))
	require.NoError(t, err)
	require.Equal(t, player.account(), holder.Msg.GetHolder().GetAccountId())
	single, err := previewAt(1, state.GetOriginCoordinates(), nil)
	require.NoError(t, err)
	require.EqualValues(t, 400, single.GetProjectedArea())
	require.EqualValues(t, 1, single.GetFronts())
	require.Nil(t, single.GetSporeCoordinates())
	require.Zero(t, single.GetSpore())
	require.Nil(t, snapshot().GetOccupation())
	one, err := command("start", single)
	require.NoError(t, err)
	require.Equal(t, single.GetOrigin(), one.GetOrigin())
	require.EqualValues(t, 1, one.GetFronts())
	require.Zero(t, one.GetSpore())
	require.Zero(t, outbreak(snapshot().GetOccupation()).GetSporeInBeats())
	_, err = command("stop", one)
	require.NoError(t, err)
	require.Nil(t, snapshot().GetOccupation())
	require.EqualValues(t, 2, held())
}

// A spectator sees the pledge and the automatic return on the same roster
// line. The supporter never has to announce a new flag or reload the page.
func (s *testSuite) playForVoid(ctx context.Context, opening *planetv1.MapVersion) func() {
	t := s.T()
	supporter := s.game.namedPlayer(t, "void-supporter", "Nightfall")
	supporter.pledge("ie")
	account := supporter.account()
	require.NotEmpty(t, supporter.missions())
	req := connect.NewRequest(&playerv1.AnnounceRequest{CountryId: "ie"})
	supporter.send(req.Header())
	_, err := supporter.players().Announce(ctx, req)
	require.NoError(t, err)
	stream, err := supporter.players().ListenForEvents(ctx, connect.NewRequest(&playerv1.ListenForEventsRequest{}))
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })
	require.True(t, stream.Receive())
	var key string
	for _, entry := range stream.Msg().GetRoster().GetEntries() {
		if entry.GetAccountId() == account {
			key = entry.GetKey()
			require.Equal(t, "ie", entry.GetCountryId())
		}
	}
	require.NotEmpty(t, key)
	check := func(flag string) *planetv1.Allegiance {
		t.Helper()
		get := connect.NewRequest(&planetv1.GetAllegianceRequest{})
		supporter.send(get.Header())
		current, err := supporter.clicks().GetAllegiance(ctx, get)
		require.NoError(t, err)
		require.Equal(t, flag, current.Msg.GetAllegiance().GetCountryId())
		for stream.Receive() {
			if entry := stream.Msg().GetEntry(); entry.GetAccountId() == account {
				require.Equal(t, key, entry.GetKey())
				require.Equal(t, flag, entry.GetCountryId())
				return current.Msg.GetAllegiance()
			}
		}
		t.Fatalf("no roster change to %q: %v", flag, stream.Err())
		return nil
	}
	s.strikeVoid(ctx, supporter, "ie", opening)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.EqualValues(c, 1, supporter.on(c).ownStats().GetStreakCurrent())
	}, 10*time.Second, 100*time.Millisecond, "a day spent only on the Void is a day of the streak")
	require.Zero(t, supporter.ownStats().GetTilesTaken())
	join := connect.NewRequest(&planetv1.PledgeAllegianceRequest{Occupation: &planetv1.OccupationPledge{Opening: opening, Supporting: true}})
	supporter.send(join.Header())
	_, err = supporter.clicks().PledgeAllegiance(ctx, join)
	require.NoError(t, err)
	require.True(t, check("void").GetPolicy().GetNoBonuses())
	require.Empty(t, supporter.missions())
	say := connect.NewRequest(&chatv1.SendMessageRequest{
		FlagRoom: "void", CountryId: "void", Body: &chatv1.SendMessageRequest_Text{Text: "Protect the heart"},
	})
	supporter.send(say.Header())
	sent, err := supporter.chat().SendMessage(ctx, say)
	require.NoError(t, err)
	require.Equal(t, "void", sent.Msg.GetMessage().GetCountryId())
	return func() {
		require.Nil(t, check("ie").GetPolicy())
		require.NotEmpty(t, supporter.missions())
	}
}

// A refused strike costs nothing, so try the open cells until one is paid.
func (s *testSuite) strikeVoid(ctx context.Context, fighter *gamer, country string, opening *planetv1.MapVersion) {
	t := s.T()
	t.Helper()
	res, err := fighter.clicks().GetMap(ctx, connect.NewRequest(&planetv1.GetMapRequest{StartTileId: 1, EndTileId: 100_000}))
	require.NoError(t, err)
	for _, cell := range res.Msg.GetOccupation().GetCells() {
		if !cell.GetOpen() {
			continue
		}
		req := connect.NewRequest(&planetv1.ClickRequest{
			TileId: cell.GetTileId(), CountryId: country,
			OccupationTarget: &planetv1.OccupationTarget{Opening: opening, Born: cell.GetBorn()},
		})
		fighter.send(req.Header())
		if _, err = fighter.clicks().Click(ctx, req); err == nil {
			return
		}
	}
	t.Fatalf("no strike was accepted: %v", err)
}

func (s *testSuite) exerciseVoidBonuses(ctx context.Context, helper *gamer, origin uint32, head *planetv1.Occupation, resume func()) {
	t := s.T()
	t.Helper()
	api := helper.clicks()
	edge := func(id uint32) *planetv1.OccupiedTile {
		t.Helper()
		r, e := api.GetMap(ctx, connect.NewRequest(&planetv1.GetMapRequest{StartTileId: id, EndTileId: id}))
		require.NoError(t, e)
		if len(r.Msg.GetOccupation().GetCells()) == 0 {
			return nil
		}
		return r.Msg.GetOccupation().GetCells()[0]
	}
	aim := &planetv1.OccupationTarget{Opening: head.GetOpening(), Born: edge(457).GetBorn()}
	click := func(id uint32, target *planetv1.OccupationTarget, spread, enclose bool) (*planetv1.ClickBudget, error) {
		request := connect.NewRequest(&planetv1.ClickRequest{CountryId: "py", TileId: id, OccupationTarget: target, Spread: spread, Enclose: enclose})
		helper.send(request.Header())
		res, e := api.Click(ctx, request)
		if e != nil {
			return nil, fmt.Errorf("play bonus: %w", e)
		}
		return res.Msg.GetBudget(), nil
	}
	virus := func() error {
		req := connect.NewRequest(&planetv1.UseVirusRequest{TileId: 457, CountryId: "py", OccupationTarget: aim})
		helper.send(req.Header())
		if _, e := api.UseVirus(ctx, req); e != nil {
			return fmt.Errorf("infect the Void: %w", e)
		}
		return nil
	}
	_, err := click(457, aim, true, false)
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(virus()))
	require.EqualValues(t, 3, helper.charges().GetSpreadClicksLeft())
	require.EqualValues(t, 1, helper.charges().GetViruses())
	resume()

	point := &planetv1.GlobePoint{X: -0.63766336, Y: 0.76951522, Z: 0.03509632}
	rally := connect.NewRequest(&planetv1.CallRallyRequest{CountryId: "py", Point: point})
	helper.send(rally.Header())
	_, err = api.CallRally(ctx, rally)
	require.NoError(t, err)
	_, err = click(457, aim, true, true)
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	budget, err := click(457, aim, true, false)
	require.NoError(t, err)
	require.InDelta(t, .5, budget.GetSpent(), 1e-9)
	require.EqualValues(t, 2, helper.charges().GetSpreadClicksLeft())
	require.EqualValues(t, 2, edge(457).GetHp())
	require.EqualValues(t, 2, edge(80290).GetHp())
	heart := edge(origin)
	var tissue voidv1.Tissue
	require.NoError(t, proto.Unmarshal(heart.GetAppearance(), &tissue))
	require.False(t, heart.GetOpen())
	require.EqualValues(t, 144, tissue.GetEnergyCapacity())
	require.Positive(t, heart.GetHp())
	require.LessOrEqual(t, heart.GetHp(), tissue.GetEnergyCapacity())

	_, err = click(297389, nil, true, false)
	require.NoError(t, err)
	require.EqualValues(t, 1, helper.charges().GetSpreadClicksLeft())
	require.EqualValues(t, 1, edge(457).GetHp())
	require.NoError(t, virus())
	require.Zero(t, helper.charges().GetViruses())
	require.Nil(t, edge(457))
	owner, err := api.GetTileHolder(ctx, connect.NewRequest(&planetv1.GetTileHolderRequest{TileId: 457}))
	require.NoError(t, err)
	require.Equal(t, helper.account(), owner.Msg.GetHolder().GetAccountId())
	_, err = click(457, aim, true, false)
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	require.EqualValues(t, 1, helper.charges().GetSpreadClicksLeft())

	beforeBomb := edge(80290).GetHp()
	require.Positive(t, beforeBomb)
	bomb := connect.NewRequest(&planetv1.DropBombRequest{CountryId: "py", Target: point})
	helper.send(bomb.Header())
	_, err = api.DropBomb(ctx, bomb)
	require.NoError(t, err)
	require.Equal(t, beforeBomb-1, edge(80290).GetHp())
	require.Zero(t, helper.charges().GetBombs())

	// At the other end of the eruption, leave a disc of seven cells in
	// the middle of a twelve-tile wall. The centre has no exposed edge.
	const closing = uint32(299933)
	wall := []uint32{
		298470, 298471, 298472, 298837, 299201, 299567, 299934, // Clear the infested section first.
		298834, 299197, 299564, 299932, closing,
	}
	for _, id := range wall[:7] {
		c := edge(id)
		require.True(t, c.GetOpen(), "expose %d", id)
		for range c.GetHp() {
			_, err = click(id, &planetv1.OccupationTarget{Opening: head.GetOpening(), Born: c.GetBorn()}, false, false)
			require.NoError(t, err)
		}
	}
	for _, id := range wall[:len(wall)-1] {
		_, err = click(id, nil, false, false)
		require.NoError(t, err)
	}
	const centre = uint32(299199)
	require.False(t, edge(centre).GetOpen())
	require.EqualValues(t, 1, helper.charges().GetEnclosures())
	spectator := s.game.listen(t, ctx)
	req := connect.NewRequest(&planetv1.ListenForEventsRequest{})
	helper.send(req.Header())
	own, err := api.ListenForEvents(ctx, req)
	require.NoError(t, err)
	defer func() { _ = own.Close() }()
	require.True(t, own.Receive())
	_, err = click(closing, nil, false, true)
	require.NoError(t, err)
	require.Zero(t, helper.charges().GetEnclosures())
	for _, id := range []uint32{centre, 298835, 298836, 299198, 299200, 299565, 299566} {
		require.EqualValues(t, 2, edge(id).GetHp(), "one hit on %d", id)
	}
	require.Eventually(t, func() bool { return spectator.enclosureAt(closing) != nil }, 3*time.Second, 10*time.Millisecond)
	event := spectator.enclosureAt(closing)
	require.ElementsMatch(t, wall, event.GetWallTileIds())
	require.Empty(t, event.GetFilledTileIds(), "no underlying flag is taken")
	require.False(t, event.GetYours())
	for own.Receive() {
		if ack := own.Msg().GetTilesEnclosed(); ack.GetClosingTileId() == closing {
			require.True(t, ack.GetYours(), "the spender must see the charge deduction")
			return
		}
	}
	t.Fatalf("no enclosure acknowledgement: %v", own.Err())
}
