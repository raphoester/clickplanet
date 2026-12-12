package movemessage

import (
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

func Window(w *planetv1.MoveWindow) moves.Window {
	if w.GetSeasonId() == "" || w.GetSeasonStartedAt().CheckValid() != nil || w.GetExpiresAt().CheckValid() != nil {
		return moves.Window{}
	}
	window := moves.Window{ResetID: w.GetResetId(), ExpiresAt: w.GetExpiresAt().AsTime(), Season: w.GetSeasonId(), StartedAt: w.GetSeasonStartedAt().AsTime()}
	if w.GetDayEndsAt().CheckValid() == nil {
		window.DayEndsAt = w.GetDayEndsAt().AsTime()
	}
	if w.GetRoundEndsAt().CheckValid() == nil {
		window.RoundEndsAt = w.GetRoundEndsAt().AsTime()
	}
	return window
}

func ms(at time.Time) int64 {
	if at.IsZero() {
		return 0
	}
	return at.UnixMilli()
}

func Encode(s moves.Status) *planetv1.MoveStatus {
	out := &planetv1.MoveStatus{
		SeasonId: s.Window.Season, ClosesAtUnixMs: ms(s.ClosesAt), ChangeableAtUnixMs: ms(s.ChangeableAt), RoundEndsAtUnixMs: ms(s.Window.RoundEndsAt),
		Tiles: uint32(s.Tiles), AllHeldFor: s.AllHeldFor, //nolint:gosec // bounded by the map.
	}
	switch s.State {
	case moves.Available:
		out.State = planetv1.MoveState_MOVE_STATE_AVAILABLE
	case moves.Used:
		out.State = planetv1.MoveState_MOVE_STATE_USED
	case moves.Empty:
		out.State = planetv1.MoveState_MOVE_STATE_EMPTY
	case moves.Paused:
		out.State = planetv1.MoveState_MOVE_STATE_PAUSED
	}
	if s.Offer != "" {
		out.Offer = &planetv1.MoveOffer{CountryId: s.Offer, Tiles: out.GetTiles()}
	}
	return out
}
