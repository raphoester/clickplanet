package progressionv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_days_played_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_level_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_streak_repair_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_repair_streak_handler"
)

type InternalService struct {
	internal_get_days_played_handler.GetDaysPlayedHandler
	internal_get_level_handler.GetLevelHandler
	internal_get_streak_repair_handler.GetStreakRepairHandler
	internal_grant_freezes_handler.GrantFreezesHandler
	internal_repair_streak_handler.RepairStreakHandler
}

var _ progressionv1connect.InternalServiceHandler = InternalService{}
