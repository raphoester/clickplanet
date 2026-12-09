package guestsv1controller

import (
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/countryclicker-backend/generated/proto/guests/v1/guestsv1connect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
)

var ErrTooManyGuests = errors.New("too many new guests and names")

func NewRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(
		limiter, ErrTooManyGuests,
		guestsv1connect.GuestServiceCreateGuestProcedure,
		guestsv1connect.GuestServiceSetNameProcedure,
	)
}
