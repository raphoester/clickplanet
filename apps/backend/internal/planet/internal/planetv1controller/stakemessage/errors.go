package stakemessage

import (
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

func ToConnect(err error, offMap connect.Code) error {
	switch {
	case errors.Is(err, clicks.ErrStakesOffMap):
		return connect.NewError(offMap, err)
	case errors.Is(err, stakes.ErrInvalid), errors.Is(err, clicks.ErrTileOutOfRange), errors.Is(err, clicks.ErrUnknownCountry):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, stakes.ErrOff), errors.Is(err, stakes.ErrClosed), errors.Is(err, clicks.ErrTooFewTiles):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, clicks.ErrWorldBusy):
		return connect.NewError(connect.CodeUnavailable, err)
	default:
		return err
	}
}
