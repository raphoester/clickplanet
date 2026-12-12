package moves

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var (
	ErrNoOffer     = errors.New("no offer to move the tiles to this flag waits")
	ErrUnavailable = errors.New("the move is unavailable")
	ErrNoAccount   = errors.New("only an account is offered a move")
)

type AccountID = cpsession.AccountID

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrNoAccount, value)
	}
	return AccountID(id), nil
}
