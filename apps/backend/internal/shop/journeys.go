package shop

import (
	"errors"
	"fmt"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/postgres_journey_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/record_journey_handler"
)

func mountJourneys(props cpbootstrap.Props, clock cptime.Clock, selling bool, store postgres_journey_store.Store) error {
	const record = shopv1connect.JourneyServiceRecordJourneyProcedure
	limiter := cpratelimit.New("shop-report-limiter", cpratelimit.Config{PerSecond: 2, Burst: 48}, clock)
	props.Runners.Add(limiter)
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return shopv1connect.NewJourneyServiceHandler(record_journey_handler.New(store, selling),
			append(options, connect.WithReadMaxBytes(1024))...)
	}, cpconnect.NewSessionInterceptor(props.Sessions, clock, errors.New("an account is required"), nil, cpconnect.Identified(record)),
		cpconnect.NewRateLimitInterceptor(limiter, errors.New("too many shop reports"), record)); err != nil {
		return fmt.Errorf("mount shop.v1.JourneyService: %w", err)
	}
	return nil
}
