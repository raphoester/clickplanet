package audit_save_rates_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates/usecases/save_rates_usecase/audit_save_rates"
)

type stub struct{ err error }

func (s stub) Execute(context.Context, *coinsv1.Rules) error { return s.err }

func TestEverySaveIsLoggedAtWarnWithTheRates(t *testing.T) {
	var logged bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{}))

	require.NoError(t, audit_save_rates.New(stub{}, logger).Execute(t.Context(), rates.Seeded()))
	require.Error(t, audit_save_rates.New(stub{err: errors.New("no")}, logger).Execute(t.Context(), rates.Seeded()))

	assert.Contains(t, logged.String(), "level=WARN msg=\"admin coin rates saved\"")
	assert.Contains(t, logged.String(), "catchBoxes")
	assert.Contains(t, logged.String(), "msg=\"admin coin rates refused\"")
}
