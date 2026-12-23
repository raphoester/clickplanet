// Package cpcheckpoint encodes trusted server snapshots as a compressed
// gob. The caller owns the schema, version and optional file signature.
// Never decode a player-supplied payload.
package cpcheckpoint

import (
	"bytes"
	"compress/zlib"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"sync"
)

// BestSpeed's working space is roughly a megabyte. Reuse it across saves,
// without retaining the previous snapshot when the writer goes idle.
var writers sync.Pool

func Encode(signature string, value any) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(signature)
	w, ok := writers.Get().(*zlib.Writer)
	if ok {
		w.Reset(&buf)
	} else {
		var err error
		w, err = zlib.NewWriterLevel(&buf, zlib.BestSpeed)
		if err != nil {
			return nil, fmt.Errorf("open checkpoint compressor: %w", err)
		}
	}
	if err := gob.NewEncoder(w).Encode(value); err != nil {
		return nil, fmt.Errorf("encode checkpoint: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("finish checkpoint: %w", err)
	}
	w.Reset(io.Discard)
	writers.Put(w)
	return buf.Bytes(), nil
}

// Decode takes the bytes after the caller has checked any signature.
func Decode(data []byte, dest any) error {
	src := bytes.NewReader(data)
	r, err := zlib.NewReader(src)
	if err != nil {
		return fmt.Errorf("open checkpoint: %w", err)
	}
	defer func() { _ = r.Close() }()
	dec := gob.NewDecoder(r)
	if err = dec.Decode(dest); err != nil {
		return fmt.Errorf("decode checkpoint: %w", err)
	}
	// Read through the checksum, including truncation after a complete gob.
	var extra struct{}
	if err = dec.Decode(&extra); !errors.Is(err, io.EOF) || src.Len() != 0 {
		return errors.New("invalid checkpoint trailer")
	}
	return nil
}
