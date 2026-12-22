package planetv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/call_rally_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/click_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/drop_bomb_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_budget_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_charge_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_fortresses_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_held_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_holdings_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_landmass_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_loss_recap_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_map_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_mines_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rallies_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tile_holder_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_traps_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_void_front_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/keep_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lay_mine_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lay_trap_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/map_density_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/place_shield_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/pledge_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/strike_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/use_refill_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/use_virus_handler"
)

type ClickService struct {
	get_void_front_handler.GetVoidFrontHandler
	strike_void_handler.StrikeVoidHandler
	click_handler.ClickHandler
	get_budget_handler.GetBudgetHandler
	map_density_handler.MapDensityHandler
	get_map_handler.GetMapHandler
	get_holdings_handler.GetHoldingsHandler
	listen_for_events_handler.ListenForEventsHandler
	drop_bomb_handler.DropBombHandler
	get_charges_handler.GetChargesHandler
	get_charge_rules_handler.GetChargeRulesHandler
	use_refill_handler.UseRefillHandler
	place_shield_handler.PlaceShieldHandler
	use_virus_handler.UseVirusHandler
	lay_mine_handler.LayMineHandler
	get_mines_handler.GetMinesHandler
	lay_trap_handler.LayTrapHandler
	get_traps_handler.GetTrapsHandler
	call_rally_handler.CallRallyHandler
	get_rallies_handler.GetRalliesHandler
	get_fortresses_handler.GetFortressesHandler
	get_tile_holder_handler.GetTileHolderHandler
	get_landmass_handler.GetLandmassHandler
	get_province_handler.GetProvinceHandler
	get_recent_map_history_handler.GetRecentMapHistoryHandler
	get_loss_recap_handler.GetLossRecapHandler
	get_allegiance_handler.GetAllegianceHandler
	pledge_allegiance_handler.PledgeAllegianceHandler
	keep_tiles_handler.KeepTilesHandler
	get_held_tiles_handler.GetHeldTilesHandler
}

var _ planetv1connect.ClickServiceHandler = ClickService{}
