package planet

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/allegiance_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/allegiance_streams"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/audit_release"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/log_allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/postgres_allegiance_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances/rpc_player_roster"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/postgres_archive_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/s3_archive_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/archive_ledger_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/archive_ledger_usecase/log_archive_ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/order_archive_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/order_archive_usecase/log_order_archive"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/arena_streams"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/postgres_arena_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/close_arena_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/close_arena_usecase/log_close_arena"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/finish_arena_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/finish_arena_usecase/log_finish_arena"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/move_arena_end_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/move_arena_end_usecase/log_move_arena_end"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/open_arena_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/open_arena_usecase/log_open_arena"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog/postgres_catalog_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/inmemory_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/postgres_charge_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/drop_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/drop_bomb_usecase/prom_drop_bomb"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/drop_bomb_usecase/refusal_drop_bomb"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/fill_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/forget_charges_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/get_charges_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/grant_charges_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/grant_charges_usecase/audit_grant_charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/place_shield_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/place_shield_usecase/refusal_place_shield"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/use_refill_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/postgres_tile_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/allegiance_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/enclose_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/enclose_click/prom_enclose"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/occupation_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/prom_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/reach_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/refusal_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/spread_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/throttle_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/try_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/get_budget_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/get_map_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/map_density_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/record_occupation_strikes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/tell_occupation_days_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/usecases/switch_board_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/usecases/switch_board_usecase/log_switch_board"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/fish"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/anonymize_takes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/find_players_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/relay_forgotten_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/relay_forgotten_usecase/log_relay_forgotten"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/relay_ledger_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/relay_ledger_usecase/log_relay_ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/replay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/top_players_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/world_replay"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/postgres_lock_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/lock_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/lock_tiles_usecase/log_lock_tiles"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/transfer_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/transfer_tiles_usecase/log_transfer_tiles"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/unlock_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/unlock_tiles_usecase/log_unlock_tiles"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/mines"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/mines/usecases/detonate_mines_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/mines/usecases/detonate_mines_usecase/log_detonate_mines"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/mines/usecases/lay_mine_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/move_streams"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/postgres_move_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/apply_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/apply_move_usecase/log_apply_move"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/keep_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/move_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/offer_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/placements"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/placements/postgres_placement_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/placements/usecases/return_placements_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/placements/usecases/return_placements_usecase/log_return_placements"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/placements/uuid_id_provider"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/admit_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/archive_ledger_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/call_rally_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/click_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/close_arena_handler"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/apply_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/drop_bomb_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/find_players_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/forgetting"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_account_takes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_account_takes_handler/account_takes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_handler/allegiance_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_of_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_budget_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_charge_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_country_sizes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_flag_playable_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_fortresses_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_fortresses_handler/fortresses_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_freeze_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_held_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_held_tiles_of_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_holdings_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_holdings_handler/holdings_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_landmass_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_landmass_handler/landmass_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_landmass_handler/landmass_query/inmemory_tile_holders"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_handler/changes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_totals_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_ledger_totals_handler/totals_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_loss_recap_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_loss_recap_handler/loss_recap_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_map_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_map_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_map_history_handler/history_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_mines_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_mines_handler/mines_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_move_offer_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_play_days_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_play_days_handler/play_days_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_ground_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_ground_handler/province_ground_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_handler/province_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_holders_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rallies_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rallies_handler/rallies_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler/recent_history_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler/recent_history_query/log_build"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_replay_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_reverts_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_reverts_handler/reverts_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rule_set_handler/rule_set_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rule_set_names_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rule_set_names_handler/rule_set_names_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_rules_handler/rule_sets_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_shared_scope_takes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_shared_scope_takes_handler/shared_scope_takes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_territories_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_territories_handler/territories_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tile_holder_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tile_holder_handler/holder_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tiles_handler/tiles_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_traps_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_traps_handler/traps_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/read_occupation_handler"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/grant_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/internal_fill_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/internal_grant_charges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/keep_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lay_mine_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lay_trap_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/lock_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/map_density_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/move_arena_end_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/move_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/open_arena_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/place_shield_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/play_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/pledge_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/refuse_caller_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/release_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/reset_map_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/revert_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/save_rule_set_handler"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/switch_board_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/top_players_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/transfer_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/unlock_tiles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/use_refill_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/use_virus_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies/log_discount"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies/postgres_rally_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies/rally_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies/rally_streams"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies/usecases/call_rally_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rallies/uuid_rally_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals/log_refusals"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals/postgres_refusal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets/postgres_reset_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets/usecases/reset_map_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets/usecases/reset_map_usecase/log_reset_map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/postgres_revert_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase/audit_ask_revert"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/blank_reverts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/blank_reverts_usecase/log_blank_reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/forget_reverts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/revert_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/run_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/run_revert_usecase/audit_run_revert"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/uuid_revert_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules/parts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/seeds"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/subscribers/flag_closed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/subscribers/flag_held_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/subscribers/flag_opened_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/traps"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/traps/log_snare"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/traps/usecases/lay_trap_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/viruses"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/viruses/usecases/spread_viruses_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/viruses/usecases/spread_viruses_usecase/log_spread_viruses"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/viruses/usecases/use_virus_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/viruses/uuid_virus_ids"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipblock"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	moduleName = "planet"

	ledgerRelayInterval = time.Second
	virusesInterval     = time.Second
	minesInterval       = time.Second
	arenaFinishInterval = time.Second
	factsRelayInterval  = 100 * time.Millisecond
	archiveInterval     = time.Minute
	archivePause        = 50 * time.Millisecond
	revertInterval      = time.Second
	moveInterval        = time.Second
	revertBlankInterval = 10 * time.Minute

	// How long the wallet knows the id of a grant made at once and not for good: a caller that names its grants by what
	// lives minutes (a box's token) calls again within them, or never.
	briefGrantsKept = 10 * time.Minute
)

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			clock := cptime.SystemClock{}
			internal, baseURL, err := props.Internal.Dial()
			if err != nil {
				return fmt.Errorf("connect the planet to player presence: %w", err)
			}

			// Every board this process carries, each one's ground built when first needed: the map in play's at the boot.
			registry := embedded_board.BuiltIn(mapdata.Carries(), props.Logger)
			if err := registry.Load(); err != nil {
				return fmt.Errorf("failed to read the boards: %w", err)
			}
			biomass, err := fish.Embedded()
			if err != nil {
				return fmt.Errorf("failed to read the fish biomass: %w", err)
			}

			db := cppg.New(config.Database)
			if err := db.ConnectCtx(ctx); err != nil {
				return fmt.Errorf("failed to connect the planet to postgres: %w", err)
			}
			if err := db.Migrate(ctx, migrations.FS); err != nil {
				_ = db.Close()
				return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
			}

			streams := cpredis.New(config.Redis, props.Metrics)
			if err := streams.ConnectCtx(ctx); err != nil {
				_ = db.Close()
				return fmt.Errorf("failed to connect the planet to redis: %w", err)
			}
			closeStores := func() {
				_ = streams.Close()
				_ = db.Close()
			}

			moveStore := postgres_move_store.New(db)
			lockStore := postgres_lock_store.New(db)
			if err := lockStore.AwaitTransfers(ctx); err != nil {
				closeStores()
				return fmt.Errorf("failed to wait for transfers before loading the world: %w", err)
			}
			arenaStore := postgres_arena_store.New(db)
			playing, err := arenaStore.Playing(ctx)
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to read the arena open: %w", err)
			}
			// The boot refuses a map whose era plays a board this process does not carry, and the tile map's Load a map
			// whose rows name another board: ids of another board would land on other ground.
			eraStore := postgres_era_store.New(db)
			kept, err := eraStore.Boards(ctx)
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to read the boards planet keeps: %w", err)
			}
			boards, err := eras.BoardsOf(kept, registry.Carried()...)
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to match the boards this process carries: %w", err)
			}
			stage, err := eras.Playing(ctx, eraStore, boards, playing.Played())
			if err != nil {
				closeStores()
				return fmt.Errorf("refused to play the map: %w", err)
			}
			grounds := eras.NewGrounds(boards, registry.Ground)
			// The ground of the board the map in play plays, which the tile map swaps with its stage: every rule reads it.
			played := clicks.NewPlayed()
			inForce := cprules.NewInForce[*planetv1.Rules](clock)
			chargeRules := cprules.Reader(inForce, charges.Part)
			chargeStore := postgres_charge_store.New(db)
			hands := charges.NewCharges(chargeStore, chargeRules)
			placementStore := postgres_placement_store.New(db)
			escrow := placements.NewEscrow(db, hands, placementStore, uuid_id_provider.Provider{}, clock)
			// Before any request, and a failure only waits for the next boot: a row this boot made is a shield not flushed yet.
			_, _ = log_return_placements.New(return_placements_usecase.New(placementStore, escrow), props.Logger).Execute(ctx)

			capitalPlay := clicks.NewCapitalPlay(played.Capitals, cprules.Reader(inForce, clicks.CapitalsPart))
			tileStore := postgres_tile_store.New(db)
			tilesStorage := inmemory_tile_storage.New(grounds, played, capitalPlay, config.TilesStorage, tileStore,
				db, escrow, clock, props.Logger)
			tilesStorage.RecordOccupationStrikes = record_occupation_strikes_usecase.New(tileStore, cpoutbox.New(db)).Execute
			tilesStorage.RecordOccupationDays = tell_occupation_days_usecase.New(cpoutbox.New(db)).Execute
			tilesStorage.ObserveWorldLock = promauto.With(props.Metrics).NewHistogram(prometheus.HistogramOpts{
				Name:    "planet_transfer_world_lock_seconds",
				Help:    "Time a tile transfer holds the world exclusively, including failed attempts.",
				Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2},
			}).Observe
			if err := tilesStorage.Load(ctx, stage); err != nil {
				closeStores()
				return fmt.Errorf("failed to load the tile map: %w", err)
			}

			ledgerStore := postgres_ledger_store.New(db)
			takings := inmemory_ledger_storage.New(config.LedgerStorage, ledgerStore, props.Logger)
			if err := takings.Load(ctx); err != nil {
				closeStores()
				return fmt.Errorf("failed to load the ledger: %w", err)
			}

			ruleParts := parts.All()
			ruleSets := cprules.NewPostgresStore(db, ruleParts)
			play := cprules.NewPlayUseCase(ruleSets, cprules.NewPostgresChoices(db), stagedRules{tilesStorage, inForce}, nil)
			playRules := cprules.NewLoggedPlay(play, props.Logger,
				cprules.PlayLog{Taken: "rules in force", Failed: "failed to play the rules"})
			if _, _, err := playRules.Execute(ctx); err != nil {
				closeStores()
				return fmt.Errorf("failed to play the rules postgres keeps: %w", err)
			}
			resetStore := postgres_reset_store.New(db)
			lockDesk := locks.Desk{Mutex: &sync.Mutex{}, Store: lockStore, Clock: clock}
			throttle := cprules.Reader(inForce, clicks.ThrottlePart)
			freeze := cprules.Reader(inForce, clicks.FreezePart)
			tilesStorage.OccupationFrozen = freeze
			lock := cprules.Reader(inForce, allegiances.LockPart)

			inPlay := arenas.NewInPlay(clock)
			inPlay.Resume(playing)
			freezing := func() clicks.Freeze { return freeze() || inPlay.Freeze() }
			movesLocked := func() bool { return bool(lock()) || bool(freezing()) }
			reach := clicks.NewReach(cprules.Reader(inForce, clicks.ReachPart), played, played, tilesStorage)
			flagCatalog := catalog.NewCatalog(postgres_catalog_store.New(db), func() bool { return bool(lock()) })
			setups := arenas.NewSetups(ruleSets, seeds.NewCatalog(flagCatalog), grounds)

			grantStore := postgres_grant_store.New(db)
			board := notices.New()
			tilesStorage.TrapCost = func() int { return chargeRules().Trap.Clicks }
			tilesStorage.OccupationTrap = func(trap clicks.TrapSnapshot, lost int) {
				board.PublishTrapSprung(notices.TrapSprung{Tile: trap.Tile, Flag: trap.Flag, Clicks: float64(lost)})
			}

			deletions, err := cpredis.Subscribe(ctx, streams, "planet-ledger-forgotten",
				log_subscriber.New(player_forgotten_subscriber.New(
					anonymize_takes_usecase.New(takings, ledgerStore, tilesStorage)), props.Logger))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the ledger to player.v1.PlayerForgotten: %w", err)
			}

			relay := relay_ledger_usecase.NewRunner(ledgerRelayInterval, log_relay_ledger.New(
				relay_ledger_usecase.New(takings, ledgerStore,
					relay_ledger_usecase.OnGrounds{Grounds: grounds}, streams), props.Logger))
			relayForgotten := relay_forgotten_usecase.NewRunner(ledgerRelayInterval, log_relay_forgotten.New(
				relay_forgotten_usecase.New(ledgerStore, streams), props.Logger))

			refusalBook := refusals.NewBook(postgres_refusal_store.New(db), clock)
			refusing := log_refusals.New(refusalBook, props.Logger)

			moveTeller := move_streams.New(board)
			prompts := offer_move_usecase.New(moveStore, moveTeller)
			flagsOpened, err := cpredis.Subscribe(ctx, streams, "planet-flags-opened",
				log_subscriber.New(flag_opened_subscriber.New(flagCatalog, prompts.Opened), props.Logger))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the catalog to flags.v1.FlagOpened: %w", err)
			}
			// Its players and its land stay as they are: no click, pledge or charge plays for the flag from now.
			flagsClosed, err := cpredis.Subscribe(ctx, streams, "planet-flags-closed",
				log_subscriber.New(flag_closed_subscriber.New(flagCatalog), props.Logger))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the catalog to flags.v1.FlagClosed: %w", err)
			}

			flagsHeld, err := cpredis.Subscribe(ctx, streams, "planet-flags-held", log_subscriber.New(
				flag_held_subscriber.New(prompts), props.Logger,
			))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the moves to flags.v1.FlagHeld: %w", err)
			}

			told := facts.NewLog(clock)

			adminBatch := config.TilesStorage.SubscriberBuffer / 4
			if adminBatch <= 0 {
				adminBatch = 256
			}
			pace := clicks.Pacing{Batch: adminBatch, Pause: 50 * time.Millisecond}
			world := world_replay.NewPostgresReplay(db, eraStore, carriesOf{registry: registry})
			revertStore := postgres_revert_store.New(db)
			reverting := run_revert_usecase.NewRunner(revertInterval, audit_run_revert.New(run_revert_usecase.New(revertStore, tilesStorage,
				revert_player_usecase.New(takings, world_replay.NewToNow(world, clock), tilesStorage, pace), clock), props.Logger))
			blanking := blank_reverts_usecase.NewRunner(revertBlankInterval, log_blank_reverts.New(
				blank_reverts_usecase.New(revertStore, config.Ledger.Kept(), clock), props.Logger))
			moving := apply_move_usecase.NewRunner(moveInterval, log_apply_move.New(
				apply_move_usecase.New(moveStore, tilesStorage, takings, movesLocked, clock), props.Logger))
			revertsForgotten, err := cpredis.Subscribe(ctx, streams, "planet-reverts-forgotten",
				log_subscriber.New(player_forgotten_subscriber.New(forget_reverts_usecase.New(revertStore)), props.Logger))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the reverts to player.v1.PlayerForgotten: %w", err)
			}

			chargesForgotten, err := cpredis.Subscribe(ctx, streams, "planet-charges-forgotten",
				log_subscriber.New(player_forgotten_subscriber.New(forget_charges_usecase.New(chargeStore)), props.Logger))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the charges to player.v1.PlayerForgotten: %w", err)
			}

			recent := recent_history_query.NewPostgresQuery(db, tilesStorage, eraStore, clock)
			_ = log_build.New(recent.Restore, props.Logger)(ctx)
			recentRunner := recent_history_query.Runner{Next: log_build.New(recent.Next, props.Logger)}

			// Not closers: closers run before the runners' last flush, and the relays' last send. A revert the stop
			// interrupts keeps its end in postgres, so the next boot runs it again.
			props.Runners.Add(cppg.CloseAfter(db, props.Logger, tilesStorage, takings, reverting, blanking, moving, recentRunner,
				cpredis.CloseAfter(streams, props.Logger, deletions, revertsForgotten, chargesForgotten, relay, relayForgotten,
					flagsOpened, flagsClosed, flagsHeld,
					facts.NewRelay(told, streams, factsRelayInterval), cpoutbox.NewRelay("planet-outbox", db, streams, props.Logger))))
			props.Runners.Add(ledger.NewRetention(config.Ledger, takings, clock))
			archiveStore := postgres_archive_store.New(db)
			var orderArchive order_archive_usecase.Executor = order_archive_usecase.Off{}
			if config.LedgerArchive.Enabled {
				files, err := cps3.New(config.LedgerArchive.bucket(), clock, http.DefaultClient)
				if err != nil {
					closeStores()
					return fmt.Errorf("failed to build the bucket of the ledger's archive: %w", err)
				}
				orderArchive = order_archive_usecase.New(resetStore, archiveStore, clock)
				props.Runners.Add(archive_ledger_usecase.NewRunner(archiveInterval, log_archive_ledger.New(
					archive_ledger_usecase.New(archiveStore, s3_archive_bucket.New(files), archivePause), props.Logger)))
			}

			limiter := cpratelimit.NewRuled("click-limiter",
				func() cpratelimit.Policy { return throttle().Policy(inForce.Since()) }, config.RateLimiter.SweepInterval, clock)
			props.Runners.Add(limiter)
			buckets := clicks.NewBuckets(throttle, clock)
			snare := log_snare.New(traps.NewSnare(limiter, buckets, chargeRules, board), props.Logger)

			pricer := clicks.NewToll(cprules.Reader(inForce, clicks.TollPart), tilesStorage)

			allegianceStore := postgres_allegiance_store.New(db)
			roster := rpc_player_roster.New(playerv1connect.NewInternalServiceClient(internal, baseURL), tilesStorage.TemporaryFlags, props.Logger)
			props.Runners.Add(roster)
			tilesStorage.SupportRestored = roster.Changed
			changes := allegiance_facts.New(told)
			tilesStorage.SupportChanged = func(account, flag, previous string) {
				changes.Temporary(account, flag, previous)
				roster.Changed()
			}
			pledges := allegiances.Tellers{changes, allegiance_streams.New(board)}
			book := allegiances.NewBook(allegianceStore, flagCatalog, lock, tilesStorage, clock, pledges).
				WithOccupation(tilesStorage, allegiance_streams.New(board))
			flags := log_allegiances.New(book, props.Logger)

			writer := ledger.NewRecording(tilesStorage,
				clicks.NewClaiming(tilesStorage, func() int { return chargeRules().Shield.PerTile }, snare), takings, clock)

			bombing := charges.NewBombing(chargeRules, played, biomass)

			rallyStore := postgres_rally_store.New(db)
			muster := rallies.NewMuster(chargeRules, played, uuid_rally_ids.Provider{}, clock)
			discount := log_discount.New(rallies.NewDiscount(rallyStore, played, chargeRules, clock), props.Logger)

			var clickUseCase click_usecase.IUseCase = click_usecase.New(played, writer, flagCatalog)
			occupationPlay := occupation_click.New(clickUseCase, tilesStorage, flagCatalog)
			occupationPlay.Snare = snare
			clickUseCase = occupationPlay
			spread := occupation_click.Prepare(tilesStorage, writer, func() int { return chargeRules().Spread.Rings })
			clickUseCase = spread_click.New(clickUseCase, hands, reach, spread, board)

			clickUseCase = enclose_click.New(clickUseCase, hands,
				charges.NewTerrain(played, tilesStorage.Visible()),
				enclose_click.NewAnnexer(prom_enclose.New(writer, props.Metrics), hands),
				chargeRules)

			clickUseCase = prom_click.New(clickUseCase, props.Metrics)

			clickUseCase = throttle_click.New(clickUseCase, limiter, pricer, discount, buckets)

			// Outside the throttle, so a click out of the flag's reach in an arena spends nothing.
			clickUseCase = reach_click.New(clickUseCase, reach)

			// A covered tile has its own intent and debit, under the map lock.
			clickUseCase = occupation_click.Guard{Next: clickUseCase, Board: tilesStorage}

			// Outside the throttle, so a click refused for its flag spends nothing.
			clickUseCase = allegiance_click.New(clickUseCase, flags)

			// Outside the throttle: a refused click must not spend a token, or the client shows a 429.
			clickUseCase = refusal_click.New(clickUseCase, refusing, props.Metrics)

			clickUseCase = try_click.New(clickUseCase, tilesStorage, played, throttle, told)

			forgettings := forgetting.NewPostgresQuery(db)
			erasures := world_replay.NewErasures(world, forgettings, clock)

			getTerritories := get_territories_handler.New(
				territories_query.NewMemoryQuery(tilesStorage, tilesStorage, tilesStorage, played), takings)
			getLedger := get_ledger_handler.New(changes_query.NewPostgresQuery(db, clock, eraStore))
			adminService := planetv1controller.AdminService{
				FindPlayersHandler: find_players_handler.New(
					find_players_usecase.New(takings, tilesStorage, played, refusalBook, flagCatalog)),
				TopPlayersHandler: top_players_handler.New(top_players_usecase.New(takings, tilesStorage, refusalBook)),
				RevertPlayerHandler: revert_player_handler.New(
					audit_ask_revert.New(ask_revert_usecase.New(revertStore, uuid_revert_ids.Provider{}, clock), props.Logger)),
				GetRevertsHandler: get_reverts_handler.New(reverts_query.NewPostgresQuery(db)),
				GrantChargesHandler: grant_charges_handler.New(
					audit_grant_charges.New(grant_charges_usecase.New(hands, board), props.Logger)),
				ReleaseAllegianceHandler: release_allegiance_handler.New(audit_release.New(book, props.Logger), lock),
				GetReplayHandler:         get_replay_handler.New(replay_usecase.New(world_replay.NewKeptReplay(takings, erasures), resetStore, arenaStore, eraStore, tilesStorage, clock)),
				GetLedgerHandler:         getLedger,
				GetTerritoriesHandler:    getTerritories,
				GetRulesHandler:          get_rules_handler.New(rule_sets_query.NewPostgresQuery(db), inForce),
				SaveRuleSetHandler: save_rule_set_handler.New(
					cprules.NewAuditedSave(cprules.NewSaveUseCase(db, ruleSets, ruleParts, playRules), props.Logger,
						cprules.SaveLog{Saved: "admin rule set saved", Refused: "admin rule set refused"})),
				SwitchBoardHandler: switch_board_handler.New(log_switch_board.New(
					switch_board_usecase.New(tilesStorage, grounds, registry, eraStore, takings, clock), props.Logger)),
				ArchiveLedgerHandler: archive_ledger_handler.New(log_order_archive.New(orderArchive, props.Logger)),
			}

			if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return planetv1connect.NewAdminServiceHandler(adminService, options...)
			}); err != nil {
				return err
			}

			shieldsPerTile := func() int { return chargeRules().Shield.PerTile }
			infections := ledger.NewVirusRecording(
				clicks.NewContagion(tilesStorage, played, rand.IntN, shieldsPerTile, snare), tilesStorage, takings, clock) //nolint:gosec // which tile a virus takes is no secret.
			outbreak := viruses.NewOutbreak(chargeRules, clock)
			props.Runners.Add(spread_viruses_usecase.NewRunner(virusesInterval, log_spread_viruses.New(
				spread_viruses_usecase.New(tilesStorage, infections, outbreak, freezing), props.Logger)))
			minefield := ledger.NewMineRecording(clicks.NewMinefield(tilesStorage, played, shieldsPerTile, snare), tilesStorage,
				takings, clock)
			props.Runners.Add(detonate_mines_usecase.NewRunner(tilesStorage.Fuse(), minesInterval, log_detonate_mines.New(
				detonate_mines_usecase.New(minefield, mines.NewBlasting(chargeRules)), props.Logger)))
			props.Runners.Add(finish_arena_usecase.NewRunner(tilesStorage.KnockedOut(), arenaFinishInterval, log_finish_arena.New(
				finish_arena_usecase.New(db, arenaStore, cpoutbox.New(db), tilesStorage, cprules.Reader(inForce, arenas.Part), inPlay,
					arena_streams.New(board), clock), props.Logger,
			)))
			movePolicy := moves.Policy{
				Store: moveStore, Flags: flagCatalog, Allegiances: allegianceStore, Map: tilesStorage, Clock: clock,
				Locked: movesLocked,
			}
			activeFlag := get_allegiance_of_handler.New(allegiance_query.NewPostgresQuery(db, lock, flagCatalog))
			activeFlag.Support = tilesStorage
			internalService := planetv1controller.InternalService{
				ReadOccupationHandler:  read_occupation_handler.New(tilesStorage),
				ApplyOccupationHandler: apply_occupation_handler.New(tilesStorage),
				GetMoveOfferHandler:    get_move_offer_handler.New(movePolicy),
				MoveTilesHandler: move_tiles_handler.New(move_tiles_usecase.UseCase{
					Policy: movePolicy, Tx: db, Allegiances: allegianceStore, Pledges: pledges, Teller: moveTeller,
				}),
				PlayRuleSetHandler: play_rule_set_handler.New(playRules),
				ResetMapHandler: reset_map_handler.New(
					log_reset_map.New(reset_map_usecase.New(tilesStorage, resetStore, lockStore, clock), props.Logger)),
				LockTilesHandler: lock_tiles_handler.New(log_lock_tiles.New(
					lock_tiles_usecase.UseCase{Desk: lockDesk, Tiles: tilesStorage}, props.Logger)),
				UnlockTilesHandler: unlock_tiles_handler.New(log_unlock_tiles.New(
					unlock_tiles_usecase.UseCase{Desk: lockDesk, Tiles: tilesStorage}, props.Logger)),
				TransferTilesHandler: transfer_tiles_handler.New(log_transfer_tiles.New(
					transfer_tiles_usecase.UseCase{Desk: lockDesk, Tiles: tilesStorage, Events: takings, Tx: lockStore, Flags: flagCatalog},
					props.Logger)),
				GetProvinceHoldersHandler: get_province_holders_handler.New(tilesStorage, grounds),
				GetHeldTilesOfHandler:     get_held_tiles_of_handler.New(tilesStorage, grounds),
				OpenArenaHandler: open_arena_handler.New(
					log_open_arena.New(open_arena_usecase.New(tilesStorage, setups, arenaStore, eraStore, inPlay, clock), props.Logger)),
				CloseArenaHandler: close_arena_handler.New(
					log_close_arena.New(close_arena_usecase.New(tilesStorage, eras.NewMaps(eraStore, boards), arenaStore, inPlay,
						clock), props.Logger)),
				MoveArenaEndHandler: move_arena_end_handler.New(
					log_move_arena_end.New(move_arena_end_usecase.New(arenaStore, inPlay), props.Logger)),
				GetLedgerHandler:       getLedger,
				GetLedgerTotalsHandler: get_ledger_totals_handler.New(totals_query.NewPostgresQuery(db)),
				GetMapHistoryHandler:   get_map_history_handler.New(history_query.NewPostgresQuery(world)),
				GetAccountTakesHandler: get_account_takes_handler.New(account_takes_query.NewPostgresQuery(db)),
				GetPlayDaysHandler:     get_play_days_handler.New(play_days_query.NewPostgresQuery(db)),
				GetTerritoriesHandler:  getTerritories,
				GetCountrySizesHandler: get_country_sizes_handler.New(played),
				GetAllegianceOfHandler: activeFlag,
				GetFlagPlayableHandler: get_flag_playable_handler.New(flagCatalog),
				GetRuleSetNamesHandler: get_rule_set_names_handler.New(rule_set_names_query.NewPostgresQuery(db)),
				GetRuleSetHandler:      get_rule_set_handler.New(rule_set_query.NewPostgresQuery(db)),
				RefuseCallerHandler:    refuse_caller_handler.New(refusalBook),
				AdmitCallerHandler:     admit_caller_handler.New(refusalBook),
				// A grant made at once is known by its id in memory for a while, or in charge_grants for good.
				GrantChargesHandler: internal_grant_charges_handler.New(
					pay_usecase.New(db, inmemory_grant_store.New(briefGrantsKept), hands, board, clock),
					pay_usecase.New(db, grantStore, hands, board, clock)),
				FillChargesHandler:       internal_fill_charges_handler.New(fill_usecase.New(db, grantStore, hands, board, clock)),
				GetFreezeHandler:         get_freeze_handler.New(freezing),
				GetTilesHandler:          get_tiles_handler.New(played, tiles_query.NewMemoryQuery(tilesStorage, played)),
				GetProvinceGroundHandler: get_province_ground_handler.New(province_ground_query.NewMemoryQuery(registry)),
				GetSharedScopeTakesHandler: get_shared_scope_takes_handler.New(
					shared_scope_takes_query.NewMemoryQuery(takings, grounds, config.Ledger.Kept(), clock)),
			}
			if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return planetv1connect.NewInternalServiceHandler(internalService, options...)
			}); err != nil {
				return fmt.Errorf("failed to mount planet.v1.InternalService: %w", err)
			}

			blocklist := cpipblock.New(config.VPNBlocklist)
			if err := blocklist.Load(); err != nil {
				return fmt.Errorf("failed to load the vpn blocklist: %w", err)
			}

			if sizes := blocklist.Sizes(); len(sizes) > 0 {
				props.Logger.Info("vpn blocklist enabled", slog.Any("ranges", sizes))
			}

			heldTilesLimiter := cpratelimit.New("held-tiles-limiter", config.HeldTilesLimiter, clock)
			props.Runners.Add(heldTilesLimiter)

			interceptors := []connect.Interceptor{
				planetv1controller.NewCacheInterceptor(tilesStorage),
				planetv1controller.NewVPNBlockInterceptor(blocklist, props.Metrics),
				planetv1controller.NewFreezeInterceptor(freezing),
			}

			if config.Auth.Enabled {
				interceptors = append(interceptors,
					planetv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
					planetv1controller.NewSessionReaderInterceptor(props.Sessions, clock),
					planetv1controller.NewHeldTilesLimitInterceptor(heldTilesLimiter),
					planetv1controller.NewPlayInterceptor(tilesStorage.BeginPlay),
					planetv1controller.NewBonusInterceptor(book.BonusesAllowed))
			}

			dropBomb := prom_drop_bomb.New(
				refusal_drop_bomb.New(drop_bomb_usecase.New(hands, played, writer, flagCatalog, bombing, flags), refusing),
				props.Metrics,
			)

			budget := get_budget_usecase.New(limiter, pricer, buckets, freeze)
			budget.Support = tilesStorage
			pledge := get_allegiance_handler.New(allegiance_query.NewPostgresQuery(db, lock, flagCatalog))
			pledge.Support = tilesStorage
			stream := listen_for_events_usecase.New(tilesStorage, boards, props.Server.StreamHeartbeat, board, book, inForce, told)
			stream.Support = tilesStorage
			service := planetv1controller.ClickService{
				ClickHandler:           click_handler.New(clickUseCase),
				GetBudgetHandler:       get_budget_handler.New(budget),
				MapDensityHandler:      map_density_handler.New(map_density_usecase.New(played)),
				GetMapHandler:          get_map_handler.New(get_map_usecase.New(played, tilesStorage, told), boards),
				GetHoldingsHandler:     get_holdings_handler.New(holdings_query.NewMemoryQuery(tilesStorage)),
				ListenForEventsHandler: listen_for_events_handler.New(stream),
				DropBombHandler:        drop_bomb_handler.New(dropBomb),
				UseRefillHandler:       use_refill_handler.New(use_refill_usecase.New(hands, limiter, pricer, buckets)),
				GetChargesHandler:      get_charges_handler.New(get_charges_usecase.New(hands)),
				GetChargeRulesHandler: get_charge_rules_handler.New(chargeRules, bombing, muster, pricer,
					cprules.Reader(inForce, clicks.ReachPart), cprules.Reader(inForce, clicks.CapitalsPart)),
				PlaceShieldHandler: place_shield_handler.New(refusal_place_shield.New(
					place_shield_usecase.New(placements.NewGate(tilesStorage, flagCatalog, flags, chargeRules), escrow, writer),
					refusing,
				)),
				UseVirusHandler: use_virus_handler.New(use_virus_usecase.New(
					viruses.NewGate(tilesStorage, flagCatalog, flags, reach, refusing), uuid_virus_ids.Provider{}, hands, infections,
					outbreak,
				)),
				LayMineHandler: lay_mine_handler.New(lay_mine_usecase.New(
					mines.NewGate(tilesStorage, capitalPlay, flagCatalog, flags, refusing), hands, minefield, board,
				)),
				GetMinesHandler: get_mines_handler.New(mines_query.NewMemoryQuery(tilesStorage, book)),
				LayTrapHandler: lay_trap_handler.New(lay_trap_usecase.New(
					traps.NewGate(tilesStorage, flagCatalog, flags, refusing), hands, clicks.NewTrapline(tilesStorage), board,
				)),
				GetTrapsHandler: get_traps_handler.New(traps_query.NewMemoryQuery(tilesStorage, book)),
				CallRallyHandler: call_rally_handler.New(call_rally_usecase.New(
					rallies.NewGate(flagCatalog, flags, refusing, rallyStore, clock), hands, muster, rallyStore,
					rallies.Tellers{rally_streams.New(board), rally_facts.New(told, played, played)},
				)),
				GetRalliesHandler:    get_rallies_handler.New(rallies_query.NewPostgresQuery(db, clock)),
				GetFortressesHandler: get_fortresses_handler.New(fortresses_query.NewMemoryQuery(tilesStorage)),
				GetTileHolderHandler: get_tile_holder_handler.New(played, holder_query.NewPostgresQuery(db, tilesStorage)),
				GetLandmassHandler: get_landmass_handler.New(played,
					landmass_query.NewMemoryQuery(inmemory_tile_holders.New(tilesStorage))),
				GetProvinceHandler: get_province_handler.New(played,
					province_query.NewPostgresQuery(db, tilesStorage, played)),
				GetRecentMapHistoryHandler: get_recent_map_history_handler.New(recent, clock),
				GetLossRecapHandler: get_loss_recap_handler.New(
					loss_recap_query.NewPostgresQuery(db, tilesStorage, takings, played, eraStore, resetStore, clock)),
				GetAllegianceHandler:    pledge,
				PledgeAllegianceHandler: pledge_allegiance_handler.New(book),
				KeepTilesHandler:        keep_tiles_handler.New(keep_tiles_usecase.New(moveStore, clock, moveTeller)),
				GetHeldTilesHandler:     get_held_tiles_handler.New(tilesStorage, pledge, grounds),
			}

			return props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return planetv1connect.NewClickServiceHandler(service, append(options, get_recent_map_history_handler.Compression(recent))...)
			}, interceptors...)
		},
	}
}

// A rule change waits out a change of stage: a load, a board switch, a reset or an arena.
type stagedRules struct {
	tiles *inmemory_tile_storage.Storage
	rules *cprules.InForce[*planetv1.Rules]
}

func (r stagedRules) Enforce(set cprules.Set[*planetv1.Rules]) {
	r.tiles.During(func(clicks.Stage) { r.rules.Enforce(set) })
}
