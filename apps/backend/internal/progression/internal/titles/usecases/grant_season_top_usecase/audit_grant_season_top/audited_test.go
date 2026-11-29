package audit_grant_season_top_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase/audit_grant_season_top"
)

var ada = accounts.AccountID{15: 1}

type stubExecutor struct {
	granted grant_season_top_usecase.Granted
	err     error
}

func (s stubExecutor) Execute(context.Context, grant_season_top_usecase.In) (grant_season_top_usecase.Granted, error) {
	return s.granted, s.err
}

func run(t *testing.T, inner stubExecutor, in grant_season_top_usecase.In) (string, error) {
	t.Helper()

	var logs bytes.Buffer
	_, err := audit_grant_season_top.New(inner, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context(), in)
	return logs.String(), err
}

func TestEveryGrantIsLoggedWithTheTitleAndWhetherItWasGiven(t *testing.T) {
	top, err := titles.SeasonTopOf(1, 2)
	require.NoError(t, err)
	inner := stubExecutor{granted: grant_season_top_usecase.Granted{Title: titles.StandingAlone(top), Granted: true}}

	logs, err := run(t, inner, grant_season_top_usecase.In{Season: 1, Place: 2, Account: ada, DryRun: true})

	require.NoError(t, err)
	assert.Contains(t, logs, `level=WARN msg="admin season top grant" account_id=`+ada.String()+
		` season=1 place=2 dry_run=true title=season_1_top_2 granted=true`)
}

func TestARefusalIsLoggedWithWhatWasAsked(t *testing.T) {
	cause := errors.New("postgres is down")

	logs, err := run(t, stubExecutor{err: cause}, grant_season_top_usecase.In{Season: 1, Place: 1, Account: ada})

	require.ErrorIs(t, err, cause)
	assert.Contains(t, logs, `level=WARN msg="admin season top grant failed" account_id=`+ada.String()+
		` season=1 place=1 dry_run=false error="postgres is down"`)
}
