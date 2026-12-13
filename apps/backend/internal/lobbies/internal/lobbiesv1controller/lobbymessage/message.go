// Package lobbymessage writes the lobbies' snapshots and facts as lobbies.v1 messages, and their errors as Connect codes.
package lobbymessage

import (
	"errors"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

func Lobby(s lobby.Snapshot) *lobbiesv1.Lobby {
	players := make([]*lobbiesv1.Player, 0, len(s.Players))
	for _, player := range s.Players {
		players = append(players, &lobbiesv1.Player{
			AccountId: player.Account.String(), CountryId: string(player.Country), Bet: Bet(player.Bet),
			Ready: player.Ready, Short: player.Short,
		})
	}
	message := &lobbiesv1.Lobby{
		LobbyId: s.ID.String(), Version: s.Version, OrganiserAccountId: s.Organiser.String(), Board: s.Board,
		ProvinceId: s.Province, CentreTileId: uint32(s.Centre), TeamSize: s.TeamSize, Phase: Phase(s.Phase),
		Players: players, OpenedAtUnixMs: s.OpenedAt.UnixMilli(),
	}
	if s.StartsAt != nil {
		startsAt := s.StartsAt.UnixMilli()
		message.StartsAtUnixMs = &startsAt
	}
	return message
}

func Bet(bet lobby.Bet) *lobbiesv1.Bet {
	return &lobbiesv1.Bet{EpicentreTileId: uint32(bet.Epicentre), Count: bet.Count}
}

func Phase(phase lobby.Phase) lobbiesv1.Phase {
	switch phase {
	case lobby.PhaseOpen:
		return lobbiesv1.Phase_PHASE_OPEN
	case lobby.PhaseLocking:
		return lobbiesv1.Phase_PHASE_LOCKING
	case lobby.PhaseReopening:
		return lobbiesv1.Phase_PHASE_REOPENING
	case lobby.PhaseLocked:
		return lobbiesv1.Phase_PHASE_LOCKED
	case lobby.PhasePlaying:
		return lobbiesv1.Phase_PHASE_PLAYING
	case lobby.PhaseSettling:
		return lobbiesv1.Phase_PHASE_SETTLING
	case lobby.PhaseFinished:
		return lobbiesv1.Phase_PHASE_FINISHED
	case lobby.PhaseCancelling:
		return lobbiesv1.Phase_PHASE_CANCELLING
	case lobby.PhaseCancelled:
		return lobbiesv1.Phase_PHASE_CANCELLED
	}
	return lobbiesv1.Phase_PHASE_UNSPECIFIED
}

func CancelReason(reason lobby.CancelReason) lobbiesv1.CancelReason {
	switch reason {
	case lobby.OrganiserLeft:
		return lobbiesv1.CancelReason_CANCEL_REASON_ORGANISER_LEFT
	case lobby.MatchLost:
		return lobbiesv1.CancelReason_CANCEL_REASON_MATCH_LOST
	case lobby.PlanetRefused:
		return lobbiesv1.CancelReason_CANCEL_REASON_PLANET_REFUSED
	case lobby.OperatorCalled:
		return lobbiesv1.CancelReason_CANCEL_REASON_OPERATOR
	case lobby.SwitchedOff:
		return lobbiesv1.CancelReason_CANCEL_REASON_SWITCHED_OFF
	case lobby.NotCancelled:
	}
	return lobbiesv1.CancelReason_CANCEL_REASON_UNSPECIFIED
}

func LeaveReason(reason lobby.LeaveReason) lobbiesv1.LeaveReason {
	switch reason {
	case lobby.LeftByChoice:
		return lobbiesv1.LeaveReason_LEAVE_REASON_CHOSE
	case lobby.AllegianceChanged:
		return lobbiesv1.LeaveReason_LEAVE_REASON_ALLEGIANCE_CHANGED
	}
	return lobbiesv1.LeaveReason_LEAVE_REASON_UNSPECIFIED
}

func StopReason(reason lobby.StopReason) lobbiesv1.StopReason {
	switch reason {
	case lobby.StoppedAllegiance:
		return lobbiesv1.StopReason_STOP_REASON_ALLEGIANCE_CHANGED
	case lobby.StoppedMapBusy:
		return lobbiesv1.StopReason_STOP_REASON_MAP_BUSY
	}
	return lobbiesv1.StopReason_STOP_REASON_UNSPECIFIED
}

func Gifts(gifts []lobby.Gift) []*lobbiesv1.Gift {
	out := make([]*lobbiesv1.Gift, 0, len(gifts))
	for _, gift := range gifts {
		out = append(out, &lobbiesv1.Gift{FromAccountId: gift.From.String(), ToAccountId: gift.To.String(), Tiles: gift.Tiles})
	}
	return out
}

func Heartbeat() *lobbiesv1.LobbyEvent {
	return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Heartbeat{Heartbeat: &lobbiesv1.Heartbeat{}}}
}

//nolint:cyclop,funlen // one case per fact.
func Event(fact lobby.Fact) *lobbiesv1.LobbyEvent {
	switch f := fact.(type) {
	case lobby.Opened:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Opened{Opened: &lobbiesv1.LobbyOpened{Lobby: Lobby(f.Lobby)}}}
	case lobby.Joined:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Joined{Joined: &lobbiesv1.PlayerJoined{
			LobbyId: f.Lobby.String(), Version: f.Version, AccountId: f.Account.String(), CountryId: string(f.Country),
		}}}
	case lobby.Left:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Left{Left: &lobbiesv1.PlayerLeft{
			LobbyId: f.Lobby.String(), Version: f.Version, AccountId: f.Account.String(), Reason: LeaveReason(f.Reason),
		}}}
	case lobby.Kicked:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Kicked{Kicked: &lobbiesv1.PlayerKicked{
			LobbyId: f.Lobby.String(), Version: f.Version, AccountId: f.Account.String(),
		}}}
	case lobby.BetChanged:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_BetChanged{BetChanged: &lobbiesv1.BetChanged{
			LobbyId: f.Lobby.String(), Version: f.Version, AccountId: f.Account.String(), Bet: Bet(f.Bet),
		}}}
	case lobby.ReadyMarked:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_ReadyMarked{ReadyMarked: &lobbiesv1.ReadyMarked{
			LobbyId: f.Lobby.String(), Version: f.Version, AccountId: f.Account.String(),
		}}}
	case lobby.ReadyCleared:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_ReadyCleared{ReadyCleared: &lobbiesv1.ReadyCleared{
			LobbyId: f.Lobby.String(), Version: f.Version,
		}}}
	case lobby.LockingStarted:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Locking{Locking: &lobbiesv1.LobbyLocking{
			LobbyId: f.Lobby.String(), Version: f.Version,
		}}}
	case lobby.LockingDone:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Locked{Locked: &lobbiesv1.LobbyLocked{
			LobbyId: f.Lobby.String(), Version: f.Version, StartsAtUnixMs: f.StartsAt.UnixMilli(),
		}}}
	case lobby.BetShort:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_ShortBet{ShortBet: &lobbiesv1.BetShort{
			LobbyId: f.Lobby.String(), Version: f.Version, AccountId: f.Account.String(), Count: f.Count, Held: f.Held,
		}}}
	case lobby.LockingStopped:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_LockingStopped{LockingStopped: &lobbiesv1.LockingStopped{
			LobbyId: f.Lobby.String(), Version: f.Version, Reason: StopReason(f.Reason),
		}}}
	case lobby.Reopened:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Reopened{Reopened: &lobbiesv1.LobbyReopened{
			LobbyId: f.Lobby.String(), Version: f.Version,
		}}}
	case lobby.Settling:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Settling{Settling: &lobbiesv1.BattleSettling{
			LobbyId: f.Lobby.String(), Version: f.Version, Ranking: countries(f.Ranking),
		}}}
	case lobby.Cancelling:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Cancelling{Cancelling: &lobbiesv1.BattleCancelling{
			LobbyId: f.Lobby.String(), Version: f.Version, Reason: CancelReason(f.Reason),
		}}}
	case lobby.MatchStarted:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_MatchStarted{MatchStarted: &lobbiesv1.MatchStarted{
			LobbyId: f.Lobby.String(), Version: f.Version, MatchId: f.Lobby.String(),
		}}}
	case lobby.BattleFinished:
		outcomes := make([]*lobbiesv1.Outcome, 0, len(f.Outcomes))
		for _, outcome := range f.Outcomes {
			outcomes = append(outcomes, &lobbiesv1.Outcome{AccountId: outcome.Account.String(), Won: outcome.Won, Lost: outcome.Lost})
		}
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Finished{Finished: &lobbiesv1.BattleFinished{
			LobbyId: f.Lobby.String(), Version: f.Version, Ranking: countries(f.Ranking), Outcomes: outcomes, Gifts: Gifts(f.Gifts),
		}}}
	case lobby.BattleCancelled:
		return &lobbiesv1.LobbyEvent{Event: &lobbiesv1.LobbyEvent_Cancelled{Cancelled: &lobbiesv1.BattleCancelled{
			LobbyId: f.Lobby.String(), Version: f.Version, Reason: CancelReason(f.Reason),
		}}}
	}
	return nil
}

func countries(ranking []lobby.Country) []string {
	out := make([]string, 0, len(ranking))
	for _, country := range ranking {
		out = append(out, string(country))
	}
	return out
}

// ToConnect answers a lobby's refusal with its Connect code; any other error goes to the error net.
func ToConnect(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, lobby.ErrInvalidID), errors.Is(err, lobby.ErrInvalidBet), errors.Is(err, lobby.ErrTeamSize):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, lobby.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, lobby.ErrNotOrganiser), errors.Is(err, lobby.ErrKicked):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, lobby.ErrDailyLimit), errors.Is(err, lobby.ErrCountryFull),
		errors.Is(err, lobby.ErrTooManyCountries):
		return connect.NewError(connect.CodeResourceExhausted, err)
	case errors.Is(err, lobby.ErrNotOpen), errors.Is(err, lobby.ErrNotSeated), errors.Is(err, lobby.ErrOrganiserStays),
		errors.Is(err, lobby.ErrNoFlag), errors.Is(err, lobby.ErrTooFewCountries), errors.Is(err, lobby.ErrUnevenTeams),
		errors.Is(err, lobby.ErrNotReady), errors.Is(err, lobby.ErrSettling), errors.Is(err, lobby.ErrOver),
		errors.Is(err, lobby.ErrBusy), errors.Is(err, lobby.ErrLevel), errors.Is(err, lobby.ErrRegion):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return err
}
