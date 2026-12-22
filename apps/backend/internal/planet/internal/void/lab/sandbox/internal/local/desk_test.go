package local

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
)

const (
	host   = "127.0.0.1:18587"
	origin = "http://" + host
)

func call(t *testing.T, h http.Handler, path, body, key string, player *http.Cookie) *http.Response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, origin+path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("Origin", origin)
	if player != nil {
		req.AddCookie(player)
	}
	if key != "" {
		req.Header.Set("X-Void-Operator", key)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Result()
}

type loop struct {
	server http.Handler
	key    string
	cookie *http.Cookie
}

func (l loop) Do(req *http.Request) (*http.Response, error) {
	req.Header.Set("Origin", origin)
	req.Header.Set("X-Void-Operator", l.key)
	if l.cookie != nil {
		req.AddCookie(l.cookie)
	}
	w := httptest.NewRecorder()
	l.server.ServeHTTP(w, req)
	return w.Result(), nil
}

func TestOnlyLocalDeskAndItsFourMethods(t *testing.T) {
	h := handler(host, "desk", Assets{Player: []byte("play")}, rehearsal.New(terrain.Europe))
	for _, tc := range []struct {
		path, key string
		want      int
	}{
		{planetv1connect.AdminServiceGetVoidRehearsalProcedure, "", 403},
		{planetv1connect.AdminServiceGetVoidRehearsalProcedure, "wrong", 403},
		{planetv1connect.ClickServiceGetVoidFrontProcedure, "desk", 401},
		{planetv1connect.AdminServiceSwitchBoardProcedure, "desk", 404},
		{planetv1connect.ClickServiceClickProcedure, "desk", 404},
		{planetv1connect.AdminServiceGetVoidRehearsalProcedure, "desk", 200},
	} {
		resp := call(t, h, tc.path, "{}", tc.key, nil)
		_ = resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("%s got %d", tc.path, resp.StatusCode)
		}
	}
	for _, bad := range []string{"host", "origin"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, origin+planetv1connect.AdminServiceGetVoidRehearsalProcedure, bytes.NewBufferString("{}"))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Void-Operator", "desk")
		if bad == "host" {
			req.Host = "test.invalid"
		} else {
			req.Header.Set("Origin", "https://test.invalid")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 403 {
			t.Fatal(bad, w.Code)
		}
	}
}

func TestLocalWireFromInviteToRelease(t *testing.T) {
	r := rehearsal.New(terrain.Europe)
	h := handler(host, "desk", Assets{Player: []byte("play")}, r)
	admin := planetv1connect.NewAdminServiceClient(loop{server: h, key: "desk"}, origin)
	ctx := t.Context()
	status, err := admin.GetVoidRehearsal(ctx, connect.NewRequest(&planetv1.GetVoidRehearsalRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	start, err := admin.ControlVoidRehearsal(ctx, connect.NewRequest(&planetv1.ControlVoidRehearsalRequest{
		Action: "prepare", Revision: status.Msg.GetEvent().GetRevision(), Players: &planetv1.VoidPlayers{Pattern: "steady", Tactics: "mixed"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	s := start.Msg.GetEvent()
	if !s.GetPaused() || s.GetInvitation() == "" {
		t.Fatal("missing invitation", s)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, origin+"/join", nil))
	res := w.Result()
	defer func() { _ = res.Body.Close() }()
	cookies := res.Cookies()
	if w.Body.String() != "play" || len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatal(w.Code, w.Body.String())
	}
	player := planetv1connect.NewClickServiceClient(loop{server: h, cookie: cookies[0]}, origin)
	req := connect.NewRequest(&planetv1.GetVoidFrontRequest{Invitation: s.GetInvitation()})
	front, err := player.GetVoidFront(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	startCell := front.Msg.GetFront().GetCells()[0]
	if front.Msg.GetFront().GetBalanceTenths() != 600 || r.Read().Joined != 1 {
		t.Fatal("no bank")
	}
	shot, err := player.StrikeVoid(ctx, connect.NewRequest(&planetv1.StrikeVoidRequest{
		Invitation: s.GetInvitation(), Board: "earth-2", TileId: startCell.GetTileId(), Number: 1,
	}))
	if err != nil || shot.Msg.GetAccepted() {
		t.Fatal("paid before the opening", err)
	}
	if _, err := admin.ControlVoidRehearsal(ctx, connect.NewRequest(&planetv1.ControlVoidRehearsalRequest{Action: "stop", Revision: s.GetRevision()})); err != nil {
		t.Fatal(err)
	}
	final, err := player.GetVoidFront(ctx, req)
	if err != nil || final.Msg.GetFront().GetPhase() != "stopped" {
		t.Fatal(err)
	}
	raw := protojson.Format(final.Msg)
	if !json.Valid([]byte(raw)) || bytes.Contains([]byte(raw), []byte(s.GetRevision())) {
		t.Fatalf("player data included operator revision %s", raw)
	}
}
