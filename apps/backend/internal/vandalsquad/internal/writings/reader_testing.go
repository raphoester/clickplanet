//go:build testing

package writings

import "github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"

// The reader the squad reads with, on the model the build embeds.
func DefaultReader() Reader {
	letterReader, err := letters.NewReader()
	if err != nil {
		panic(err)
	}
	return NewReader(letterReader, DefaultWords)
}
