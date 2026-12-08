package samples_test

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/letterhead/internal/samples"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

func TestEveryShapeIsWrittenAsHTMLAndTextAndSentToTheOneAddress(t *testing.T) {
	all, err := samples.All()
	require.NoError(t, err)
	folder := t.TempDir()

	files, err := samples.Write(folder, all)
	require.NoError(t, err)
	var logs bytes.Buffer
	ids, err := samples.Send(t.Context(), cpmail.NewLog(slog.New(slog.NewTextHandler(&logs, nil))),
		cpmail.Named{Address: "support@example.com"}, "owner@example.com", all)
	require.NoError(t, err)

	assert.Len(t, files, 2*6)
	assert.Len(t, ids, 6)
	html, err := os.ReadFile(filepath.Join(folder, "card-sale-several.html")) //nolint:gosec // the test's own folder.
	require.NoError(t, err)
	assert.Contains(t, string(html), "and 2 more")
	assert.Contains(t, logs.String(), `subject="[letterhead] Your ClickPlanet code: 482913"`)
}
