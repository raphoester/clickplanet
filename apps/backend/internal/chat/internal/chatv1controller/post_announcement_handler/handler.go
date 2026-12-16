package post_announcement_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type UseCase interface {
	Execute(ctx context.Context, announcement announcements.Announcement) error
}

func New(useCase UseCase) PostAnnouncementHandler {
	return PostAnnouncementHandler{useCase: useCase}
}

type PostAnnouncementHandler struct {
	useCase UseCase
}

var kinds = map[chatv1.AnnouncementKind]announcements.Kind{
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_BOMB:           announcements.KindBomb,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_ROUND:          announcements.KindRound,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_FORTIFY:        announcements.KindFortify,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CHAMPION:       announcements.KindChampion,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_FLAG_MISSION:   announcements.KindFlagMission,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_KNOCK_OUT:      announcements.KindKnockOut,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_RALLY:          announcements.KindRally,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_BOARD_SWITCHED: announcements.KindBoardSwitched,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_TSUNAMI:        announcements.KindTsunami,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_MOVE:           announcements.KindMove,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CLASH_OPENED:   announcements.KindClashOpened,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CLASH_ENDED:    announcements.KindClashEnded,
	chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CLASH_FACT:     announcements.KindClashFact,
}

func (h PostAnnouncementHandler) PostAnnouncement(
	ctx context.Context,
	req *connect.Request[chatv1.PostAnnouncementRequest],
) (*connect.Response[chatv1.PostAnnouncementResponse], error) {
	announcement, err := announcementOf(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	if err := h.useCase.Execute(ctx, announcement); err != nil {
		if errors.Is(err, announcements.ErrUnknownKind) {
			return nil, connect.NewError(connect.CodeInvalidArgument, announcements.ErrUnknownKind)
		}
		return nil, err //nolint:wrapcheck // a storage failure is the error net's to answer.
	}
	return connect.NewResponse(&chatv1.PostAnnouncementResponse{}), nil
}

func announcementOf(req *chatv1.PostAnnouncementRequest) (announcements.Announcement, error) {
	id, err := announcements.AnnouncementIDOf(req.GetAnnouncementId())
	if err != nil {
		return announcements.Announcement{}, err //nolint:wrapcheck // the sentinel says what is wrong.
	}
	kind, ok := kinds[req.GetKind()]
	if !ok {
		return announcements.Announcement{}, fmt.Errorf("%w: %v", announcements.ErrUnknownKind, req.GetKind())
	}
	payload, err := announcements.PayloadOf(req.GetPayload())
	if err != nil {
		return announcements.Announcement{}, err //nolint:wrapcheck // the sentinel says what is wrong.
	}
	if err := req.GetAnnouncedAt().CheckValid(); err != nil {
		return announcements.Announcement{}, fmt.Errorf("%w: %w", announcements.ErrNoTime, err)
	}
	room, err := messages.RoomOf(req.GetFlagRoom(), req.GetClashRoom())
	if err != nil {
		return announcements.Announcement{}, err //nolint:wrapcheck // the sentinel says what is wrong.
	}
	return announcements.NewAnnouncement(id, kind, req.GetAnnouncedAt().AsTime(), payload).WithRoom(room), nil
}
