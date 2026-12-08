package move_streams

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/notices"
)

type Board interface {
	PublishMoveOffer(holder charges.Holder, offer notices.MoveOffer)
}

func New(board Board) Teller {
	return Teller{board: board}
}

// Teller tells an offer to the streams of the account offered.
type Teller struct {
	board Board
}

var _ moves.Teller = Teller{}

func (t Teller) Offered(account moves.AccountID, flag string, tiles int) {
	t.board.PublishMoveOffer(charges.Holder(account.String()), notices.MoveOffer{Flag: flag, Tiles: tiles})
}

func (t Teller) Answered(account moves.AccountID) {
	t.board.PublishMoveOffer(charges.Holder(account.String()), notices.MoveOffer{})
}
