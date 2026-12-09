package ask_push_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/authv1controller/ask_push_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

type stubUseCase struct {
	asked   bool
	err     error
	devices []pushasks.Device
}

func (s *stubUseCase) Execute(_ context.Context, _ string, device pushasks.Device, _ bool) (bool, error) {
	s.devices = append(s.devices, device)
	return s.asked, s.err
}

func TestTheAnswerSaysWhetherToShowTheCard(t *testing.T) {
	useCase := &stubUseCase{asked: true}

	res, err := ask_push_handler.New(useCase).AskPush(t.Context(),
		connect.NewRequest(&authv1.AskPushRequest{Device: authv1.Device_DEVICE_IPHONE}))

	require.NoError(t, err)
	assert.True(t, res.Msg.GetAsked())
	assert.Equal(t, []pushasks.Device{pushasks.DeviceIPhone}, useCase.devices)
}

func TestNoDeviceIsAnInvalidArgument(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := ask_push_handler.New(useCase).AskPush(t.Context(), connect.NewRequest(&authv1.AskPushRequest{}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, useCase.devices)
}

func TestNoAccountIsUnauthenticated(t *testing.T) {
	_, err := ask_push_handler.New(&stubUseCase{err: accounts.ErrNoAccount}).AskPush(t.Context(),
		connect.NewRequest(&authv1.AskPushRequest{Device: authv1.Device_DEVICE_ANDROID}))

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
