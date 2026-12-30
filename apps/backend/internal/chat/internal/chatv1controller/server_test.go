package chatv1controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/get_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/send_message_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages/usecases/send_message_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cphttpserver"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipblock"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/stretchr/testify/require"
)

type stubSender struct {
	accounts []messages.AccountID
}

func (s *stubSender) Execute(_ context.Context, in send_message_usecase.In) (messages.Message, error) {
	s.accounts = append(s.accounts, in.Account)
	return messages.Message{}, nil
}

type emptyHistory struct{}

func (emptyHistory) History(context.Context, messages.AccountID, messages.Room) (*chatv1.GetHistoryResponse, error) {
	return &chatv1.GetHistoryResponse{}, nil
}

type stubSubscriber struct{}

func (stubSubscriber) Subscribe(context.Context) (<-chan feed.Update, error) {
	return make(chan feed.Update), nil
}

func startChatServer(t *testing.T, sender *stubSender) (*httptest.Server, *cptime.FixedClock) {
	t.Helper()

	clock := cptime.NewFixedClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", cpratelimit.Config{PerSecond: 1, Burst: 3}, clock)

	blocklist, err := cpipblock.NewDenyList(nil)
	require.NoError(t, err)

	_, public := cpsession.TestKeyPair()
	verifier, err := cpsession.NewVerifier(public)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.Handle(chatv1connect.NewChatServiceHandler(
		ChatService{
			SendMessageHandler: send_message_handler.New(sender),
			GetHistoryHandler:  get_history_handler.New(emptyHistory{}, messages.NewRooms(messages.FakeFlags{}, messages.FakeWriters{})),
			ListenForEventsHandler: listen_for_events_handler.New(listen_for_events_usecase.New(
				stubSubscriber{}, messages.NewRooms(messages.FakeFlags{}, messages.FakeWriters{}), listen_for_events_usecase.DefaultHeartbeat)),
		},
		connect.WithInterceptors(
			cpconnect.NewErrorInterceptor(nil),
			NewBlocklistInterceptor(blocklist),
			NewRateLimitInterceptor(limiter),
			NewSessionInterceptor(keyVerifier{verifier: verifier}, clock),
		),
	))
	mux.Handle(chatv1connect.NewInternalServiceHandler(
		InternalService{SendMessageHandler: send_message_handler.New(sender)},
		connect.WithInterceptors(NewEmoteSenderInterceptor(), NewBlocklistInterceptor(blocklist), NewRateLimitInterceptor(limiter)),
	))

	server := httptest.NewServer(cphttpserver.IPReaderMiddleware(mux))
	t.Cleanup(server.Close)

	return server, clock
}

func sendOnce(server *httptest.Server, ip string) error {
	return sendWithToken(server, ip, "")
}

func sendWithToken(server *httptest.Server, ip string, token string) error {
	req := connect.NewRequest(&chatv1.SendMessageRequest{
		CountryId: "fr",
		Body:      &chatv1.SendMessageRequest_Text{Text: "hello"},
	})
	req.Header().Set("X-Real-IP", ip)
	if token != "" {
		req.Header().Set(cpconnect.SessionHeader, token)
	}

	_, err := chatv1connect.NewChatServiceClient(server.Client(), server.URL).
		SendMessage(context.Background(), req)

	return err
}

func TestAValidTokenNamesTheSendersAccountAndABadOneIsAGuest(t *testing.T) {
	sender := &stubSender{}
	server, clock := startChatServer(t, sender)
	secret, _ := cpsession.TestKeyPair()
	signer, err := cpsession.NewSigner(cpsession.SignerConfig{Enabled: true, Secret: secret, TTL: time.Hour})
	require.NoError(t, err)
	ada := cpsession.AccountID{15: 1}
	token, err := signer.Mint("1.2.3.4", cpsession.Holder{Account: ada, Attested: true}, clock.Now())
	require.NoError(t, err)
	identity, err := signer.Mint("1.2.3.4", cpsession.Holder{Account: ada}, clock.Now())
	require.NoError(t, err)

	require.NoError(t, sendWithToken(server, "1.2.3.4", token.Value))
	require.NoError(t, sendWithToken(server, "1.2.3.4", "forged"), "a bad token is a guest, never a refusal")
	require.NoError(t, sendWithToken(server, "5.6.7.8", token.Value), "a token from another address is a guest")
	require.NoError(t, sendOnce(server, "1.2.3.4"))
	clock.Advance(time.Minute)
	require.NoError(t, sendWithToken(server, "1.2.3.4", identity.Value), "a post needs the Turnstile check, not a name")

	require.Equal(t, []messages.AccountID{ada, cpsession.NoAccount, cpsession.NoAccount, cpsession.NoAccount, cpsession.NoAccount},
		sender.accounts)
}

func TestAnEmoteUsesTheSendersAccountAndTheSameRateLimitAsText(t *testing.T) {
	sender := &stubSender{}
	server, _ := startChatServer(t, sender)
	const ip = "1.2.3.4"
	ada := cpsession.AccountID{15: 1}
	client := chatv1connect.NewInternalServiceClient(server.Client(), server.URL)
	post := func() error {
		_, err := client.PostEmote(t.Context(), connect.NewRequest(&chatv1.PostEmoteRequest{
			AccountId: ada.String(), SourceIp: ip, PackId: "emotes.pl",
			Message: &chatv1.SendMessageRequest{
				CountryId: "fr", Body: &chatv1.SendMessageRequest_Text{Text: "[Polish eagle celebrates!]"},
			},
		}))
		return err //nolint:wrapcheck // the test asserts the Connect status.
	}

	require.NoError(t, post())
	require.NoError(t, sendOnce(server, ip))
	require.NoError(t, sendOnce(server, ip))
	require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(post()))
	require.Equal(t, []messages.AccountID{ada, cpsession.NoAccount, cpsession.NoAccount}, sender.accounts)
}

type keyVerifier struct {
	verifier *cpsession.Verifier
}

func (k keyVerifier) Verify(_ context.Context, token string, ip string, now time.Time) (*cpsession.Claims, error) {
	return k.verifier.Verify(token, ip, now) //nolint:wrapcheck // the key's own verdict.
}
