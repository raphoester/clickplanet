package catalog

import (
	"errors"
	"fmt"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
)

var ErrNameTaken = errors.New("another flag has this name")

// Names is every name a player reads for a flag, the game's own and the ones opened since, open or closed: two flags
// never share one, whatever its case. A removed flag's name is free for a new flag. Beside them, the names approved
// submissions hold for the flags they will open, when the claim reads them.
type Names struct {
	taken map[string]FlagID
	// Held for an approved submission's flag, and no flag's yet.
	reserved *cpcolls.Set[string]
}

// NamesOf is the names of the flags, and those reserved for approved submissions: a claim of a name (a flag opened by
// hand, renamed or back, a submission approved) reads both. A submission's own opening reads the flags' alone, so the
// first of two approvals of one name to be paid for opens.
func NamesOf(flags []Flag, reserved ...Name) Names {
	builtIn := cpflags.BuiltIn()
	taken := make(map[string]FlagID, len(builtIn)+len(flags))
	for _, flag := range builtIn {
		taken[strings.ToLower(flag.Name)] = ""
	}
	for _, flag := range flags {
		if flag.state != Removed {
			taken[strings.ToLower(flag.name.String())] = flag.id
		}
	}
	held := cpcolls.NewSetWithCapacity[string](len(reserved))
	for _, name := range reserved {
		held.Add(strings.ToLower(name.String()))
	}
	return Names{taken: taken, reserved: held}
}

// Free refuses a name another flag has, or an approved submission holds. A flag's own name is free to it: none, for a
// flag still to open.
func (n Names) Free(name Name, flag FlagID) error {
	key := strings.ToLower(name.String())
	holder, taken := n.taken[key]
	switch {
	case taken && (holder == "" || holder != flag):
		return fmt.Errorf("%w: %q", ErrNameTaken, name)
	case !taken && n.reserved.Contains(key):
		return fmt.Errorf("%w: %q, held for an approved submission's flag", ErrNameTaken, name)
	}
	return nil
}
