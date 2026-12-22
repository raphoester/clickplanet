package world

import (
	"bytes"
	"compress/zlib"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
)

// The private checkpoint is trusted, internal database state. Its schema
// version travels in State.Format. Never decode data provided by a client.
// A binary stream avoids building and sorting a JSON key per occupied tile.
// Compress it outside the tiles lock, before the transaction.
func Encode(s *State) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, zlib.BestSpeed)
	if err != nil {
		return nil, fmt.Errorf("create world compressor: %w", err)
	}
	if err = gob.NewEncoder(w).Encode(s); err != nil {
		return nil, fmt.Errorf("encode world state: %w", err)
	}
	if err = w.Close(); err != nil {
		return nil, fmt.Errorf("compress world state: %w", err)
	}
	return buf.Bytes(), nil
}

func Decode(data []byte) (State, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return State{}, fmt.Errorf("open world state: %w", err)
	}
	defer func() { _ = r.Close() }()
	var s State
	dec := gob.NewDecoder(r)
	if err = dec.Decode(&s); err != nil {
		return State{}, fmt.Errorf("read world state: %w", err)
	}
	// Read to EOF to verify the checksum, including truncation after
	// an otherwise complete gob message.
	var extra State
	if err = dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return State{}, errors.New("invalid world state trailer")
	}
	return s, nil
}
