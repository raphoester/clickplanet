package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mail struct {
	raw       string
	rejected  []string
	forwarded []string
	refused   error
}

func (m *mail) To() string { return "support+1@clickplanet.lol" }

func (m *mail) Raw() io.ReadCloser { return io.NopCloser(strings.NewReader(m.raw)) }

func (m *mail) RawSize() int { return len(m.raw) }

func (m *mail) SetReject(reason string) error {
	m.rejected = append(m.rejected, reason)
	return nil
}

func (m *mail) Forward(to string) error {
	if m.refused != nil {
		return m.refused
	}
	m.forwarded = append(m.forwarded, to)
	return nil
}

func backend(t *testing.T, status int, seen *http.Request, body *[]byte) Backend {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = *r.Clone(r.Context())
		read, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		*body = read
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	return Backend{
		URL:      server.URL + "/mailroom/replies",
		Secret:   "the-secret",
		Operator: "operator@example.com",
		HTTP:     server.Client(),
	}
}

func TestTheRawMailAndItsRecipientArePostedWithTheSecret(t *testing.T) {
	var seen http.Request
	var body []byte
	sent := &mail{raw: "Message-ID: <1@x>\r\n\r\nHi"}

	require.NoError(t, backend(t, http.StatusAccepted, &seen, &body).Deliver(t.Context(), sent))

	assert.Equal(t, http.MethodPost, seen.Method)
	assert.Equal(t, "/mailroom/replies", seen.URL.Path)
	assert.Equal(t, "Bearer the-secret", seen.Header.Get("Authorization"))
	assert.Equal(t, "message/rfc822", seen.Header.Get("Content-Type"))
	assert.Equal(t, "support+1@clickplanet.lol", seen.Header.Get("X-Envelope-To"))
	assert.Equal(t, int64(len(sent.raw)), seen.ContentLength)
	assert.Equal(t, "Message-ID: <1@x>\r\n\r\nHi", string(body))
	assert.Empty(t, sent.rejected)
	assert.Empty(t, sent.forwarded)
}

func TestAMailTheBackendKeepsInNoNoteGoesToTheOperator(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNoContent} {
		var seen http.Request
		var body []byte
		sent := &mail{raw: "Hi"}

		require.NoError(t, backend(t, status, &seen, &body).Deliver(t.Context(), sent), status)

		assert.Equal(t, []string{"operator@example.com"}, sent.forwarded, status)
	}
}

func TestAStrayMailThatCouldNotBeForwardedFailsSoItComesAgain(t *testing.T) {
	var seen http.Request
	var body []byte

	err := backend(t, http.StatusOK, &seen, &body).Deliver(t.Context(), &mail{raw: "Hi", refused: assert.AnError})

	require.ErrorIs(t, err, assert.AnError)
}

func TestAMailTheBackendDidNotKeepFailsSoItComesAgain(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError, http.StatusBadGateway} {
		var seen http.Request
		var body []byte

		err := backend(t, status, &seen, &body).Deliver(t.Context(), &mail{raw: "Hi"})

		require.Error(t, err, status)
	}
}

func TestAnUnreachableBackendFailsSoTheMailComesAgain(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	err := Backend{URL: server.URL, Secret: "the-secret", HTTP: http.DefaultClient}.Deliver(t.Context(), &mail{raw: "Hi"})

	require.Error(t, err)
}

func TestAMailTheBackendFindsTooLargeIsRejectedForGood(t *testing.T) {
	var seen http.Request
	var body []byte
	sent := &mail{raw: "Hi"}

	require.NoError(t, backend(t, http.StatusRequestEntityTooLarge, &seen, &body).Deliver(t.Context(), sent))

	assert.Equal(t, []string{"This mail is too large."}, sent.rejected)
	assert.Empty(t, sent.forwarded)
}

type streamingMail struct {
	mail
	body io.ReadCloser
}

func (m *streamingMail) Raw() io.ReadCloser { return m.body }

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestTheTransportReadsTheOriginalStreamAndAReadFailureIsTemporary(t *testing.T) {
	sent := &streamingMail{mail: mail{raw: "Hi"}, body: io.NopCloser(iotest.ErrReader(assert.AnError))}
	called := false
	client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		called = true
		defer req.Body.Close()
		assert.Equal(t, sent.body, req.Body)
		_, err := io.Copy(io.Discard, req.Body)
		return nil, err
	})}

	err := (Backend{URL: "https://api.test", HTTP: client}).Deliver(t.Context(), sent)

	require.ErrorIs(t, err, assert.AnError)
	assert.True(t, called)
	assert.Empty(t, sent.forwarded)
	assert.Empty(t, sent.rejected)
}
