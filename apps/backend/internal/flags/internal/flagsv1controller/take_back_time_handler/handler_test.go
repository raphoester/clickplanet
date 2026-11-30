package take_back_time_handler_test

import (
	"context"
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/take_back_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type stubUseCase struct {
	asked []grants.GrantID
}

func (s *stubUseCase) Execute(_ context.Context, id grants.GrantID) error {
	s.asked = append(s.asked, id)
	return nil
}

func takeBack(t *testing.T, useCase *stubUseCase, grant string) error {
	t.Helper()
	_, err := take_back_time_handler.New(useCase, slog.New(slog.DiscardHandler)).
		TakeBackTime(t.Context(), connect.NewRequest(&flagsv1.TakeBackTimeRequest{GrantId: grant}))
	return err //nolint:wrapcheck // the test reads the handler's own error.
}

func TestAPaymentIsTakenBackByItsGrant(t *testing.T) {
	useCase := &stubUseCase{}

	require.NoError(t, takeBack(t, useCase, "stripe:in_1"))

	assert.Equal(t, []grants.GrantID{"stripe:in_1"}, useCase.asked)
}

func TestARequestThatNamesNoPaymentIsAnInvalidArgument(t *testing.T) {
	useCase := &stubUseCase{}

	err := takeBack(t, useCase, "")

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, useCase.asked)
}
