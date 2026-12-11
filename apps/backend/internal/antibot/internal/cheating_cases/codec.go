package cheating_cases

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// A kept take: JSON a reader of the table can open with gzip alone, and a second to the time, as memory keeps it.
type keptTake struct {
	AtUnix int64  `json:"at_unix"`
	Tile   uint32 `json:"tile"`
	Flag   string `json:"flag"`
	Scope  string `json:"scope"`
	Board  string `json:"board"`
}

func EncodedTakes(takes []Take) ([]byte, error) {
	kept := make([]keptTake, len(takes))
	for i, take := range takes {
		kept[i] = keptTake{AtUnix: take.At.Unix(), Tile: take.Tile, Flag: take.Flag, Scope: take.Scope, Board: take.Board}
	}
	var out bytes.Buffer
	zipped, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("failed to compress the takes: %w", err)
	}
	if err := json.NewEncoder(zipped).Encode(kept); err != nil {
		return nil, fmt.Errorf("failed to write the takes: %w", err)
	}
	if err := zipped.Close(); err != nil {
		return nil, fmt.Errorf("failed to compress the takes: %w", err)
	}
	return out.Bytes(), nil
}

func DecodedTakes(encoded []byte) ([]Take, error) {
	zipped, err := gzip.NewReader(bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("failed to open the kept takes: %w", err)
	}
	raw, err := io.ReadAll(zipped)
	if err != nil {
		return nil, fmt.Errorf("failed to open the kept takes: %w", err)
	}
	var kept []keptTake
	if err := json.Unmarshal(raw, &kept); err != nil {
		return nil, fmt.Errorf("failed to read the kept takes: %w", err)
	}
	takes := make([]Take, len(kept))
	for i, take := range kept {
		takes[i] = Take{At: time.Unix(take.AtUnix, 0).UTC(), Tile: take.Tile, Flag: take.Flag, Scope: take.Scope, Board: take.Board}
	}
	return takes, nil
}
