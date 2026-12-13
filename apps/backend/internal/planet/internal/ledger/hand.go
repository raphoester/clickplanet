package ledger

import "fmt"

// Whether a kind is an act of the caller's hand, or a fact the game drew from one: a fortify, a knock-out and a cut-off
// follow a take, a move follows a sale, a switch of board is the operator's.
var byHand = map[string]bool{
	kindTake:          true,
	kindStrike:        true,
	kindSpread:        true,
	kindEnclose:       true,
	kindBomb:          true,
	kindShield:        true,
	kindVirus:         true,
	kindMine:          true,
	kindFortify:       false,
	kindKnockOut:      false,
	kindCutOff:        false,
	kindMove:          false,
	kindTransfer:      false,
	kindBoardSwitched: false,
}

func (e Entry) ByHand() (bool, error) {
	hand, ok := byHand[e.Kind]
	if !ok {
		return false, fmt.Errorf("%w: %q", ErrUnknownKind, e.Kind)
	}
	return hand, nil
}
