package minigamesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/get_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/play_match_handler"
)

type InternalService struct {
	play_match_handler.PlayMatchHandler
	get_match_handler.GetMatchHandler
}

var _ minigamesv1connect.InternalServiceHandler = InternalService{}
