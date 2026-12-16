package minigamesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/join_practice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/leave_practice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/report_match_stats_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_flag_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_loop_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/watch_match_handler"
)

type MinigameService struct {
	join_practice_handler.JoinPracticeHandler
	leave_practice_handler.LeavePracticeHandler
	send_inputs_handler.SendInputsHandler
	send_loop_inputs_handler.SendLoopInputsHandler
	send_flag_inputs_handler.SendFlagInputsHandler
	report_match_stats_handler.ReportMatchStatsHandler
	listen_for_events_handler.ListenForEventsHandler
	watch_match_handler.WatchMatchHandler
}

var _ minigamesv1connect.MinigameServiceHandler = MinigameService{}
