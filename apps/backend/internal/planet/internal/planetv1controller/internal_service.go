package planetv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/admit_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/apply_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/close_arena_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_account_takes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_of_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_country_sizes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_flag_playable_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_freeze_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_held_tiles_of_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_totals_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_map_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_move_offer_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_play_days_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_ground_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_holders_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rule_set_names_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_shared_scope_takes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_territories_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/internal_fill_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/internal_grant_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lock_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/move_arena_end_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/move_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/open_arena_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/play_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/read_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/refuse_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/reset_map_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/transfer_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/unlock_tiles_handler"
)

type InternalService struct {
	read_occupation_handler.ReadOccupationHandler
	apply_occupation_handler.ApplyOccupationHandler
	get_move_offer_handler.GetMoveOfferHandler
	move_tiles_handler.MoveTilesHandler
	play_rule_set_handler.PlayRuleSetHandler
	reset_map_handler.ResetMapHandler
	open_arena_handler.OpenArenaHandler
	close_arena_handler.CloseArenaHandler
	move_arena_end_handler.MoveArenaEndHandler
	get_ledger_handler.GetLedgerHandler
	get_ledger_totals_handler.GetLedgerTotalsHandler
	get_map_history_handler.GetMapHistoryHandler
	get_account_takes_handler.GetAccountTakesHandler
	get_play_days_handler.GetPlayDaysHandler
	get_territories_handler.GetTerritoriesHandler
	get_country_sizes_handler.GetCountrySizesHandler
	get_allegiance_of_handler.GetAllegianceOfHandler
	get_flag_playable_handler.GetFlagPlayableHandler
	get_rule_set_names_handler.GetRuleSetNamesHandler
	get_rule_set_handler.GetRuleSetHandler
	internal_grant_charges_handler.GrantChargesHandler
	internal_fill_charges_handler.FillChargesHandler
	get_freeze_handler.GetFreezeHandler
	get_tiles_handler.GetTilesHandler
	get_shared_scope_takes_handler.GetSharedScopeTakesHandler
	refuse_caller_handler.RefuseCallerHandler
	admit_caller_handler.AdmitCallerHandler
	get_province_ground_handler.GetProvinceGroundHandler
	lock_tiles_handler.LockTilesHandler
	unlock_tiles_handler.UnlockTilesHandler
	transfer_tiles_handler.TransferTilesHandler
	get_province_holders_handler.GetProvinceHoldersHandler
	get_held_tiles_of_handler.GetHeldTilesOfHandler
}

var _ planetv1connect.InternalServiceHandler = InternalService{}
