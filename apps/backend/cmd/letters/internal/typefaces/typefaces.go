package typefaces

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/gofont/gosmallcapsitalic"
)

// google/fonts at a commit of its own, so the same fonts teach the same network.
const googleFonts = "https://raw.githubusercontent.com/google/fonts/5026800714d07231937d92eb4cceabf06e05d74e/"

// Pixel fonts for the letters painted five or six tiles tall, hands and markers for the rest.
var fetched = []string{
	"ofl/pressstart2p/PressStart2P-Regular.ttf",
	"ofl/silkscreen/Silkscreen-Regular.ttf",
	"ofl/vt323/VT323-Regular.ttf",
	"ofl/pixelifysans/PixelifySans%5Bwght%5D.ttf",
	"apache/permanentmarker/PermanentMarker-Regular.ttf",
	"ofl/patrickhand/PatrickHand-Regular.ttf",
	"ofl/comicneue/ComicNeue-Regular.ttf",
	"ofl/indieflower/IndieFlower-Regular.ttf",
	"ofl/gochihand/GochiHand-Regular.ttf",
	"ofl/kalam/Kalam-Regular.ttf",
	"ofl/opensans/OpenSans%5Bwdth,wght%5D.ttf",
	"ofl/lato/Lato-Regular.ttf",
	"ofl/sourcecodepro/SourceCodePro%5Bwght%5D.ttf",
	"ofl/merriweather/Merriweather%5Bopsz,wdth,wght%5D.ttf",
	"apache/chewy/Chewy-Regular.ttf",
	"ofl/bangers/Bangers-Regular.ttf",
	"ofl/architectsdaughter/ArchitectsDaughter-Regular.ttf",
	"ofl/shadowsintolight/ShadowsIntoLight.ttf",
	"apache/rocksalt/RockSalt-Regular.ttf",
}

var errFetch = errors.New("a font could not be fetched")

// The Go fonts, and the Google fonts, each fetched into the folder once.
func Fetch(ctx context.Context, folder string) ([][]byte, error) {
	fonts := [][]byte{
		goregular.TTF, gobold.TTF, goitalic.TTF, gobolditalic.TTF, gomedium.TTF, gomediumitalic.TTF, gomono.TTF,
		gomonobold.TTF, gomonoitalic.TTF, gomonobolditalic.TTF, gosmallcaps.TTF, gosmallcapsitalic.TTF,
	}
	if err := os.MkdirAll(folder, 0o755); err != nil { //nolint:gosec // public fonts.
		return nil, fmt.Errorf("failed to make the fonts' folder: %w", err)
	}
	client := &http.Client{Timeout: time.Minute}
	for _, name := range fetched {
		raw, err := fetchOnce(ctx, client, filepath.Join(folder, path.Base(name)), googleFonts+name)
		if err != nil {
			return nil, err
		}
		fonts = append(fonts, raw)
	}
	return fonts, nil
}

func fetchOnce(ctx context.Context, client *http.Client, file, url string) ([]byte, error) {
	if raw, err := os.ReadFile(file); err == nil { //nolint:gosec // the operator's own folder.
		return raw, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to ask for %s: %w", url, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s: %w", url, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s answered %s", errFetch, url, response.Status)
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", url, err)
	}
	if err := os.WriteFile(file, raw, 0o644); err != nil { //nolint:gosec // public fonts.
		return nil, fmt.Errorf("failed to keep %s: %w", file, err)
	}
	return raw, nil
}
