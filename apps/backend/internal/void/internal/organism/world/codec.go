package world

import (
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcheckpoint"
)

// This format also reads the private rows from before the module split.
// The private schema version travels in State.Format.
func Encode(s *State) ([]byte, error) {
	data, err := cpcheckpoint.Encode("", s)
	if err != nil {
		return nil, fmt.Errorf("encode world state: %w", err)
	}
	return data, nil
}

func Decode(data []byte) (State, error) {
	var s State
	if err := cpcheckpoint.Decode(data, &s); err != nil {
		return State{}, fmt.Errorf("decode world state: %w", err)
	}
	return s, nil
}
