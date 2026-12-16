package rpc_chat_poster

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
)

type Chat interface {
	PostAnnouncement(
		ctx context.Context,
		req *connect.Request[chatv1.PostAnnouncementRequest],
	) (*connect.Response[chatv1.PostAnnouncementResponse], error)
}

const askTimeout = time.Second

var ErrUnknownKind = errors.New("a line of a kind the chat's language does not name")

var kinds = map[lines.Kind]chatv1.AnnouncementKind{
	lines.KindBomb:          chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_BOMB,
	lines.KindRound:         chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_ROUND,
	lines.KindFortify:       chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_FORTIFY,
	lines.KindChampion:      chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CHAMPION,
	lines.KindFlagMission:   chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_FLAG_MISSION,
	lines.KindKnockOut:      chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_KNOCK_OUT,
	lines.KindRally:         chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_RALLY,
	lines.KindBoardSwitched: chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_BOARD_SWITCHED,
	lines.KindTsunami:       chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_TSUNAMI,
	lines.KindMove:          chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_MOVE,
	lines.KindClashOpened:   chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CLASH_OPENED,
	lines.KindClashEnded:    chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CLASH_ENDED,
	lines.KindClashFact:     chatv1.AnnouncementKind_ANNOUNCEMENT_KIND_CLASH_FACT,
}

func New(chat Chat) *Poster {
	return &Poster{chat: chat}
}

type Poster struct {
	chat Chat
}

// Post asks the chat to show the line, under the line's id: a line posted again is shown once.
func (p *Poster) Post(ctx context.Context, line lines.Line) error {
	kind, ok := kinds[line.Kind()]
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownKind, line.Kind())
	}

	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	_, err := p.chat.PostAnnouncement(ctx, connect.NewRequest(&chatv1.PostAnnouncementRequest{
		AnnouncementId: line.ID().String(),
		Kind:           kind,
		Payload:        string(line.Payload()),
		AnnouncedAt:    timestamppb.New(line.At()),
		FlagRoom:       line.FlagRoom(),
		ClashRoom:      line.ClashRoom(),
	}))
	if err != nil {
		return fmt.Errorf("failed to post a %s line in the chat: %w", line.Kind(), err)
	}
	return nil
}
