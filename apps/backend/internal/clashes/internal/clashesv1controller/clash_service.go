package clashesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/change_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/create_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_clash_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_my_allowance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_my_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/join_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/kick_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/leave_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/list_current_clashes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/list_my_ended_clashes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/lock_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/mark_ready_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/mark_result_seen_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/set_bet_handler"
)

type ClashService struct {
	get_clash_rules_handler.GetClashRulesHandler
	list_current_clashes_handler.ListCurrentClashesHandler
	get_my_clash_handler.GetMyClashHandler
	list_my_ended_clashes_handler.ListMyEndedClashesHandler
	mark_result_seen_handler.MarkResultSeenHandler
	get_my_allowance_handler.GetMyAllowanceHandler
	create_clash_handler.CreateClashHandler
	join_clash_handler.JoinClashHandler
	leave_clash_handler.LeaveClashHandler
	set_bet_handler.SetBetHandler
	mark_ready_handler.MarkReadyHandler
	kick_player_handler.KickPlayerHandler
	lock_clash_handler.LockClashHandler
	change_clash_handler.ChangeClashHandler
	listen_for_events_handler.ListenForEventsHandler
}

var _ clashesv1connect.ClashServiceHandler = ClashService{}
