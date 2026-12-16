package ban_history

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrInvalidAccount = errors.New("the account id is invalid")

type AccountID uuid.UUID

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrInvalidAccount, value)
	}
	return AccountID(id), nil
}

func (a AccountID) String() string { return uuid.UUID(a).String() }
