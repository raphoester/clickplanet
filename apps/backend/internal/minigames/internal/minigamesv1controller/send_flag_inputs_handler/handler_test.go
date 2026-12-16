package send_flag_inputs_handler_test

import (
	"context"
	"math"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flagmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_flag_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type sent struct {
	match    minigame.MatchID
	pilot    minigame.AccountID
	commands []flags.Command
}

func (s *sent) Send(id minigame.MatchID, account minigame.AccountID, commands []flags.Command) error {
	s.match, s.pilot, s.commands = id, account, commands
	return nil
}

func TestThePilotsSessionAndHeadingsReachTheFlagMatch(t *testing.T) {
	id, pilot := minigame.NewMatchID(), minigame.AccountID{15: 1}
	ctx := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), pilot.String()))
	got := &sent{}
	handler := send_flag_inputs_handler.New(got)

	_, err := handler.SendFlagInputs(ctx, connect.NewRequest(&minigamesv1.SendFlagInputsRequest{
		MatchId: id.String(), Commands: []*minigamesv1.LoopCommand{
			{Seq: 5, Want: -1.25},
			{Seq: 6, Want: 0.125, Activate: minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_GUST},
			{Seq: 7, Activate: minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_SHIELD},
			{Seq: 8, Activate: minigamesv1.FlagPickupKind_FLAG_PICKUP_KIND_FIRE},
		},
	}))

	require.NoError(t, err)
	assert.Equal(t, id, got.match)
	assert.Equal(t, pilot, got.pilot)
	assert.Equal(t, []flags.Command{
		{Seq: 5, Want: -1.25},
		{Seq: 6, Want: 0.125, Activate: flags.GustPickup},
		{Seq: 7, Activate: flags.ShieldPickup},
		{Seq: 8, Activate: flags.FirePickup},
	}, got.commands)
}

func TestFlagInputsRequireASignedInPilotAndAValidBatch(t *testing.T) {
	handler := send_flag_inputs_handler.New(flagmatches.New(nil, nil, flags.DefaultRules(), cptime.SystemClock{}))
	guest := cpctx.AddAccountToContext(t.Context(), minigame.AccountID{15: 1}.String())
	pilot := cpctx.AddLinkedToContext(guest)
	id := minigame.NewMatchID().String()
	send := func(ctx context.Context, match string, commands ...*minigamesv1.LoopCommand) connect.Code {
		_, err := handler.SendFlagInputs(ctx, connect.NewRequest(&minigamesv1.SendFlagInputsRequest{
			MatchId: match, Commands: commands,
		}))
		return connect.CodeOf(err)
	}

	assert.Equal(t, connect.CodeUnauthenticated, send(t.Context(), id))
	assert.Equal(t, connect.CodePermissionDenied, send(guest, id))
	assert.Equal(t, connect.CodeInvalidArgument, send(pilot, "bad match"))
	assert.Equal(t, connect.CodeInvalidArgument, send(pilot, id, &minigamesv1.LoopCommand{Want: math.Inf(1)}))
	assert.Equal(t, connect.CodeInvalidArgument, send(pilot, id, &minigamesv1.LoopCommand{Activate: 4}))
	assert.Equal(t, connect.CodeInvalidArgument, send(pilot, id, &minigamesv1.LoopCommand{Activate: -1}))
	assert.Equal(t, connect.CodeInvalidArgument, send(pilot, id, make([]*minigamesv1.LoopCommand, flagmatches.MaxCommands+1)...))
	assert.Equal(t, connect.CodeNotFound, send(pilot, id, &minigamesv1.LoopCommand{Seq: 1, Want: 2}))
}
