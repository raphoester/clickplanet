package audit_save_rules_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/usecases/save_rules_usecase/audit_save_rules"
)

type stubUseCase struct{ err error }

func (s stubUseCase) Execute(context.Context, *lobbiesv1.Rules) error { return s.err }

var in = &lobbiesv1.Rules{OrganiserLevel: 12, MostBet: 1000}

func TestASaveIsLoggedWithTheNumbersItKept(t *testing.T) {
	var logs bytes.Buffer

	require.NoError(t, audit_save_rules.New(stubUseCase{}, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context(), in))

	assert.Contains(t, logs.String(), `level=WARN msg="admin lobbies rules saved" rules=`)
	assert.Contains(t, logs.String(), `organiserLevel`)
}

func TestARefusedSaveIsLoggedToo(t *testing.T) {
	var logs bytes.Buffer
	refused := fmt.Errorf("%w: no", lobby.ErrInvalidRules)

	err := audit_save_rules.New(stubUseCase{err: refused}, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context(), in)

	require.ErrorIs(t, err, lobby.ErrInvalidRules)
	assert.Contains(t, logs.String(), `level=WARN msg="admin lobbies rules refused" rules=`)
	assert.Contains(t, logs.String(), `error="these rules cannot play: no"`)
}
