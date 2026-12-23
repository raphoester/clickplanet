// Command export writes the shared rehearsal board for the offline client.
// The browser build checks it against its own copy and adds terrain and art.
package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab/terrain"
)

func main() {
	area, err := terrain.Europe()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(area); err != nil {
		log.Fatal(err)
	}
}
