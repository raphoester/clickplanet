package arrows

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

type Kind string

const (
	Calls    Kind = "calls"
	Hears    Kind = "hears"
	Commands Kind = "commands"
	Shared   Kind = "shared"
	Speaks   Kind = "speaks"
)

var Kinds = []Kind{Calls, Hears, Commands, Shared, Speaks}

func (k Kind) Pattern() string {
	switch k {
	case Calls:
		return "call (sync Connect)"
	case Hears:
		return "event (Redis Streams)"
	case Commands:
		return "command (Redis)"
	case Shared:
		return "shared kernel"
	case Speaks:
		return "no known pattern"
	default:
		return string(k)
	}
}

type Arrow struct {
	From  string   `json:"from"`
	To    string   `json:"to"`
	Kind  Kind     `json:"kind"`
	Items []string `json:"items"`
}

func (a Arrow) Name() string {
	return a.From + " → " + a.To
}

type Map struct {
	Modules []string `json:"modules"`
	Arrows  []Arrow  `json:"arrows"`
}

func Decode(r io.Reader) (Map, error) {
	var m Map
	if err := json.NewDecoder(r).Decode(&m); err != nil {
		return Map{}, fmt.Errorf("failed to decode the map: %w", err)
	}
	return m, nil
}

func (m Map) Encoded() ([]byte, error) {
	encoded, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to encode the map: %w", err)
	}
	return encoded, nil
}

func sorted(arrows []Arrow) []Arrow {
	out := slices.Clone(arrows)
	slices.SortFunc(out, compareArrows)
	return out
}
