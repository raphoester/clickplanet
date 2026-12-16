package rpc_chat_rooms

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
)

type Chat interface {
	OpenRoom(ctx context.Context, req *connect.Request[chatv1.OpenRoomRequest]) (*connect.Response[chatv1.OpenRoomResponse], error)
	AllowWriter(
		ctx context.Context, req *connect.Request[chatv1.AllowWriterRequest],
	) (*connect.Response[chatv1.AllowWriterResponse], error)
	StopWriter(
		ctx context.Context, req *connect.Request[chatv1.StopWriterRequest],
	) (*connect.Response[chatv1.StopWriterResponse], error)
	CloseRoom(ctx context.Context, req *connect.Request[chatv1.CloseRoomRequest]) (*connect.Response[chatv1.CloseRoomResponse], error)
}

const askTimeout = time.Second

func New(chat Chat) *Rooms {
	return &Rooms{chat: chat}
}

// Rooms tells the chat who writes in a clash's room, in the chat's words: a room of the clash kind, named by the
// clash's id.
type Rooms struct {
	chat Chat
}

func (r *Rooms) Open(ctx context.Context, clash string) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	if _, err := r.chat.OpenRoom(ctx, connect.NewRequest(&chatv1.OpenRoomRequest{
		Kind: chatv1.RoomKind_ROOM_KIND_CLASH, RoomId: clash,
	})); err != nil {
		return fmt.Errorf("failed to open clash %s's room: %w", clash, err)
	}
	return nil
}

func (r *Rooms) Allow(ctx context.Context, clash string, account lines.AccountID, version uint64) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	if _, err := r.chat.AllowWriter(ctx, connect.NewRequest(&chatv1.AllowWriterRequest{
		Kind: chatv1.RoomKind_ROOM_KIND_CLASH, RoomId: clash, AccountId: account.String(), Version: version,
	})); err != nil {
		return fmt.Errorf("failed to let %s write in clash %s's room: %w", account, clash, err)
	}
	return nil
}

func (r *Rooms) Stop(ctx context.Context, clash string, account lines.AccountID, version uint64, final bool) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	if _, err := r.chat.StopWriter(ctx, connect.NewRequest(&chatv1.StopWriterRequest{
		Kind: chatv1.RoomKind_ROOM_KIND_CLASH, RoomId: clash, AccountId: account.String(), Version: version, Final: final,
	})); err != nil {
		return fmt.Errorf("failed to stop %s writing in clash %s's room: %w", account, clash, err)
	}
	return nil
}

func (r *Rooms) Close(ctx context.Context, clash string) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	if _, err := r.chat.CloseRoom(ctx, connect.NewRequest(&chatv1.CloseRoomRequest{
		Kind: chatv1.RoomKind_ROOM_KIND_CLASH, RoomId: clash,
	})); err != nil {
		return fmt.Errorf("failed to close clash %s's room: %w", clash, err)
	}
	return nil
}
