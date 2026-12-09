package push

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
)

// Push is off: no flag has a browser to alert.
type Nobody struct{}

func (Nobody) SubscriptionsOfFlag(context.Context, nations.Flag) (Subscriptions, error) {
	return nil, nil
}
