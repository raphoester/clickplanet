package grant_time_handler_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

var (
	paidAt  = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	founder = catalog.AccountID{15: 1}
)

type stubUseCase struct {
	err   error
	asked []grants.Paid
}

func (s *stubUseCase) Execute(_ context.Context, paid grants.Paid) error {
	s.asked = append(s.asked, paid)
	return s.err
}

func request() *flagsv1.GrantTimeRequest {
	return &flagsv1.GrantTimeRequest{
		GrantId: "stripe:in_1", Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, PaidAt: timestamppb.New(paidAt),
		Target:    &flagsv1.TimeTarget{Target: &flagsv1.TimeTarget_Flag{Flag: "r-0000000001"}},
		AccountId: founder.String(), OrderedAt: timestamppb.New(paidAt.Add(-time.Minute)),
	}
}

func grant(t *testing.T, useCase *stubUseCase, req *flagsv1.GrantTimeRequest) error {
	t.Helper()
	_, err := grant_time_handler.New(useCase, slog.New(slog.DiscardHandler)).
		GrantTime(t.Context(), connect.NewRequest(req))
	return err //nolint:wrapcheck // the test reads the handler's own error.
}

func TestAPaymentIsHandedOnWithTheTimeItsFlagStaysOpenUntil(t *testing.T) {
	useCase := &stubUseCase{}
	req := request()
	req.OpenAtLeastUntil = timestamppb.New(paidAt.AddDate(0, 1, 1))

	require.NoError(t, grant(t, useCase, req))

	require.Len(t, useCase.asked, 1)
	target, err := grants.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	assert.Equal(t, grants.Paid{
		Grant: "stripe:in_1", Target: target, Period: grants.Month, By: founder, OrderedAt: paidAt.Add(-time.Minute),
		At: paidAt, OpenAtLeastUntil: paidAt.AddDate(0, 1, 1),
	}, useCase.asked[0])
}

func TestAPaymentThatKeepsTheFlagOpenUntilNothingIsTheBarePeriod(t *testing.T) {
	useCase := &stubUseCase{}

	require.NoError(t, grant(t, useCase, request()))

	assert.True(t, useCase.asked[0].OpenAtLeastUntil.IsZero())
}

func TestARefusalIsAFailedPreconditionWithItsWhy(t *testing.T) {
	refusal := grants.RefusalOf("stripe:in_1", catalog.ErrRemoved)
	useCase := &stubUseCase{err: refusal}

	err := grant(t, useCase, request())

	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	var refused *connect.Error
	require.ErrorAs(t, err, &refused)
	assert.Equal(t, refusal.Error(), refused.Message())
}

func TestARequestThatNamesNoPaymentIsAnInvalidArgument(t *testing.T) {
	for name, malformed := range map[string]func(*flagsv1.GrantTimeRequest){
		"no grant":   func(req *flagsv1.GrantTimeRequest) { req.GrantId = "" },
		"no period":  func(req *flagsv1.GrantTimeRequest) { req.Period = flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED },
		"no target":  func(req *flagsv1.GrantTimeRequest) { req.Target = nil },
		"no account": func(req *flagsv1.GrantTimeRequest) { req.AccountId = "" },
	} {
		t.Run(name, func(t *testing.T) {
			useCase := &stubUseCase{}
			req := request()
			malformed(req)

			err := grant(t, useCase, req)

			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.Empty(t, useCase.asked)
		})
	}
}

func TestAnyOtherErrorIsLeftToTheErrorNet(t *testing.T) {
	down := errors.New("postgres is down")

	err := grant(t, &stubUseCase{err: down}, request())

	require.ErrorIs(t, err, down)
	assert.Equal(t, connect.CodeUnknown, connect.CodeOf(err))
}
