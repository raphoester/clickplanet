package planetv1controller

import (
	"context"
	"errors"
	"slices"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNoSession = errors.New("clicks require a session; call auth.v1.AuthService/CreateSession first")

type ClickSessionVerifier = cpconnect.SessionVerifier

// Runs inside BeginPlay. Direct clicks check their own options after the
// flag has been resolved. All other powers share this authorization.
func NewBonusInterceptor(allowed func(context.Context, clicks.Payer) (bool, error)) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure
			account := cpctx.GetAccount(ctx)
			guarded := procedure == planetv1connect.ClickServiceGetMinesProcedure ||
				procedure == planetv1connect.ClickServiceGetTrapsProcedure ||
				procedure != planetv1connect.ClickServiceClickProcedure && slices.Contains(playProcedures, procedure)
			if guarded && account != "" {
				ok, err := allowed(ctx, clicks.PayerOf(ctx))
				if err != nil {
					return nil, connect.NewError(connect.CodeUnavailable, err)
				}
				if ok {
					return next(ctx, req)
				}
				switch procedure {
				case planetv1connect.ClickServiceGetMinesProcedure:
					return connect.NewResponse(&planetv1.GetMinesResponse{}), nil
				case planetv1connect.ClickServiceGetTrapsProcedure:
					return connect.NewResponse(&planetv1.GetTrapsResponse{}), nil
				}
				return nil, connect.NewError(connect.CodeAborted, clicks.ErrBonusesDisabled)
			}
			return next(ctx, req)
		}
	})
}

// After session verification, cover every play that can read an allegiance.
func NewPlayInterceptor(begin func(account string) func()) connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if account := cpctx.GetAccount(ctx); account != "" && slices.Contains(playProcedures, req.Spec().Procedure) {
				defer begin(account)()
			}
			return next(ctx, req)
		}
	})
}

func NewSessionInterceptor(
	verifier ClickSessionVerifier,
	clock cptime.Clock,
	registerer prometheus.Registerer,
) connect.Interceptor {
	checks := promauto.With(registerer).NewCounterVec(prometheus.CounterOpts{
		Name: "click_session_checks",
		Help: "Clicks by the verdict on the session token they carried",
	}, []string{"verdict"})

	return cpconnect.NewSessionInterceptor(
		verifier,
		clock,
		ErrNoSession,
		func(verdict cpconnect.SessionVerdict) { checks.WithLabelValues(string(verdict)).Inc() },
		cpconnect.Attested(planetv1connect.ClickServiceClickProcedure),

		cpconnect.Attested(planetv1connect.ClickServiceDropBombProcedure),
		cpconnect.Attested(planetv1connect.ClickServiceUseRefillProcedure),
		cpconnect.Attested(planetv1connect.ClickServicePlaceShieldProcedure),
		cpconnect.Attested(planetv1connect.ClickServiceUseVirusProcedure),
		cpconnect.Attested(planetv1connect.ClickServiceLayMineProcedure),
		cpconnect.Attested(planetv1connect.ClickServiceLayTrapProcedure),
		cpconnect.Attested(planetv1connect.ClickServiceCallRallyProcedure),
	)
}

func NewSessionReaderInterceptor(verifier ClickSessionVerifier, clock cptime.Clock) connect.Interceptor {
	return cpconnect.NewSessionReaderInterceptor(
		verifier, clock,
		cpconnect.Identified(planetv1connect.ClickServiceGetBudgetProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceGetChargesProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceGetMinesProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceGetTrapsProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceListenForEventsProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceGetAllegianceProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceGetLossRecapProcedure),
		cpconnect.Identified(planetv1connect.ClickServicePledgeAllegianceProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceKeepTilesProcedure),
		cpconnect.Identified(planetv1connect.ClickServiceGetHeldTilesProcedure),
	)
}
