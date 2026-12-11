package log_grants_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/log_grants"
)

type stubGrants struct {
	err error
}

func (s stubGrants) Grant(context.Context, flagmissions.Grant) error { return s.err }

var grant = flagmissions.Grant{
	Mission: flagmissions.MissionID{15: 7}, Flag: "fr", Points: 6, At: time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC),
}

func logged(inner stubGrants) (*log_grants.Logged, *bytes.Buffer) {
	var out bytes.Buffer
	return log_grants.New(inner, slog.New(slog.NewTextHandler(&out, nil))), &out
}

func TestARefusalForGoodIsLoggedAndPassedOn(t *testing.T) {
	refused := fmt.Errorf("%w: no country", flagmissions.ErrRefused)
	grants, out := logged(stubGrants{err: refused})

	require.ErrorIs(t, grants.Grant(t.Context(), grant), refused)

	assert.Contains(t, out.String(), "level=ERROR")
	assert.Contains(t, out.String(), grant.Mission.String())
}

func TestAnAnswerOrNoAnswerIsNotLoggedHere(t *testing.T) {
	answered, out := logged(stubGrants{})
	require.NoError(t, answered.Grant(t.Context(), grant))
	assert.Empty(t, out.String())

	down := errors.New("scoring is down")
	unanswered, out := logged(stubGrants{err: down})
	require.ErrorIs(t, unanswered.Grant(t.Context(), grant), down)
	assert.Empty(t, out.String(), "the subscriber's log tells it")
}
