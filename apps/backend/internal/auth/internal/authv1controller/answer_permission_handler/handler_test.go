package answer_permission_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/authv1controller/answer_permission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

type answered struct {
	granted bool
	device  pushasks.Device
}

type stubUseCase struct {
	err     error
	answers []answered
}

func (s *stubUseCase) Execute(_ context.Context, _ string, granted bool, device pushasks.Device) error {
	s.answers = append(s.answers, answered{granted: granted, device: device})
	return s.err
}

func TestTheBrowsersAnswerAndItsDeviceAreHandedOn(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := answer_permission_handler.New(useCase).AnswerPermission(t.Context(),
		connect.NewRequest(&authv1.AnswerPermissionRequest{Device: authv1.Device_DEVICE_ANDROID, Granted: true}))

	require.NoError(t, err)
	assert.Equal(t, []answered{{granted: true, device: pushasks.DeviceAndroid}}, useCase.answers)
}

func TestARefusalIsTold(t *testing.T) {
	for err, code := range map[error]connect.Code{
		accounts.ErrNoAccount: connect.CodeUnauthenticated,
		pushasks.ErrNoYes:     connect.CodeFailedPrecondition,
	} {
		_, got := answer_permission_handler.New(&stubUseCase{err: err}).AnswerPermission(t.Context(),
			connect.NewRequest(&authv1.AnswerPermissionRequest{Device: authv1.Device_DEVICE_OTHER}))

		assert.Equal(t, code, connect.CodeOf(got), err)
	}
}

func TestAnUnknownDeviceIsRefused(t *testing.T) {
	_, err := answer_permission_handler.New(&stubUseCase{}).AnswerPermission(t.Context(),
		connect.NewRequest(&authv1.AnswerPermissionRequest{}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
