package guidesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1/guidesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/get_guides_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/mark_guides_handler"
)

type GuideService struct {
	get_guides_handler.GetGuidesHandler
	mark_guides_handler.MarkGuidesHandler
}

var _ guidesv1connect.GuideServiceHandler = GuideService{}
