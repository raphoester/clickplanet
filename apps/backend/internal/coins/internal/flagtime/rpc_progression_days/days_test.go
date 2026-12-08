package rpc_progression_days_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/rpc_progression_days"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type progression struct {
	asked []string
	days  uint64
	err   error
}

func (p *progression) GetDaysPlayed(
	_ context.Context, req *connect.Request[progressionv1.InternalGetDaysPlayedRequest],
) (*connect.Response[progressionv1.InternalGetDaysPlayedResponse], error) {
	p.asked = append(p.asked, req.Msg.GetAccountId())
	if p.err != nil {
		return nil, p.err
	}
	return connect.NewResponse(&progressionv1.InternalGetDaysPlayedResponse{DaysPlayed: p.days}), nil
}

var ada = wallets.AccountID{15: 2}

func TestItAsksProgressionTheDaysAnAccountPlayed(t *testing.T) {
	asked := &progression{days: 9}

	days, err := rpc_progression_days.New(asked).DaysPlayed(t.Context(), ada)
	require.NoError(t, err)

	assert.Equal(t, uint64(9), days)
	assert.Equal(t, []string{"00000000-0000-0000-0000-000000000002"}, asked.asked)
}

func TestAnAnswerNotGivenIsAnError(t *testing.T) {
	_, err := rpc_progression_days.New(&progression{err: errors.New("down")}).DaysPlayed(t.Context(), ada)

	assert.Error(t, err)
}
