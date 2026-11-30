package redis_outbox_sender

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
)

type Sender interface {
	Send(ctx context.Context, messages ...proto.Message) error
}

func New(events, commands Sender) Outbox {
	return Outbox{events: events, commands: commands}
}

// Outbox is what the shop's outbox relay sends with: the shop's facts to its own subscribers, and the flags' commands
// it kept before it called the flags module, to their handlers, for the rows left at the deploy that made the change.
type Outbox struct {
	events   Sender
	commands Sender
}

var errUnknown = errors.New("the shop's outbox keeps no such message")

func (o Outbox) Send(ctx context.Context, messages ...proto.Message) error {
	var events, commands []proto.Message
	for _, message := range messages {
		switch message.(type) {
		case *shopv1.PaymentReceived, *shopv1.PaymentTakenBack, *shopv1.PaymentRefused:
			events = append(events, message)
		// Before the shop called the flags module: removed the release after.
		case *flagsv1.GrantTime, *flagsv1.TakeBackTime:
			commands = append(commands, message)
		default:
			return fmt.Errorf("%w: %s", errUnknown, message.ProtoReflect().Descriptor().FullName())
		}
	}

	if err := o.commands.Send(ctx, commands...); err != nil {
		return fmt.Errorf("failed to send the flags' commands kept before the calls: %w", err)
	}
	if err := o.events.Send(ctx, events...); err != nil {
		return fmt.Errorf("failed to tell the payments: %w", err)
	}
	return nil
}
