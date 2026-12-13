package lockmessage

import (
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
)

func ToConnect(err error, offMap connect.Code) error {
	switch {
	case errors.Is(err, clicks.ErrLocksOffMap):
		return connect.NewError(offMap, err)
	case errors.Is(err, locks.ErrInvalid), errors.Is(err, clicks.ErrTileOutOfRange), errors.Is(err, clicks.ErrUnknownCountry),
		errors.Is(err, clicks.ErrNotInLocks), errors.Is(err, clicks.ErrTransferTwice):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, clicks.ErrNotHeld), errors.Is(err, clicks.ErrLockedAgain), errors.Is(err, clicks.ErrLockHeld),
		errors.Is(err, clicks.ErrOtherBoard), errors.Is(err, locks.ErrFreed), errors.Is(err, locks.ErrOtherHolder),
		errors.Is(err, locks.ErrUnknown):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, clicks.ErrWorldBusy):
		return connect.NewError(connect.CodeUnavailable, err)
	default:
		return err
	}
}
