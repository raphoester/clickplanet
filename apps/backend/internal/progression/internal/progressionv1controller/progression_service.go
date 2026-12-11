package progressionv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/admin_get_progress_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/backfill_days_played_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/backfill_takes_by_country_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/forgive_missed_day_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_badges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_level_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_progress_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_stats_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_takes_by_country_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_titles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/grant_season_top_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/reconcile_levels_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/reconcile_titles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/save_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/wear_title_handler"
)

type ProgressionService struct {
	get_titles_handler.GetTitlesHandler
	wear_title_handler.WearTitleHandler
	get_takes_by_country_handler.GetTakesByCountryHandler
	get_badges_handler.GetBadgesHandler
	get_progress_handler.GetProgressHandler
	get_level_handler.GetLevelHandler
	get_stats_handler.GetStatsHandler
	listen_for_events_handler.ListenForEventsHandler
}

var _ progressionv1connect.ProgressionServiceHandler = ProgressionService{}

type AdminService struct {
	reconcile_titles_handler.ReconcileTitlesHandler
	admin_get_progress_handler.AdminGetProgressHandler
	backfill_days_played_handler.BackfillDaysPlayedHandler
	backfill_takes_by_country_handler.BackfillTakesByCountryHandler
	forgive_missed_day_handler.ForgiveMissedDayHandler
	reconcile_levels_handler.ReconcileLevelsHandler
	grant_season_top_handler.GrantSeasonTopHandler
	grant_freezes_handler.GrantFreezesHandler
	get_rules_handler.GetRulesHandler
	save_rule_set_handler.SaveRuleSetHandler
}

var _ progressionv1connect.AdminServiceHandler = AdminService{}
