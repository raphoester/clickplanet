package audit_ask_revert_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase/audit_ask_revert"
)

type stubUseCase struct {
	revert reverts.Revert
	err    error
}

func (s stubUseCase) Execute(context.Context, ask_revert_usecase.In) (reverts.Revert, error) {
	return s.revert, s.err
}

var by = reverts.OperatorOf(reverts.AccountID{0: 1}, "Claude")

func TestAnAskIsLoggedWithWhoAskedIt(t *testing.T) {
	var logs bytes.Buffer
	asked := reverts.Asked(reverts.ID{0: 2}, ledger.Caller{Scope: "9.9.9.9"}, true, by, time.Now())

	revert, err := audit_ask_revert.New(stubUseCase{revert: asked}, slog.New(slog.NewTextHandler(&logs, nil))).
		Execute(t.Context(), ask_revert_usecase.In{Scope: "9.9.9.9", DryRun: true, By: by})
	require.NoError(t, err)

	assert.Equal(t, asked, revert)
	assert.Contains(t, logs.String(), `level=WARN msg="admin player revert asked" asked=9.9.9.9 askedAccount="" dryRun=true `+
		`operator=01000000-0000-0000-0000-000000000000 client=Claude revert=02000000-0000-0000-0000-000000000000 scope=9.9.9.9 account=""`)
}

func TestARefusedAskIsLoggedWithWhy(t *testing.T) {
	var logs bytes.Buffer
	cause := errors.New("not an address or a scope")

	_, err := audit_ask_revert.New(stubUseCase{err: cause}, slog.New(slog.NewTextHandler(&logs, nil))).
		Execute(t.Context(), ask_revert_usecase.In{Scope: "bot", By: by})

	require.ErrorIs(t, err, cause)
	assert.Contains(t, logs.String(), `msg="admin player revert refused" asked=bot`)
	assert.Contains(t, logs.String(), `error="not an address or a scope"`)
}
