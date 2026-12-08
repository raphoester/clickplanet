package gamemasterv1controller_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_replay_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_turn_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
)

type noSnapshot struct{ asked chan replays.Part }

func (n noSnapshot) Snapshot(_ context.Context, part replays.Part) (replays.Snapshot, error) {
	n.asked <- part
	return replays.Snapshot{}, replays.ErrNotBuilt
}

func TestGetSeasonReplayIsServedByItsOwnHandlerAndTheRestByConnect(t *testing.T) {
	asked := noSnapshot{asked: make(chan replays.Part, 1)}
	mux := http.NewServeMux()
	mux.Handle(gamemasterv1controller.NewGamemasterServiceHandler(gamemasterv1controller.GamemasterService{
		GetTurnHandler:         get_turn_handler.New(battle{}),
		GetSeasonReplayHandler: get_season_replay_handler.New(asked, slog.New(slog.DiscardHandler)),
	}))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client := gamemasterv1connect.NewGamemasterServiceClient(server.Client(), server.URL, connect.WithHTTPGet())

	_, err := client.GetSeasonReplay(t.Context(), connect.NewRequest(&gamemasterv1.GetSeasonReplayRequest{Season: 3}))
	turn, turnErr := client.GetTurn(t.Context(), connect.NewRequest(&gamemasterv1.GetTurnRequest{}))

	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	assert.Equal(t, replays.Part{Season: 3}, <-asked.asked)
	require.NoError(t, turnErr)
	assert.Equal(t, gamemasterv1.EntryKind_ENTRY_KIND_BATTLE, turn.Msg.GetTurn().GetKind())
}
