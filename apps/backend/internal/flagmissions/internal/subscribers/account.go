package subscribers

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
)

// A flag's fact counts without an account: a moderator's write, a fortify.
func AccountOrNone(value string) flagmissions.AccountID {
	account, err := flagmissions.AccountIDOf(value)
	if err != nil {
		return flagmissions.AccountID{}
	}
	return account
}
