package cpbootstrap_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
)

func TestTheListenerServesWhatAModuleCounts(t *testing.T) {
	server := startServer(t, newModule("matches", func(props cpbootstrap.Props) error {
		promauto.With(props.Metrics).NewCounter(prometheus.CounterOpts{Name: "rooms_opened_total", Help: "Rooms"}).Add(3)
		return nil
	}))

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+server.address+"/metrics", nil)
	require.NoError(t, err)
	req.Close = true
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())

	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), "rooms_opened_total 3")
}
