package clashmessage

import (
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

func Clash(s clash.Snapshot) *clashesv1.Clash {
	players := make([]*clashesv1.Player, 0, len(s.Players))
	for _, player := range s.Players {
		players = append(players, &clashesv1.Player{
			AccountId: player.Account.String(), CountryId: string(player.Country), Level: player.Level, Bet: Bet(player.Bet),
			Ready: player.Ready, Short: player.Short, StakeTileIds: TileIDs(player.Stake),
		})
	}
	message := &clashesv1.Clash{
		ClashId: s.ID.String(), Version: s.Version, OrganiserAccountId: s.Organiser.String(), Board: s.Board,
		ProvinceId: s.Province, CentreTileId: uint32(s.Centre), TeamSize: s.TeamSize, Game: Game(s.Game), Phase: Phase(s.Phase),
		Players: players, OpenedAtUnixMs: s.OpenedAt.UnixMilli(), KickedAccountIds: accountIDs(s.Kicked),
		Test: s.Kind == clash.KindTest,
	}
	if s.FixedBuyIn {
		message.BuyIn = proto.Uint32(s.OpeningBet)
	}
	if s.StartsAt != nil {
		startsAt := s.StartsAt.UnixMilli()
		message.StartsAtUnixMs = &startsAt
	}
	return message
}

func accountIDs(accounts []clash.AccountID) []string {
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.String())
	}
	return ids
}

func TileIDs(tiles []clash.TileID) []uint32 {
	ids := make([]uint32, 0, len(tiles))
	for _, tile := range tiles {
		ids = append(ids, uint32(tile))
	}
	return ids
}

func Bet(bet clash.Bet) *clashesv1.Bet {
	return &clashesv1.Bet{EpicentreTileId: uint32(bet.Epicentre), Count: bet.Count}
}

func Phase(phase clash.Phase) clashesv1.Phase {
	switch phase {
	case clash.PhaseOpen:
		return clashesv1.Phase_PHASE_OPEN
	case clash.PhaseLocking:
		return clashesv1.Phase_PHASE_LOCKING
	case clash.PhaseReopening:
		return clashesv1.Phase_PHASE_REOPENING
	case clash.PhaseLocked:
		return clashesv1.Phase_PHASE_LOCKED
	case clash.PhasePlaying:
		return clashesv1.Phase_PHASE_PLAYING
	case clash.PhaseSettling:
		return clashesv1.Phase_PHASE_SETTLING
	case clash.PhaseFinished:
		return clashesv1.Phase_PHASE_FINISHED
	case clash.PhaseCancelling:
		return clashesv1.Phase_PHASE_CANCELLING
	case clash.PhaseCancelled:
		return clashesv1.Phase_PHASE_CANCELLED
	}
	return clashesv1.Phase_PHASE_UNSPECIFIED
}

func Game(game clash.Game) minigamesv1.Game {
	switch game {
	case clash.GamePlane:
		return minigamesv1.Game_GAME_PLANE
	case clash.GameLoop:
		return minigamesv1.Game_GAME_LOOP
	case clash.GameFlag:
		return minigamesv1.Game_GAME_FLAG
	}
	return minigamesv1.Game_GAME_UNSPECIFIED
}

func GameOf(game minigamesv1.Game) clash.Game {
	switch game {
	case minigamesv1.Game_GAME_PLANE:
		return clash.GamePlane
	case minigamesv1.Game_GAME_LOOP:
		return clash.GameLoop
	case minigamesv1.Game_GAME_FLAG:
		return clash.GameFlag
	case minigamesv1.Game_GAME_UNSPECIFIED:
	}
	return ""
}

func Games(games []clash.Game) []minigamesv1.Game {
	out := make([]minigamesv1.Game, 0, len(games))
	for _, game := range games {
		out = append(out, Game(game))
	}
	return out
}

func GamesOf(games []minigamesv1.Game) []clash.Game {
	out := make([]clash.Game, 0, len(games))
	for _, game := range games {
		out = append(out, GameOf(game))
	}
	return out
}

func CancelReason(reason clash.CancelReason) clashesv1.CancelReason {
	switch reason {
	case clash.OrganiserLeft:
		return clashesv1.CancelReason_CANCEL_REASON_ORGANISER_LEFT
	case clash.MatchLost:
		return clashesv1.CancelReason_CANCEL_REASON_MATCH_LOST
	case clash.PlanetRefused:
		return clashesv1.CancelReason_CANCEL_REASON_PLANET_REFUSED
	case clash.OperatorCalled:
		return clashesv1.CancelReason_CANCEL_REASON_OPERATOR
	case clash.SwitchedOff:
		return clashesv1.CancelReason_CANCEL_REASON_SWITCHED_OFF
	case clash.NotCancelled:
	}
	return clashesv1.CancelReason_CANCEL_REASON_UNSPECIFIED
}

func LeaveReason(reason clash.LeaveReason) clashesv1.LeaveReason {
	switch reason {
	case clash.LeftByChoice:
		return clashesv1.LeaveReason_LEAVE_REASON_CHOSE
	case clash.AllegianceChanged:
		return clashesv1.LeaveReason_LEAVE_REASON_ALLEGIANCE_CHANGED
	}
	return clashesv1.LeaveReason_LEAVE_REASON_UNSPECIFIED
}

func StopReason(reason clash.StopReason) clashesv1.StopReason {
	switch reason {
	case clash.StoppedAllegiance:
		return clashesv1.StopReason_STOP_REASON_ALLEGIANCE_CHANGED
	case clash.StoppedMapBusy:
		return clashesv1.StopReason_STOP_REASON_MAP_BUSY
	}
	return clashesv1.StopReason_STOP_REASON_UNSPECIFIED
}

func Gifts(gifts []clash.Gift) []*clashesv1.Gift {
	out := make([]*clashesv1.Gift, 0, len(gifts))
	for _, gift := range gifts {
		out = append(out, &clashesv1.Gift{FromAccountId: gift.From.String(), ToAccountId: gift.To.String(), Tiles: gift.Tiles})
	}
	return out
}

func Heartbeat() *clashesv1.ClashEvent {
	return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Heartbeat{Heartbeat: &clashesv1.Heartbeat{}}}
}

//nolint:cyclop,funlen // one case per fact.
func Event(fact clash.Fact) *clashesv1.ClashEvent {
	switch f := fact.(type) {
	case clash.Opened:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Opened{Opened: &clashesv1.NewClash{Clash: Clash(f.Clash)}}}
	case clash.Joined:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Joined{Joined: &clashesv1.PlayerJoined{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(), CountryId: string(f.Country),
			Level: f.Level,
		}}}
	case clash.Left:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Left{Left: &clashesv1.PlayerLeft{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(), Reason: LeaveReason(f.Reason),
		}}}
	case clash.Kicked:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Kicked{Kicked: &clashesv1.PlayerKicked{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(),
		}}}
	case clash.BetChanged:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_BetChanged{BetChanged: &clashesv1.BetChanged{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(), Bet: Bet(f.Bet),
			StakeTileIds: TileIDs(f.Stake), Short: f.Short,
		}}}
	case clash.Changed:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Changed{Changed: &clashesv1.ClashChanged{
			ClashId: f.Clash.String(), Version: f.Version, Game: Game(f.Game), TeamSize: f.TeamSize,
			WasGame: Game(f.WasGame), WasTeamSize: f.WasTeamSize,
		}}}
	case clash.ReadyMarked:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_ReadyMarked{ReadyMarked: &clashesv1.ReadyMarked{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(),
		}}}
	case clash.ReadyCleared:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_ReadyCleared{ReadyCleared: &clashesv1.ReadyCleared{
			ClashId: f.Clash.String(), Version: f.Version,
		}}}
	case clash.LockingStarted:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Locking{Locking: &clashesv1.ClashLocking{
			ClashId: f.Clash.String(), Version: f.Version,
		}}}
	case clash.LockingDone:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Locked{Locked: &clashesv1.ClashLocked{
			ClashId: f.Clash.String(), Version: f.Version, StartsAtUnixMs: f.StartsAt.UnixMilli(), Stakes: stakes(f.Stakes),
		}}}
	case clash.BetShort:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_ShortBet{ShortBet: &clashesv1.BetShort{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(), Count: f.Count, Held: f.Held,
			StakeTileIds: TileIDs(f.Stake),
		}}}
	case clash.LockingStopped:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_LockingStopped{LockingStopped: &clashesv1.LockingStopped{
			ClashId: f.Clash.String(), Version: f.Version, Reason: StopReason(f.Reason),
		}}}
	case clash.Reopened:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Reopened{Reopened: &clashesv1.ClashReopened{
			ClashId: f.Clash.String(), Version: f.Version,
		}}}
	case clash.Settling:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Settling{Settling: &clashesv1.ClashSettling{
			ClashId: f.Clash.String(), Version: f.Version, Ranking: countries(f.Ranking),
		}}}
	case clash.Cancelling:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Cancelling{Cancelling: &clashesv1.ClashCancelling{
			ClashId: f.Clash.String(), Version: f.Version, Reason: CancelReason(f.Reason),
		}}}
	case clash.MatchStarted:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_MatchStarted{MatchStarted: &clashesv1.MatchStarted{
			ClashId: f.Clash.String(), Version: f.Version, MatchId: f.Clash.String(),
		}}}
	case clash.Finished:
		outcomes := make([]*clashesv1.Outcome, 0, len(f.Outcomes))
		for _, outcome := range f.Outcomes {
			outcomes = append(outcomes, &clashesv1.Outcome{AccountId: outcome.Account.String(), Won: outcome.Won, Lost: outcome.Lost})
		}
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Finished{Finished: &clashesv1.ClashFinished{
			ClashId: f.Clash.String(), Version: f.Version, Ranking: countries(f.Ranking), Outcomes: outcomes, Gifts: Gifts(f.Gifts),
		}}}
	case clash.Cancelled:
		return &clashesv1.ClashEvent{Event: &clashesv1.ClashEvent_Cancelled{Cancelled: &clashesv1.ClashCancelled{
			ClashId: f.Clash.String(), Version: f.Version, Reason: CancelReason(f.Reason),
		}}}
	}
	return nil
}

func countries(ranking []clash.Country) []string {
	out := make([]string, 0, len(ranking))
	for _, country := range ranking {
		out = append(out, string(country))
	}
	return out
}

func ToConnect(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, clash.ErrInvalidID), errors.Is(err, clash.ErrInvalidBet), errors.Is(err, clash.ErrTeamSize),
		errors.Is(err, clash.ErrGameRefused):
		return Refused(connect.CodeInvalidArgument, err, reasonOf(err))
	case errors.Is(err, clash.ErrNotFound):
		return Refused(connect.CodeNotFound, err, reasonOf(err))
	case errors.Is(err, clash.ErrNotOrganiser), errors.Is(err, clash.ErrKicked), errors.Is(err, clash.ErrSameNetwork):
		return Refused(connect.CodePermissionDenied, err, reasonOf(err))
	case errors.Is(err, clash.ErrDailyLimit), errors.Is(err, clash.ErrCountryFull),
		errors.Is(err, clash.ErrTooManyCountries):
		return Refused(connect.CodeResourceExhausted, err, reasonOf(err))
	case errors.Is(err, clash.ErrNotOpen), errors.Is(err, clash.ErrNotSeated), errors.Is(err, clash.ErrOrganiserStays),
		errors.Is(err, clash.ErrNoFlag), errors.Is(err, clash.ErrTooFewCountries), errors.Is(err, clash.ErrUnevenTeams),
		errors.Is(err, clash.ErrNotReady), errors.Is(err, clash.ErrShortBet), errors.Is(err, clash.ErrSettling), errors.Is(err, clash.ErrOver), errors.Is(err, clash.ErrNotOver),
		errors.Is(err, clash.ErrBusy), errors.Is(err, clash.ErrLevel), errors.Is(err, clash.ErrRegion), errors.Is(err, clash.ErrFixedBuyIn):
		return Refused(connect.CodeFailedPrecondition, err, reasonOf(err))
	}
	return err
}

func Refused(code connect.Code, err error, reason clashesv1.ClashRefusalReason) *connect.Error {
	refused := connect.NewError(code, err)
	if reason == clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_UNSPECIFIED {
		return refused
	}
	if detail, detailErr := connect.NewErrorDetail(&clashesv1.ClashRefusal{Reason: reason}); detailErr == nil {
		refused.AddDetail(detail)
	}
	return refused
}

func reasonOf(err error) clashesv1.ClashRefusalReason {
	switch {
	case errors.Is(err, clash.ErrDailyLimit):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_DAILY_LIMIT
	case errors.Is(err, clash.ErrCountryFull), errors.Is(err, clash.ErrTooManyCountries):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_FULL
	case errors.Is(err, clash.ErrKicked):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_KICKED
	case errors.Is(err, clash.ErrNotOpen), errors.Is(err, clash.ErrOver):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NOT_OPEN
	case errors.Is(err, clash.ErrLevel), errors.Is(err, clash.ErrRegion):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_MAY_NOT_ORGANISE
	case errors.Is(err, clash.ErrNoFlag):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NO_FLAG
	case errors.Is(err, clash.ErrBusy):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_BUSY
	case errors.Is(err, clash.ErrOtherBoard):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_MAP_CHANGED
	case errors.Is(err, clash.ErrShortBet):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_SHORT_BET
	case errors.Is(err, clash.ErrNotReady):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NOT_READY
	case errors.Is(err, clash.ErrUnevenTeams), errors.Is(err, clash.ErrTooFewCountries):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_TEAMS_NOT_FULL
	case errors.Is(err, clash.ErrGameRefused):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_GAME_NOT_OFFERED
	case errors.Is(err, clash.ErrSeatsTaken):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_SEATS_TAKEN
	case errors.Is(err, clash.ErrSameNetwork):
		return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_SAME_NETWORK
	}
	return clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_UNSPECIFIED
}

func stakes(of []clash.Stake) []*clashesv1.Stake {
	messages := make([]*clashesv1.Stake, 0, len(of))
	for _, stake := range of {
		messages = append(messages, &clashesv1.Stake{AccountId: stake.Account.String(), TileIds: TileIDs(stake.Tiles)})
	}
	return messages
}
