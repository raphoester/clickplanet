package display

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
)

// Keep every model's result, including failures, in one machine-readable report.
func Evaluations(out io.Writer, results []clips.Evaluation) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return fmt.Errorf("cannot write evaluation JSON: %w", err)
	}
	return nil
}
