// Package uuid_ids draws a random UUID per sequence and per mail: a mail's id names no account.
package uuid_ids

import (
	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

type Provider struct{}

func (Provider) NewSequenceID() sequences.SequenceID { return sequences.SequenceID(uuid.New()) }

func (Provider) NewMailID() mailings.MailID { return mailings.MailID(uuid.New()) }
