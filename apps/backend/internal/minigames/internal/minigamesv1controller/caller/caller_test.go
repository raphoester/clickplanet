package caller_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

func TestASignedInAccountIsThePilot(t *testing.T) {
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), account))

	pilot, err := caller.PilotOf(ctx)

	require.NoError(t, err)
	assert.Equal(t, account, pilot.String())
}

func TestAGuestIsRefused(t *testing.T) {
	_, err := caller.PilotOf(cpctx.AddAccountToContext(t.Context(), account))

	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	assert.ErrorIs(t, err, caller.ErrGuest)
}

func TestNoAccountIsUnauthenticated(t *testing.T) {
	_, err := caller.PilotOf(t.Context())

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
