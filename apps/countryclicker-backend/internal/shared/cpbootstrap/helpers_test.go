package cpbootstrap_test

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
)

func newModule(name string, build func(cpbootstrap.Props) error) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:       name,
		Enabled:    true,
		DiSequence: func(_ context.Context, props cpbootstrap.Props) error { return build(props) },
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	return listener
}

// Any answer says the server serves: the mux answers 404 to a path no module mounted.
func waitUntilServed(t *testing.T, address string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+address+"/", nil)
	require.NoError(t, err)
	// Pooled, it can come back while the next call dials, leaving a silent spare that holds Shutdown for 5s.
	req.Close = true
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err, "the server never came up")
	require.NoError(t, res.Body.Close())
}
