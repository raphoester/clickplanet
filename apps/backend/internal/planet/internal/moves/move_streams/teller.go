package move_streams

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

type Board interface {
	PublishMoveOfferChanged(holder charges.Holder)
}

func New(board Board) Teller {
	return Teller{board: board}
}

// Teller asks the account's streams to refresh the decision.
type Teller struct {
	board Board
}

var _ moves.Teller = Teller{}

func (t Teller) Changed(account moves.AccountID) {
	t.board.PublishMoveOfferChanged(charges.Holder(account.String()))
}
