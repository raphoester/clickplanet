package set_presence_flags_handler_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/set_presence_flags_handler"
)

type roster struct {
	calls []map[players.AccountID]string
}

func (r *roster) SetFlags(next map[players.AccountID]string) {
	r.calls = append(r.calls, next)
}

func TestOnlyWholeAssignmentsOfTemporaryFlagsReachTheRoster(t *testing.T) {
	const one, two = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f", "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e60"
	player, err := players.AccountIDOf(one)
	require.NoError(t, err)
	r := &roster{}
	h := set_presence_flags_handler.SetPresenceFlagsHandler{Roster: r}
	apply := func(flags map[string]string) error {
		_, err := h.SetPresenceFlags(t.Context(), connect.NewRequest(&playerv1.SetPresenceFlagsRequest{Flags: flags}))
		return err //nolint:wrapcheck // the test checks the handler's own error.
	}
	require.NoError(t, apply(map[string]string{one: "void"}))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(apply(map[string]string{one: "void", two: "fr"})))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(apply(map[string]string{"": "void"})))
	require.Equal(t, []map[players.AccountID]string{{player: "void"}}, r.calls)
	require.NoError(t, apply(nil))
	require.Len(t, r.calls, 2)
	require.Empty(t, r.calls[1])
}
