package send_message_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type Appender interface {
	Append(ctx context.Context, record messages.Record) error
}

type Publisher interface {
	Publish(update feed.Update)
}

type Authors interface {
	Author(ctx context.Context, account messages.AccountID) (messages.Author, error)
}

type Drafts interface {
	Draft(
		ctx context.Context,
		account messages.AccountID,
		room messages.Room,
		country string,
		text string,
		gif messages.Gif,
	) (messages.Message, error)
}

type Thread interface {
	Reply(ctx context.Context, draft messages.Message, replyTo messages.MessageID) (messages.Message, error)
}

type EmoteOwnership interface {
	OwnsEmotePack(ctx context.Context, account messages.AccountID, pack string) (bool, error)
}

const writeTimeout = 5 * time.Second

type In struct {
	Account   messages.AccountID
	Room      messages.Room
	CountryID string
	Text      string
	Emote     bool
	Gif       messages.Gif
	ReplyTo   messages.MessageID
	UserAgent string
}

func New(
	appender Appender,
	publisher Publisher,
	authors Authors,
	drafts Drafts,
	thread Thread,
	emotes EmoteOwnership,
) *UseCase {
	return &UseCase{
		appender:  appender,
		publisher: publisher,
		authors:   authors,
		drafts:    drafts,
		thread:    thread,
		emotes:    emotes,
	}
}

type UseCase struct {
	appender  Appender
	publisher Publisher
	authors   Authors
	drafts    Drafts
	thread    Thread
	emotes    EmoteOwnership
}

func (u *UseCase) Execute(ctx context.Context, in In) (messages.Message, error) {
	if in.Account == cpsession.NoAccount {
		return messages.Message{}, messages.ErrNoAccount
	}

	draft, err := u.drafts.Draft(ctx, in.Account, in.Room, in.CountryID, in.Text, in.Gif)
	if err != nil {
		return messages.Message{}, fmt.Errorf("failed to draft the message: %w", err)
	}

	message, err := u.thread.Reply(ctx, draft, in.ReplyTo)
	if err != nil {
		return messages.Message{}, fmt.Errorf("failed to reply: %w", err)
	}

	ip := cpctx.GetSourceIP(ctx)

	author, err := u.authors.Author(ctx, in.Account)
	if err != nil {
		return messages.Message{}, fmt.Errorf("%w: %w", messages.ErrAuthorUnavailable, err)
	}
	if err := message.CheckSender(author); err != nil {
		return messages.Message{}, fmt.Errorf("failed to accept the sender: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if in.Emote {
		pack := message.EmotePack()
		if pack == "" || author.Guest() || u.emotes == nil {
			return messages.Message{}, messages.ErrInvalidMessage
		}
		owned, err := u.emotes.OwnsEmotePack(ctx, in.Account, pack)
		if err != nil {
			return messages.Message{}, fmt.Errorf("check emote ownership: %w", err)
		}
		if !owned {
			return messages.Message{}, messages.ErrInvalidMessage
		}
	}
	message = message.MarkEmote(in.Emote)
	if err := u.appender.Append(ctx, messages.NewRecord(message, ip, in.UserAgent)); err != nil {
		return messages.Message{}, fmt.Errorf("failed to store chat message: %w", err)
	}

	u.publisher.Publish(feed.MessageSent(message))

	return message, nil
}
