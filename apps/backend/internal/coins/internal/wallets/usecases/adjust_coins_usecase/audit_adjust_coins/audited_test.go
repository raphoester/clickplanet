package audit_adjust_coins_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase/audit_adjust_coins"
)

type stub struct {
	out adjust_coins_usecase.Out
	err error
}

func (s stub) Execute(context.Context, adjust_coins_usecase.In) (adjust_coins_usecase.Out, error) {
	return s.out, s.err
}

var in = adjust_coins_usecase.In{
	Account: wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11")), Direction: adjust_coins_usecase.Grant,
	Coins: 50, By: wallets.Operator{Client: "Claude"}, Reason: "a bug",
}

func TestEveryChangeIsLoggedAtWarn(t *testing.T) {
	var logged bytes.Buffer
	audited := audit_adjust_coins.New(stub{out: adjust_coins_usecase.Out{After: 50}}, slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{})))

	_, err := audited.Execute(t.Context(), in)
	require.NoError(t, err)

	assert.Contains(t, logged.String(), "level=WARN msg=\"admin coins\"")
	assert.Contains(t, logged.String(), "coins=50")
	assert.Contains(t, logged.String(), "client=Claude")
	assert.Contains(t, logged.String(), "after=50")
}

func TestARefusalIsLoggedWithItsError(t *testing.T) {
	var logged bytes.Buffer
	audited := audit_adjust_coins.New(stub{err: errors.New("no")}, slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{})))

	_, err := audited.Execute(t.Context(), in)
	require.Error(t, err)

	assert.Contains(t, logged.String(), "msg=\"admin coins refused\"")
	assert.Contains(t, logged.String(), "error=no")
}
