package webpush_pusher_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/webpush_pusher"
)

func generated(t *testing.T) webpush_pusher.VAPID {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	require.NoError(t, err)
	keys, err := webpush_pusher.VAPIDOf(base64.RawURLEncoding.EncodeToString(key.Bytes()))
	require.NoError(t, err)
	return keys
}

func TestThePublicKeyIsDerivedFromThePrivateOne(t *testing.T) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	require.NoError(t, err)

	keys, err := webpush_pusher.VAPIDOf(base64.RawURLEncoding.EncodeToString(key.Bytes()) + "\n")

	require.NoError(t, err)
	assert.Equal(t, base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), keys.Public)

	for _, wrong := range []string{"", "not base64!", base64.RawURLEncoding.EncodeToString([]byte("short"))} {
		_, err := webpush_pusher.VAPIDOf(wrong)
		require.ErrorIs(t, err, webpush_pusher.ErrInvalidKey, wrong)
	}
}

// A browser's own keys: the pusher encrypts the payload for them.
func browserKeys(t *testing.T) push.Keys {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	require.NoError(t, err)
	secret := make([]byte, 16)
	_, err = rand.Read(secret)
	require.NoError(t, err)
	return push.Keys{
		P256dh: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(secret),
	}
}

// The push service's host is one the rules know; the test client sends it to the httptest server.
type toServer struct{ server *httptest.Server }

func (s toServer) RoundTrip(req *http.Request) (*http.Response, error) {
	target, _ := url.Parse(s.server.URL)
	req.URL.Scheme, req.URL.Host = target.Scheme, target.Host
	return s.server.Client().Transport.RoundTrip(req) //nolint:wrapcheck // the test server's own answer.
}

func TestAnAlertIsSentWithItsTTLAndUrgency(t *testing.T) {
	var got *http.Request
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	subscription, err := push.Subscribe(push.SubscriptionID{15: 1}, push.AccountID{15: 1}, push.Browser{
		Endpoint: "https://fcm.googleapis.com/fcm/send/a", Keys: browserKeys(t), Device: push.DeviceAndroid, Language: "fr",
	}, "ie", time.Now())
	require.NoError(t, err)
	keys := generated(t)

	err = webpush_pusher.New(keys, "https://clickplanet.lol", &http.Client{Transport: toServer{server}}).
		Push(t.Context(), subscription, []byte(`{"kind":"attack"}`))

	require.NoError(t, err)
	assert.Equal(t, "/fcm/send/a", got.URL.Path)
	assert.Equal(t, "600", got.Header.Get("TTL"))
	assert.Equal(t, "high", got.Header.Get("Urgency"))
	assert.Equal(t, "aes128gcm", got.Header.Get("Content-Encoding"))
	assert.Contains(t, got.Header.Get("Authorization"), "k="+keys.Public)
}

func TestAMailtoSubjectIsSignedOnce(t *testing.T) {
	var got *http.Request
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	subscription, err := push.Subscribe(push.SubscriptionID{15: 1}, push.AccountID{15: 1}, push.Browser{
		Endpoint: "https://web.push.apple.com/a", Keys: browserKeys(t), Device: push.DeviceIPhone, Language: "en",
	}, "ie", time.Now())
	require.NoError(t, err)

	err = webpush_pusher.New(generated(t), "mailto:ops@clickplanet.lol", &http.Client{Transport: toServer{server}}).
		Push(t.Context(), subscription, []byte(`{"kind":"attack"}`))

	require.NoError(t, err)
	token := strings.TrimPrefix(strings.Split(got.Header.Get("Authorization"), ",")[0], "vapid t=")
	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	claims, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)
	var signed struct {
		Sub string `json:"sub"`
	}
	require.NoError(t, json.Unmarshal(claims, &signed))
	assert.Equal(t, "mailto:ops@clickplanet.lol", signed.Sub)
}

func TestAnAnswerSaysWhatToDo(t *testing.T) {
	for status, want := range map[int]error{
		http.StatusNotFound:           push.ErrGone,
		http.StatusGone:               push.ErrGone,
		http.StatusBadRequest:         webpush_pusher.ErrRefused,
		http.StatusTooManyRequests:    nil,
		http.StatusServiceUnavailable: nil,
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		subscription, err := push.Subscribe(push.SubscriptionID{15: 1}, push.AccountID{15: 1}, push.Browser{
			Endpoint: "https://fcm.googleapis.com/fcm/send/secret-token", Keys: browserKeys(t), Device: push.DeviceAndroid,
			Language: "fr",
		}, "ie", time.Now())
		require.NoError(t, err)

		err = webpush_pusher.New(generated(t), "https://clickplanet.lol", &http.Client{Transport: toServer{server}}).
			Push(t.Context(), subscription, []byte(`{}`))
		server.Close()

		require.Error(t, err, status)
		if want != nil {
			require.ErrorIs(t, err, want, status)
		} else {
			assert.NotErrorIs(t, err, push.ErrGone, status)
		}
		assert.NotContains(t, err.Error(), "secret-token", "the endpoint is in no error")
	}
}
