package alertsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1/alertsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/count_push_sends_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_discord_link_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_player_link_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_push_offer_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/link_members_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/open_push_alert_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/subscribe_push_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/unlink_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/unsubscribe_push_handler"
)

type AlertsService struct {
	get_discord_link_handler.GetDiscordLinkHandler
	get_push_offer_handler.GetPushOfferHandler
	subscribe_push_handler.SubscribePushHandler
	unsubscribe_push_handler.UnsubscribePushHandler
	open_push_alert_handler.OpenPushAlertHandler
}

var _ alertsv1connect.AlertsServiceHandler = AlertsService{}

type AdminService struct {
	get_player_link_handler.GetPlayerLinkHandler
	unlink_player_handler.UnlinkPlayerHandler
	link_members_handler.LinkMembersHandler
	count_push_sends_handler.CountPushSendsHandler
}

var _ alertsv1connect.AdminServiceHandler = AdminService{}
