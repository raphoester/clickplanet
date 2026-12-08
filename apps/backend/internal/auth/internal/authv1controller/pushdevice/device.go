package pushdevice

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
)

var ErrUnknownDevice = errors.New("a device this build does not know")

var devices = map[authv1.Device]pushasks.Device{
	authv1.Device_DEVICE_ANDROID: pushasks.DeviceAndroid,
	authv1.Device_DEVICE_IPHONE:  pushasks.DeviceIPhone,
	authv1.Device_DEVICE_DESKTOP: pushasks.DeviceDesktop,
	authv1.Device_DEVICE_OTHER:   pushasks.DeviceOther,
}

func DeviceOf(wire authv1.Device) (pushasks.Device, error) {
	device, ok := devices[wire]
	if !ok {
		return "", connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %s", ErrUnknownDevice, wire))
	}
	return device, nil
}
