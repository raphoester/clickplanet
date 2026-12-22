package planetv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/archive_ledger_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/control_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/control_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/find_players_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_replay_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_reverts_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_territories_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/grant_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/release_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/revert_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/save_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/switch_board_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/top_players_handler"
)

type AdminService struct {
	get_world_void_handler.GetWorldVoidHandler
	control_world_void_handler.ControlWorldVoidHandler
	get_void_rehearsal_handler.GetVoidRehearsalHandler
	control_void_rehearsal_handler.ControlVoidRehearsalHandler
	find_players_handler.FindPlayersHandler
	top_players_handler.TopPlayersHandler
	revert_player_handler.RevertPlayerHandler
	get_reverts_handler.GetRevertsHandler
	grant_charges_handler.GrantChargesHandler
	release_allegiance_handler.ReleaseAllegianceHandler
	get_replay_handler.GetReplayHandler
	get_ledger_handler.GetLedgerHandler
	get_territories_handler.GetTerritoriesHandler
	get_rules_handler.GetRulesHandler
	save_rule_set_handler.SaveRuleSetHandler
	switch_board_handler.SwitchBoardHandler
	archive_ledger_handler.ArchiveLedgerHandler
}

var _ planetv1connect.AdminServiceHandler = AdminService{}
