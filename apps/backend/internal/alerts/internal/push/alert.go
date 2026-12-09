package push

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
)

var ErrGone = errors.New("the push service no longer knows this subscription")

// One attack, for one browser: the facts alone, as JSON. The page writes the alert in the player's language.
type Alert struct {
	Send   SendID
	Attack pings.Attack
}

type payload struct {
	Kind     string   `json:"kind"`
	Send     string   `json:"send"`
	Victim   string   `json:"victim"`
	Attacker string   `json:"attacker"`
	Tiles    int      `json:"tiles"`
	Ground   string   `json:"ground"`
	Lat      *float64 `json:"lat,omitempty"`
	Lon      *float64 `json:"lon,omitempty"`
	Zoom     *float64 `json:"zoom,omitempty"`
}

// Well under the 4 KB a push service takes, with the encryption's own bytes.
const MaxPayload = 1024

func (a Alert) Payload() ([]byte, error) {
	attack := a.Attack
	body := payload{
		Kind: "attack", Send: a.Send.String(), Victim: string(attack.Victim), Attacker: string(attack.Attacker),
		Tiles: attack.Tiles, Ground: string(attack.Ground),
	}
	if view := attack.View; view != (pings.View{}) {
		lat, lon, zoom := rounded(view.Lat, 100), rounded(view.Lon, 100), rounded(view.Zoom, 10)
		body.Lat, body.Lon, body.Zoom = &lat, &lon, &zoom
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to write the alert: %w", err)
	}
	if len(encoded) > MaxPayload {
		return nil, fmt.Errorf("an alert of %d bytes, past %d", len(encoded), MaxPayload)
	}
	return encoded, nil
}

func rounded(value, per float64) float64 {
	return math.Round(value*per) / per
}

// How long a push service keeps an alert for a browser that is off: an attack older than that is old news.
const TTL = 10 * time.Minute
