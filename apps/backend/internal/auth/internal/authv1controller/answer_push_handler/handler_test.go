package answer_push_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/authv1controller/answer_push_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

type answered struct {
	yes    bool
	device pushasks.Device
}

type stubUseCase struct {
	err     error
	answers []answered
}

func (s *stubUseCase) Execute(_ context.Context, _ string, yes bool, device pushasks.Device) error {
	s.answers = append(s.answers, answered{yes: yes, device: device})
	return s.err
}

func TestTheAnswerAndItsDeviceAreHandedOn(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := answer_push_handler.New(useCase).AnswerPush(t.Context(),
		connect.NewRequest(&authv1.AnswerPushRequest{Device: authv1.Device_DEVICE_DESKTOP, Yes: true}))

	require.NoError(t, err)
	assert.Equal(t, []answered{{yes: true, device: pushasks.DeviceDesktop}}, useCase.answers)
}

func TestARefusalIsTold(t *testing.T) {
	for err, code := range map[error]connect.Code{
		accounts.ErrNoAccount:     connect.CodeUnauthenticated,
		pushasks.ErrNotAnswerable: connect.CodeFailedPrecondition,
	} {
		_, got := answer_push_handler.New(&stubUseCase{err: err}).AnswerPush(t.Context(),
			connect.NewRequest(&authv1.AnswerPushRequest{Device: authv1.Device_DEVICE_OTHER}))

		assert.Equal(t, code, connect.CodeOf(got), err)
	}
}
