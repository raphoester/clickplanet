package chatv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type MessageLimiter = cpconnect.Limiter

type SenderBlocklist = cpconnect.Blocklist

var (
	ErrTooManyMessages  = errors.New("too many messages")
	ErrTooManyReactions = errors.New("too many reactions")
	ErrTooManySeenMarks = errors.New("too many seen marks")
	ErrSenderBlocked    = errors.New("message refused")
)

func NewRateLimitInterceptor(limiter MessageLimiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(
		limiter,
		ErrTooManyMessages,
		chatv1connect.ChatServiceSendMessageProcedure,
		chatv1connect.InternalServicePostEmoteProcedure,
	)
}

func NewReactionRateLimitInterceptor(limiter MessageLimiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, ErrTooManyReactions, chatv1connect.ChatServiceReactProcedure)
}

func NewSeenRateLimitInterceptor(limiter MessageLimiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, ErrTooManySeenMarks, chatv1connect.ChatServiceMarkSeenProcedure)
}

func NewBlocklistInterceptor(blocklist SenderBlocklist) connect.Interceptor {
	return cpconnect.NewIPBlockInterceptor(
		blocklist,
		ErrSenderBlocked,
		nil,
		chatv1connect.ChatServiceSendMessageProcedure,
		chatv1connect.InternalServicePostEmoteProcedure,
		chatv1connect.ChatServiceGetHistoryProcedure,
		chatv1connect.ChatServiceReactProcedure,
		chatv1connect.ChatServiceMarkSeenProcedure,
	)
}

// Register only on the internal listener, before the IP-based chat checks.
func NewEmoteSenderInterceptor() connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
			if emote, ok := request.Any().(*chatv1.PostEmoteRequest); ok {
				ctx = cpctx.AddAccountToContext(ctx, emote.GetAccountId())
				ctx = cpctx.AddIPToContext(ctx, emote.GetSourceIp())
			}
			return next(ctx, request)
		}
	})
}

type SenderSessionVerifier = cpconnect.SessionVerifier

func NewSessionInterceptor(verifier SenderSessionVerifier, clock cptime.Clock) connect.Interceptor {
	return cpconnect.NewSessionReaderInterceptor(verifier, clock,
		cpconnect.Attested(chatv1connect.ChatServiceSendMessageProcedure),
		cpconnect.Identified(chatv1connect.ChatServiceGetHistoryProcedure),
		cpconnect.Identified(chatv1connect.ChatServiceListenForEventsProcedure),
		cpconnect.Attested(chatv1connect.ChatServiceReactProcedure),
		cpconnect.Identified(chatv1connect.ChatServiceMarkSeenProcedure),
	)
}
