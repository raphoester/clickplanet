// Package click_mail_usecase keeps a mail's first click, as the page tells it when one of its links opens.
package click_mail_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	Click(ctx context.Context, id mailings.MailID, at time.Time) error
}

func New(store Store, clock cptime.Clock) UseCase {
	return UseCase{store: store, clock: clock}
}

type UseCase struct {
	store Store
	clock cptime.Clock
}

// The first click is kept, a later one changes nothing, and an id no mail holds keeps nothing: a page told twice,
// a link opened again, a mail forwarded, or a link the operator's test mail carried.
func (u UseCase) Execute(ctx context.Context, id mailings.MailID) error {
	if err := u.store.Click(ctx, id, u.clock.Now()); err != nil {
		return fmt.Errorf("failed to keep the click of the mail %s: %w", id, err)
	}
	return nil
}
