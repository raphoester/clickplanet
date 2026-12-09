package matchesv1controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	matchesv1 "github.com/raphoester/countryclicker-backend/generated/proto/matches/v1"
	"github.com/raphoester/countryclicker-backend/generated/proto/matches/v1/matchesv1connect"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// Well under Cloudflare's ~125s idle cut on a silent stream.
const DefaultHeartbeat = 30 * time.Second

// ErrUnknownCaller is the callers' answer to a call whose token names no guest.
var ErrUnknownCaller = errors.New("the call's token names no guest")

type Callers interface {
	PlayerOf(ctx context.Context, header http.Header) (match.Player, error)
}

type Service struct {
	Callers   Callers
	Rules     rules.Store
	Rooms     rooms.Executor
	Heartbeat time.Duration
}

var _ matchesv1connect.MatchServiceHandler = Service{}

func (s Service) Play(
	ctx context.Context,
	req *connect.Request[matchesv1.PlayRequest],
) (*connect.Response[matchesv1.PlayResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	inForce, err := s.Rules.InForce(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the rules: %w", err)
	}
	id, err := s.Rooms.Play(player, ground.Flag(req.Msg.GetFlag()), inForce)
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.PlayResponse{MatchId: id.String()}), nil
}

func (s Service) JoinRoom(
	ctx context.Context,
	req *connect.Request[matchesv1.JoinRoomRequest],
) (*connect.Response[matchesv1.JoinRoomResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	in, err := s.Rooms.Join(id, player, ground.Flag(req.Msg.GetFlag()))
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.JoinRoomResponse{MatchId: in.String()}), nil
}

func (s Service) Rematch(
	ctx context.Context,
	req *connect.Request[matchesv1.RematchRequest],
) (*connect.Response[matchesv1.RematchResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	in, err := s.Rooms.Rematch(id, player)
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.RematchResponse{MatchId: in.String()}), nil
}

func (s Service) ChangeFlag(
	ctx context.Context,
	req *connect.Request[matchesv1.ChangeFlagRequest],
) (*connect.Response[matchesv1.ChangeFlagResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := s.Rooms.ChangeFlag(id, player.Guest, ground.Flag(req.Msg.GetFlag())); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.ChangeFlagResponse{}), nil
}

func (s Service) LeaveRoom(
	ctx context.Context,
	req *connect.Request[matchesv1.LeaveRoomRequest],
) (*connect.Response[matchesv1.LeaveRoomResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := s.Rooms.Leave(id, player.Guest); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.LeaveRoomResponse{}), nil
}

func (s Service) ListRooms(
	ctx context.Context,
	req *connect.Request[matchesv1.ListRoomsRequest],
) (*connect.Response[matchesv1.ListRoomsResponse], error) {
	if _, err := s.player(ctx, req.Header()); err != nil {
		return nil, err
	}
	listed := s.Rooms.List()
	response := &matchesv1.ListRoomsResponse{Rooms: make([]*matchesv1.Room, len(listed))}
	for i, summary := range listed {
		nations := make([]*matchesv1.RoomNation, len(summary.Nations))
		for j, nation := range summary.Nations {
			nations[j] = &matchesv1.RoomNation{
				Flag:   string(nation.Flag),
				Humans: uint32(nation.Humans), //nolint:gosec // a match has a handful of seats.
			}
		}
		response.Rooms[i] = &matchesv1.Room{
			MatchId:         summary.ID.String(),
			Phase:           phaseOf(summary.Phase),
			CountdownEndsAt: timestamppb.New(summary.CountdownEnds),
			SeatCount:       uint32(summary.Settings.Seats),          //nolint:gosec // a match has a handful of seats.
			SeatsPerNation:  uint32(summary.Settings.SeatsPerNation), //nolint:gosec // a match has a handful of seats.
			Nations:         nations,
			Humans:          uint32(summary.Humans), //nolint:gosec // a match has a handful of seats.
			MatchLength:     durationpb.New(summary.Settings.Length),
			Stopped:         summary.Stopped,
			MapSize:         sizeOf(summary.Settings.Size),
		}
	}
	return connect.NewResponse(response), nil
}

func (s Service) GetCurrentMatch(
	ctx context.Context,
	req *connect.Request[matchesv1.GetCurrentMatchRequest],
) (*connect.Response[matchesv1.GetCurrentMatchResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	response := &matchesv1.GetCurrentMatchResponse{}
	if id, ok := s.Rooms.Current(player.Guest); ok {
		response.MatchId = new(id.String())
	}
	return connect.NewResponse(response), nil
}

func (s Service) Click(
	ctx context.Context,
	req *connect.Request[matchesv1.ClickRequest],
) (*connect.Response[matchesv1.ClickResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	use := match.Use{Spread: req.Msg.GetSpread(), Enclose: req.Msg.GetEnclose()}
	budget, err := s.Rooms.Click(id, player.Guest, ground.Tile(req.Msg.GetTile()), use)
	if errors.Is(err, match.ErrThrottled) {
		return nil, throttled(err, budget)
	}
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.ClickResponse{Budget: budgetOf(budget)}), nil
}

func (s Service) UseVirus(
	ctx context.Context,
	req *connect.Request[matchesv1.UseVirusRequest],
) (*connect.Response[matchesv1.UseVirusResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := s.Rooms.UseVirus(id, player.Guest, ground.Tile(req.Msg.GetTile())); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.UseVirusResponse{}), nil
}

func (s Service) DropBomb(
	ctx context.Context,
	req *connect.Request[matchesv1.DropBombRequest],
) (*connect.Response[matchesv1.DropBombResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	blast, err := s.Rooms.Drop(id, player.Guest, ground.Tile(req.Msg.GetTile()))
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.DropBombResponse{
		Bombs: uint32(blast.Charges.Bombs), //nolint:gosec // a seat holds a handful.
	}), nil
}

func (s Service) PlaceShield(
	ctx context.Context,
	req *connect.Request[matchesv1.PlaceShieldRequest],
) (*connect.Response[matchesv1.PlaceShieldResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	placement, err := s.Rooms.PlaceShield(id, player.Guest, ground.Tile(req.Msg.GetTile()))
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.PlaceShieldResponse{Charges: chargesOf(placement.Charges)}), nil
}

func (s Service) UseRefill(
	ctx context.Context,
	req *connect.Request[matchesv1.UseRefillRequest],
) (*connect.Response[matchesv1.UseRefillResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	refilling, err := s.Rooms.UseRefill(id, player.Guest)
	if err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.UseRefillResponse{
		Budget: budgetOf(refilling.Budget), Charges: chargesOf(refilling.Charges),
	}), nil
}

func (s Service) KickPlayer(
	ctx context.Context,
	req *connect.Request[matchesv1.KickPlayerRequest],
) (*connect.Response[matchesv1.KickPlayerResponse], error) {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := s.Rooms.Kick(id, player.Guest, req.Msg.GetGuest()); err != nil {
		if errors.Is(err, match.ErrNotSeated) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.KickPlayerResponse{}), nil
}

func (s Service) StopCountdown(
	ctx context.Context,
	req *connect.Request[matchesv1.StopCountdownRequest],
) (*connect.Response[matchesv1.StopCountdownResponse], error) {
	player, id, err := s.caller(ctx, req.Header(), req.Msg.GetMatchId())
	if err != nil {
		return nil, err
	}
	if err := s.Rooms.Stop(id, player.Guest); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.StopCountdownResponse{}), nil
}

func (s Service) RestartCountdown(
	ctx context.Context,
	req *connect.Request[matchesv1.RestartCountdownRequest],
) (*connect.Response[matchesv1.RestartCountdownResponse], error) {
	player, id, err := s.caller(ctx, req.Header(), req.Msg.GetMatchId())
	if err != nil {
		return nil, err
	}
	if err := s.Rooms.Restart(id, player.Guest); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.RestartCountdownResponse{}), nil
}

func (s Service) StartNow(
	ctx context.Context,
	req *connect.Request[matchesv1.StartNowRequest],
) (*connect.Response[matchesv1.StartNowResponse], error) {
	player, id, err := s.caller(ctx, req.Header(), req.Msg.GetMatchId())
	if err != nil {
		return nil, err
	}
	if err := s.Rooms.StartNow(id, player.Guest, int(req.Msg.GetBots())); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.StartNowResponse{}), nil
}

func (s Service) ChangeSettings(
	ctx context.Context,
	req *connect.Request[matchesv1.ChangeSettingsRequest],
) (*connect.Response[matchesv1.ChangeSettingsResponse], error) {
	player, id, err := s.caller(ctx, req.Header(), req.Msg.GetMatchId())
	if err != nil {
		return nil, err
	}
	wire := req.Msg.GetSettings()
	bots, err := difficultyNamed(wire.GetBotDifficulty())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	size, err := sizeNamed(wire.GetMapSize())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	knockOut, err := knockOutNamed(wire.GetKnockOut())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	settings := rules.Settings{
		Length:         wire.GetMatchLength().AsDuration(),
		Seats:          int(wire.GetSeatCount()),
		SeatsPerNation: int(wire.GetSeatsPerNation()),
		Bots:           bots,
		Size:           size,
		KnockOut:       knockOut,
	}
	if err := s.Rooms.Configure(id, player.Guest, settings); err != nil {
		return nil, refusal(err)
	}
	return connect.NewResponse(&matchesv1.ChangeSettingsResponse{}), nil
}

func (s Service) caller(ctx context.Context, header http.Header, matchID string) (match.Player, match.ID, error) {
	player, err := s.player(ctx, header)
	if err != nil {
		return match.Player{}, match.ID{}, err
	}
	id, err := match.ParseID(matchID)
	if err != nil {
		return match.Player{}, match.ID{}, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return player, id, nil
}

func (s Service) ListenForEvents(
	ctx context.Context,
	req *connect.Request[matchesv1.ListenForEventsRequest],
	stream *connect.ServerStream[matchesv1.MatchEvent],
) error {
	player, err := s.player(ctx, req.Header())
	if err != nil {
		return err
	}
	id, err := match.ParseID(req.Msg.GetMatchId())
	if err != nil {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	subscription, err := s.Rooms.Listen(id)
	if err != nil {
		return refusal(err)
	}
	defer subscription.Close()

	if err := stream.Send(counted(stateEvent(subscription.State, player.Guest), subscription.Seq)); err != nil {
		return err //nolint:wrapcheck // the stream is gone.
	}
	if subscription.Ended != nil {
		if err := stream.Send(counted(endedEvent(*subscription.Ended, player.Guest), subscription.Seq)); err != nil {
			return err //nolint:wrapcheck // the stream is gone.
		}
	}

	heartbeat := s.Heartbeat
	if heartbeat <= 0 {
		heartbeat = DefaultHeartbeat
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	version, seq := subscription.State.Version, subscription.Seq

	for {
		var event *matchesv1.MatchEvent
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			event = heartbeatEvent(version, seq, subscription.Clock())
		case change, open := <-subscription.Events:
			if !open {
				return nil
			}
			version, seq = versionAfter(change, version), change.Seq
			event = eventOf(change, player.Guest)
		}
		if err := stream.Send(event); err != nil {
			return err //nolint:wrapcheck // the stream is gone.
		}
	}
}

func counted(event *matchesv1.MatchEvent, seq uint64) *matchesv1.MatchEvent {
	event.Seq = seq
	return event
}

func heartbeatEvent(version, seq uint64, clock rooms.Clock) *matchesv1.MatchEvent {
	return counted(&matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_Heartbeat{
		Heartbeat: &matchesv1.Heartbeat{Version: version, TimeLeft: leftOf(clock)},
	}}, seq)
}

func leftOf(clock rooms.Clock) *durationpb.Duration {
	if !clock.Runs {
		return nil
	}
	return durationpb.New(clock.Left)
}

func versionAfter(change rooms.Event, before uint64) uint64 {
	switch {
	case change.State != nil:
		return change.State.Version
	case change.Take != nil:
		return change.Take.Version
	case change.Blast != nil:
		return change.Blast.Version
	case change.Claim != nil:
		return change.Claim.Version
	case change.KnockOut != nil:
		return change.KnockOut.Version
	case change.Placement != nil:
		return change.Placement.Version
	}
	return before
}

func eventOf(change rooms.Event, guest string) *matchesv1.MatchEvent {
	var event *matchesv1.MatchEvent
	switch {
	case change.State != nil:
		event = stateEvent(*change.State, guest)
	case change.Take != nil:
		event = takenEvent(*change.Take)
	case change.Blast != nil:
		event = blastEvent(*change.Blast)
	case change.Claim != nil:
		event = claimEvent(*change.Claim)
	case change.KnockOut != nil:
		event = knockedOutEvent(*change.KnockOut)
	case change.Loot != nil:
		event = lootEvent(*change.Loot)
	case change.Dropped != nil:
		event = droppedEvent(*change.Dropped)
	case change.Placement != nil:
		event = placedEvent(*change.Placement)
	case change.Refill != nil:
		event = refilledEvent(*change.Refill)
	case change.End != nil:
		event = endedEvent(*change.End, guest)
	}
	return counted(event, change.Seq)
}

func (s Service) player(ctx context.Context, header http.Header) (match.Player, error) {
	player, err := s.Callers.PlayerOf(ctx, header)
	if errors.Is(err, ErrUnknownCaller) {
		return match.Player{}, connect.NewError(connect.CodeUnauthenticated, err)
	}
	if err != nil {
		return match.Player{}, fmt.Errorf("failed to read the caller: %w", err)
	}
	return player, nil
}

func budgetOf(budget match.Budget) *matchesv1.ClickBudget {
	return &matchesv1.ClickBudget{
		Tokens:          budget.Tokens,
		Capacity:        uint32(budget.Capacity), //nolint:gosec // the rules' stock, a small count.
		RefillPerSecond: budget.PerSecond,
		Spent:           budget.Spent,
	}
}

func throttled(err error, budget match.Budget) error {
	refused := connect.NewError(connect.CodeResourceExhausted, err)
	if detail, detailErr := connect.NewErrorDetail(budgetOf(budget)); detailErr == nil {
		refused.AddDetail(detail)
	}
	return refused
}

func refusal(err error) error {
	for _, known := range []struct {
		err    error
		code   connect.Code
		detail proto.Message
	}{
		{rooms.ErrNoRoom, connect.CodeNotFound, nil},
		{rooms.ErrFull, connect.CodeResourceExhausted, &matchesv1.FullRefusal{}},
		{rooms.ErrNotOwner, connect.CodePermissionDenied, nil},
		{rooms.ErrKicked, connect.CodePermissionDenied, nil},
		{rooms.ErrSelf, connect.CodeInvalidArgument, nil},
		{rules.ErrNotOffered, connect.CodeInvalidArgument, nil},
		{rooms.ErrNoBoard, connect.CodeInvalidArgument, nil},
		{match.ErrBots, connect.CodeInvalidArgument, nil},
		{match.ErrFewNations, connect.CodeFailedPrecondition, nil},
		{match.ErrUnseated, connect.CodeFailedPrecondition, nil},
		{match.ErrThrottled, connect.CodeResourceExhausted, nil},
		{match.ErrNoGround, connect.CodeInvalidArgument, nil},
		{match.ErrOffBoard, connect.CodeInvalidArgument, nil},
		{match.ErrFlagFull, connect.CodeResourceExhausted, &matchesv1.FullRefusal{}},
		{match.ErrStarted, connect.CodeFailedPrecondition, nil},
		{match.ErrNotSeated, connect.CodePermissionDenied, nil},
		{match.ErrNotEnded, connect.CodeFailedPrecondition, nil},
		{match.ErrNotPlaying, connect.CodeFailedPrecondition, nil},
		{match.ErrHeld, connect.CodeFailedPrecondition, &matchesv1.HeldRefusal{}},
		{match.ErrOutOfReach, connect.CodeFailedPrecondition, &matchesv1.ReachRefusal{}},
		{match.ErrOut, connect.CodeFailedPrecondition, nil},
		{match.ErrNoBomb, connect.CodeFailedPrecondition, nil},
		{match.ErrNoVirus, connect.CodeFailedPrecondition, nil},
		{match.ErrFar, connect.CodeFailedPrecondition, &matchesv1.RangeRefusal{}},
		{match.ErrInfect, connect.CodeFailedPrecondition, &matchesv1.VirusRefusal{}},
		{match.ErrTogether, connect.CodeInvalidArgument, nil},
		{match.ErrNotYourTile, connect.CodeFailedPrecondition, nil},
		{match.ErrTileFull, connect.CodeFailedPrecondition, nil},
		{match.ErrNoShield, connect.CodeNotFound, nil},
		{match.ErrStockFull, connect.CodeFailedPrecondition, nil},
		{match.ErrNoRefill, connect.CodeNotFound, nil},
	} {
		if errors.Is(err, known.err) {
			refused := connect.NewError(known.code, err)
			if known.detail == nil {
				return refused
			}
			if detail, detailErr := connect.NewErrorDetail(known.detail); detailErr == nil {
				refused.AddDetail(detail)
			}
			return refused
		}
	}
	return err
}

// seatOf is the guest's seat in the snapshot: -1 for none.
func seatOf(snapshot match.Snapshot, guest string) int {
	for _, seat := range snapshot.Seats {
		if seat.Guest != "" && seat.Guest == guest {
			return seat.Index
		}
	}
	return -1
}

func stateEvent(room rooms.State, guest string) *matchesv1.MatchEvent {
	snapshot := room.Snapshot
	nations := make([]*matchesv1.Nation, len(snapshot.Nations))
	for i, nation := range snapshot.Nations {
		nations[i] = &matchesv1.Nation{
			Index:   uint32(nation.Index), //nolint:gosec // a match has a handful of nations.
			Flag:    string(nation.Flag),
			Capital: uint32(nation.Capital),
			Tiles:   uint32(nation.Tiles), //nolint:gosec // a board has fewer tiles than uint32 holds.
			Out:     nation.Out,
		}
	}
	seats := make([]*matchesv1.Seat, len(snapshot.Seats))
	for i, seat := range snapshot.Seats {
		seats[i] = &matchesv1.Seat{
			Index:   uint32(seat.Index), //nolint:gosec // a match has a handful of seats.
			Name:    seat.Name,
			Nation:  uint32(seat.Nation), //nolint:gosec // a match has a handful of nations.
			Bot:     seat.Bot,
			Guest:   seat.Guest,
			Charges: chargesOf(seat.Charges),
			Owner:   seat.Guest != "" && seat.Guest == room.Owner,
		}
	}
	owners := make([]byte, len(snapshot.Owners))
	for i, owner := range snapshot.Owners {
		owners[i] = byte(owner)
	}
	state := &matchesv1.MatchState{
		MatchId:         snapshot.Room.String(),
		Board:           snapshot.Board,
		Phase:           phaseOf(snapshot.Phase),
		CountdownEndsAt: timestamppb.New(snapshot.CountdownEnds),
		EndsAt:          timestamppb.New(snapshot.EndsAt),
		Nations:         nations,
		Seats:           seats,
		Owners:          owners,
		Version:         snapshot.Version,
		SeatCount:       uint32(snapshot.Settings.Seats),          //nolint:gosec // a match has a handful of seats.
		SeatsPerNation:  uint32(snapshot.Settings.SeatsPerNation), //nolint:gosec // a match has a handful of seats.
		MatchLength:     durationpb.New(snapshot.Settings.Length),
		BotDifficulty:   difficultyOf(snapshot.Settings.Bots),
		Stopped:         snapshot.Stopped,
		MapSize:         sizeOf(snapshot.Settings.Size),
		KnockOut:        knockOutOf(snapshot.Settings.KnockOut),
		Shields:         shieldsOf(snapshot.Shields),
		BombRadius:      snapshot.BombRadius,
		Boxes:           tilesOf(snapshot.Boxes),
		Infected:        tilesOf(snapshot.Infected),
		Loot:            lootRulesOf(snapshot.Loot),
		EnemyClickCost:  snapshot.EnemyCost,
		Owner:           room.Owner != "" && room.Owner == guest,
		Kicked:          slices.Contains(room.Kicked, guest),
		TimeLeft:        leftOf(room.Clock),
	}
	if state.Owner && snapshot.Phase == match.Countdown {
		state.Offer = offerOf(rules.TheOffer())
	}
	if seat := seatOf(snapshot, guest); seat >= 0 {
		you := uint32(seat) //nolint:gosec // a seat index is small and not negative here.
		state.You = &you
		if snapshot.Phase == match.Playing {
			state.Budget = budgetOf(match.Budget{State: snapshot.Seats[seat].Clicks})
		}
	}
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_State{State: state}}
}

func phaseOf(phase match.Phase) matchesv1.Phase {
	switch phase {
	case match.Countdown:
		return matchesv1.Phase_PHASE_COUNTDOWN
	case match.Playing:
		return matchesv1.Phase_PHASE_PLAYING
	case match.Ended:
		return matchesv1.Phase_PHASE_ENDED
	}
	return matchesv1.Phase_PHASE_UNSPECIFIED
}

func takenEvent(take match.Take) *matchesv1.MatchEvent {
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_TileTaken{TileTaken: &matchesv1.TileTaken{
		Tile:    uint32(take.Tile),
		Owner:   uint32(take.Owner),
		Seat:    uint32(take.Seat), //nolint:gosec // a match has a handful of seats.
		Version: take.Version,
		Shields: uint32(take.Shields), //nolint:gosec // a tile holds 255 at most.
		Cut:     tilesOf(take.Cut),
	}}}
}

func shieldsOf(strikes []match.Strike) []*matchesv1.TileShields {
	shields := make([]*matchesv1.TileShields, len(strikes))
	for i, strike := range strikes {
		shields[i] = &matchesv1.TileShields{
			Tile:    uint32(strike.Tile),
			Shields: uint32(strike.Shields), //nolint:gosec // a tile holds 255 at most.
		}
	}
	return shields
}

func blastEvent(blast match.Blast) *matchesv1.MatchEvent {
	cleared := make([]uint32, len(blast.Cleared))
	for i, tile := range blast.Cleared {
		cleared[i] = uint32(tile)
	}
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_BombDropped{BombDropped: &matchesv1.BombDropped{
		Tile:    uint32(blast.Tile),
		Seat:    uint32(blast.Seat), //nolint:gosec // a match has a handful of seats.
		Version: blast.Version,
		Cleared: cleared,
		Struck:  shieldsOf(blast.Struck),
		Bombs:   uint32(blast.Charges.Bombs), //nolint:gosec // a seat holds a handful.
		Cut:     tilesOf(blast.Cut),
	}}}
}

func claimEvent(claim match.Claim) *matchesv1.MatchEvent {
	tiles := make([]*matchesv1.TileTaken, len(claim.Takes))
	for i, take := range claim.Takes {
		tiles[i] = takenEvent(take).GetTileTaken()
	}
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_TilesClaimed{TilesClaimed: &matchesv1.TilesClaimed{
		Kind:     kindOf(claim.Kind),
		Seat:     uint32(claim.Seat), //nolint:gosec // a match has a handful of seats.
		Tile:     uint32(claim.Tile),
		Version:  claim.Version,
		Tiles:    tiles,
		Infected: tilesOf(claim.Infected),
		Ended:    claim.Ended,
		Charges:  chargesOf(claim.Charges),
		Cut:      tilesOf(claim.Cut),
	}}}
}

func knockedOutEvent(knockOut match.KnockOut) *matchesv1.MatchEvent {
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_KnockedOut{KnockedOut: &matchesv1.KnockedOut{
		Nation:  uint32(knockOut.Nation), //nolint:gosec // a match has a handful of nations.
		By:      uint32(knockOut.By),     //nolint:gosec // a match has a handful of nations.
		Seat:    uint32(knockOut.Seat),   //nolint:gosec // a match has a handful of seats.
		Tile:    uint32(knockOut.Capital),
		Version: knockOut.Version,
		Taken:   tilesOf(knockOut.Taken),
		Land:    knockOutOf(knockOut.Land),
		Cleared: tilesOf(knockOut.Cleared),
		Cut:     tilesOf(knockOut.Cut),
	}}}
}

func lootEvent(loot match.Loot) *matchesv1.MatchEvent {
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_BoxLooted{BoxLooted: &matchesv1.BoxLooted{
		Tile:    uint32(loot.Tile),
		Seat:    uint32(loot.Seat), //nolint:gosec // a match has a handful of seats.
		Kind:    kindOf(loot.Kind),
		Gained:  uint32(loot.Gained), //nolint:gosec // a box holds a handful.
		Charges: chargesOf(loot.Charges),
	}}}
}

func droppedEvent(dropped match.Dropped) *matchesv1.MatchEvent {
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_BoxesDropped{BoxesDropped: &matchesv1.BoxesDropped{
		Tiles: tilesOf(dropped.Tiles),
	}}}
}

func placedEvent(placement match.Placement) *matchesv1.MatchEvent {
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_ShieldPlaced{ShieldPlaced: &matchesv1.ShieldPlaced{
		Tile:    uint32(placement.Tile),
		Seat:    uint32(placement.Seat), //nolint:gosec // a match has a handful of seats.
		Version: placement.Version,
		Shields: uint32(placement.Shields), //nolint:gosec // a tile holds 255 at most.
		Charges: chargesOf(placement.Charges),
	}}}
}

func refilledEvent(refilling match.Refilling) *matchesv1.MatchEvent {
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_RefillUsed{RefillUsed: &matchesv1.RefillUsed{
		Seat:    uint32(refilling.Seat), //nolint:gosec // a match has a handful of seats.
		Charges: chargesOf(refilling.Charges),
	}}}
}

func kindOf(kind match.Kind) matchesv1.ChargeKind {
	switch kind {
	case match.Spread:
		return matchesv1.ChargeKind_CHARGE_KIND_SPREAD
	case match.Enclose:
		return matchesv1.ChargeKind_CHARGE_KIND_ENCLOSE
	case match.Virus:
		return matchesv1.ChargeKind_CHARGE_KIND_VIRUS
	case match.Bomb:
		return matchesv1.ChargeKind_CHARGE_KIND_BOMB
	case match.Shield:
		return matchesv1.ChargeKind_CHARGE_KIND_SHIELD
	case match.Refill:
		return matchesv1.ChargeKind_CHARGE_KIND_REFILL
	}
	return matchesv1.ChargeKind_CHARGE_KIND_UNSPECIFIED
}

func chargesOf(charges match.Charges) *matchesv1.Charges {
	return &matchesv1.Charges{
		Bombs:        uint32(charges.Bombs),      //nolint:gosec // a seat holds a handful.
		SpreadClicks: uint32(charges.Spreads),    //nolint:gosec // a seat holds a handful.
		Enclosures:   uint32(charges.Enclosures), //nolint:gosec // a seat holds a handful.
		Viruses:      uint32(charges.Viruses),    //nolint:gosec // a seat holds a handful.
		Shields:      uint32(charges.Shields),    //nolint:gosec // a seat holds a handful.
		Refills:      uint32(charges.Refills),    //nolint:gosec // a seat holds a handful.
	}
}

func lootRulesOf(loot rules.Loot) *matchesv1.LootRules {
	return &matchesv1.LootRules{
		BombRange:       uint32(loot.BombRange),       //nolint:gosec // the rules keep it small.
		BombRings:       uint32(loot.BombRings),       //nolint:gosec // the rules keep it small.
		SpreadRings:     uint32(loot.SpreadRings),     //nolint:gosec // the rules keep it small.
		EncloseMaxTiles: uint32(loot.EncloseMaxTiles), //nolint:gosec // the rules keep it small.
		VirusEvery:      durationpb.New(loot.VirusEvery),
		Held: chargesOf(match.Charges{
			Bombs: loot.BombsHeld, Spreads: loot.SpreadHeld, Enclosures: loot.EncloseHeld, Viruses: loot.VirusHeld,
			Shields: loot.ShieldHeld, Refills: loot.RefillHeld,
		}),
		ShieldPerTile: uint32(loot.ShieldPerTile), //nolint:gosec // the rules keep it to 255.
	}
}

func tilesOf(tiles []ground.Tile) []uint32 {
	ids := make([]uint32, len(tiles))
	for i, tile := range tiles {
		ids[i] = uint32(tile)
	}
	return ids
}

func reasonOf(reason match.EndReason) matchesv1.EndReason {
	switch reason {
	case match.TimeUp:
		return matchesv1.EndReason_END_REASON_TIME_UP
	case match.LastStanding:
		return matchesv1.EndReason_END_REASON_LAST_STANDING
	}
	return matchesv1.EndReason_END_REASON_UNSPECIFIED
}

func endedEvent(result match.Result, guest string) *matchesv1.MatchEvent {
	ranking := make([]*matchesv1.Standing, len(result.Ranking))
	for i, standing := range result.Ranking {
		ranking[i] = &matchesv1.Standing{
			Nation: uint32(standing.Index), //nolint:gosec // a match has a handful of nations.
			Tiles:  uint32(standing.Tiles), //nolint:gosec // a board has fewer tiles than uint32 holds.
			Flag:   string(standing.Flag),
		}
	}
	ended := &matchesv1.MatchEnded{
		Winner:  uint32(result.Winner), //nolint:gosec // a match has a handful of nations.
		Reason:  reasonOf(result.Reason),
		Ranking: ranking,
		Seats:   make([]*matchesv1.SeatResult, len(result.Seats)),
	}
	for i, seat := range result.Seats {
		ended.Seats[i] = &matchesv1.SeatResult{
			Seat:       uint32(seat.Index), //nolint:gosec // a match has a handful of seats.
			Name:       seat.Name,
			Nation:     uint32(seat.Nation), //nolint:gosec // a match has a handful of nations.
			Bot:        seat.Bot,
			Taken:      uint32(seat.Taken),      //nolint:gosec // a match has far fewer takes.
			NationRank: uint32(seat.NationRank), //nolint:gosec // a match has a handful of seats.
			MatchRank:  uint32(seat.MatchRank),  //nolint:gosec // a match has a handful of seats.
		}
		if seat.Guest != "" && seat.Guest == guest {
			ended.You = new(uint32(seat.Index)) //nolint:gosec // a match has a handful of seats.
		}
	}
	return &matchesv1.MatchEvent{Event: &matchesv1.MatchEvent_Ended{Ended: ended}}
}

var errNoDifficulty = errors.New("no such bot difficulty")

func difficultyOf(d rules.Difficulty) matchesv1.BotDifficulty {
	switch d {
	case rules.Easy:
		return matchesv1.BotDifficulty_BOT_DIFFICULTY_EASY
	case rules.Normal:
		return matchesv1.BotDifficulty_BOT_DIFFICULTY_NORMAL
	case rules.Hard:
		return matchesv1.BotDifficulty_BOT_DIFFICULTY_HARD
	}
	return matchesv1.BotDifficulty_BOT_DIFFICULTY_UNSPECIFIED
}

func difficultyNamed(d matchesv1.BotDifficulty) (rules.Difficulty, error) {
	switch d {
	case matchesv1.BotDifficulty_BOT_DIFFICULTY_EASY:
		return rules.Easy, nil
	case matchesv1.BotDifficulty_BOT_DIFFICULTY_NORMAL:
		return rules.Normal, nil
	case matchesv1.BotDifficulty_BOT_DIFFICULTY_HARD:
		return rules.Hard, nil
	case matchesv1.BotDifficulty_BOT_DIFFICULTY_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %s", errNoDifficulty, d)
}

func offerOf(offer rules.Offer) *matchesv1.SettingsOffer {
	wire := &matchesv1.SettingsOffer{}
	for _, length := range offer.Lengths {
		wire.MatchLengths = append(wire.MatchLengths, durationpb.New(length))
	}
	for _, plan := range offer.Plans {
		wire.SeatPlans = append(wire.SeatPlans, &matchesv1.SeatPlan{
			SeatCount:      uint32(plan.Seats),          //nolint:gosec // a match has a handful of seats.
			SeatsPerNation: uint32(plan.SeatsPerNation), //nolint:gosec // a match has a handful of seats.
		})
	}
	for _, d := range offer.Difficulties {
		wire.BotDifficulties = append(wire.BotDifficulties, difficultyOf(d))
	}
	for _, size := range offer.Sizes {
		wire.MapSizes = append(wire.MapSizes, sizeOf(size))
	}
	for _, knockOut := range offer.KnockOuts {
		wire.KnockOuts = append(wire.KnockOuts, knockOutOf(knockOut))
	}
	return wire
}

var errNoKnockOut = errors.New("no such knock-out")

func knockOutOf(knockOut rules.KnockOut) matchesv1.KnockOut {
	switch knockOut {
	case rules.Blank:
		return matchesv1.KnockOut_KNOCK_OUT_BLANK
	case rules.ToTaker:
		return matchesv1.KnockOut_KNOCK_OUT_TAKER
	}
	return matchesv1.KnockOut_KNOCK_OUT_UNSPECIFIED
}

func knockOutNamed(knockOut matchesv1.KnockOut) (rules.KnockOut, error) {
	switch knockOut {
	case matchesv1.KnockOut_KNOCK_OUT_BLANK:
		return rules.Blank, nil
	case matchesv1.KnockOut_KNOCK_OUT_TAKER:
		return rules.ToTaker, nil
	case matchesv1.KnockOut_KNOCK_OUT_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %s", errNoKnockOut, knockOut)
}

var errNoSize = errors.New("no such map size")

func sizeOf(size rules.Size) matchesv1.MapSize {
	switch size {
	case rules.Tiny:
		return matchesv1.MapSize_MAP_SIZE_TINY
	case rules.Small:
		return matchesv1.MapSize_MAP_SIZE_SMALL
	case rules.Medium:
		return matchesv1.MapSize_MAP_SIZE_MEDIUM
	case rules.Big:
		return matchesv1.MapSize_MAP_SIZE_BIG
	case rules.Huge:
		return matchesv1.MapSize_MAP_SIZE_HUGE
	}
	return matchesv1.MapSize_MAP_SIZE_UNSPECIFIED
}

func sizeNamed(size matchesv1.MapSize) (rules.Size, error) {
	switch size {
	case matchesv1.MapSize_MAP_SIZE_TINY:
		return rules.Tiny, nil
	case matchesv1.MapSize_MAP_SIZE_SMALL:
		return rules.Small, nil
	case matchesv1.MapSize_MAP_SIZE_MEDIUM:
		return rules.Medium, nil
	case matchesv1.MapSize_MAP_SIZE_BIG:
		return rules.Big, nil
	case matchesv1.MapSize_MAP_SIZE_HUGE:
		return rules.Huge, nil
	case matchesv1.MapSize_MAP_SIZE_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %s", errNoSize, size)
}
