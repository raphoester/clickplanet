package cpbootstrap_test

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
)

func publicHandlerModule(name, pattern string) cpbootstrap.Module {
	return newModule(name, func(props cpbootstrap.Props) error {
		return props.HTTP.Handle(pattern, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "served by "+name)
		}))
	})
}

func TestAPlainHandlerIsServedOnThePublicListenerAloneWithNoCORS(t *testing.T) {
	public, admin := listen(t), listen(t)
	server := cpbootstrap.ServerConfig{
		BindAddress:      public.Addr().String(),
		AdminBindAddress: admin.Addr().String(),
		AllowedOrigin:    "https://clickplanet.lol",
	}

	serveBehind(t, server, headerGate(), []net.Listener{public, admin}, func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
			"http://"+server.BindAddress+"/promo/unsubscribe", nil)
		require.NoError(t, err)
		req.Header.Set("Origin", "https://clickplanet.lol")
		req.Close = true
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())

		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "served by promo", string(body))
		assert.Empty(t, res.Header.Get("Access-Control-Allow-Origin"), "no page calls it")
		assert.Empty(t, res.Header.Get("X-Server-Boot"), "no page reads it")

		status, _, _ := get(t, "http://"+server.AdminBindAddress+"/promo/unsubscribe")
		assert.Equal(t, http.StatusNotFound, status, "not on the admin listener")
	}, publicHandlerModule("promo", "/promo/unsubscribe"))
}

func TestTwoModulesClaimingOnePublicPatternRefuseTheBoot(t *testing.T) {
	public := listen(t)

	err := cpbootstrap.RunOn(t.Context(), cpbootstrap.Options{
		Server: cpbootstrap.ServerConfig{BindAddress: public.Addr().String()},
		Logger: slog.New(slog.DiscardHandler),
		Modules: []cpbootstrap.Module{
			publicHandlerModule("promo", "/promo/unsubscribe"), publicHandlerModule("shop", "/promo/unsubscribe"),
		},
	}, public)

	require.ErrorContains(t, err, "on the public listener, which promo already serves")
}

func TestAPublicPatternThatConflictsWithAServiceRefusesTheBoot(t *testing.T) {
	public := listen(t)
	service := newModule("planet", func(props cpbootstrap.Props) error {
		return props.RPC.Mount(mountOn("/planet.v1.ClickService/"))
	})

	err := cpbootstrap.RunOn(t.Context(), cpbootstrap.Options{
		Server:  cpbootstrap.ServerConfig{BindAddress: public.Addr().String()},
		Logger:  slog.New(slog.DiscardHandler),
		Modules: []cpbootstrap.Module{service, publicHandlerModule("promo", "/planet.v1.ClickService/")},
	}, public)

	require.ErrorContains(t, err, "cannot serve \"/planet.v1.ClickService/\" on the public listener")
}
