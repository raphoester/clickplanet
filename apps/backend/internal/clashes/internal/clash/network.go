package clash

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

var ErrSameNetwork = errors.New("someone on the player's network already plays in this clash")

type Network string

func NetworkOf(scope string) Network {
	if scope == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("clashes.network:" + scope))
	return Network(hex.EncodeToString(sum[:]))
}

func (l *Clash) JoinFrom(account AccountID, country Country, level uint32, network Network, rules Rules) error {
	if l.state.Kind != KindTest && network != "" && l.seat(account) < 0 {
		for _, player := range l.state.Players {
			if player.Network == network {
				return ErrSameNetwork
			}
		}
	}
	if err := l.Join(account, country, level, rules); err != nil {
		return err
	}
	l.SeatOn(account, network)
	return nil
}

func (l *Clash) SeatOn(account AccountID, network Network) {
	if i := l.seat(account); i >= 0 && l.state.Players[i].Network == "" {
		l.state.Players[i].Network = network
	}
}
