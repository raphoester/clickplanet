package e2e_test

import (
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1/promov1connect"
)

// A player's flag approved three hours ago and never paid for is mailed at the next round, by the scenario promo's
// migration seeds: promo asks flags for the flags that wait, the shop for its sale, player for the account's address
// and language, and keeps the mail before it sends it. The operator reads it, and the page tells promo that its link
// was opened, with no token. The operator then reads the Stripe page the visit opened, which promo asks the shop.
func (s *testSuite) TestAFlagWaitingIsMailedAndItsFirstClickKept() {
	t := s.T()
	ctx := t.Context()
	player := s.game.newPlayer(t)
	player.linkMailbox("google-flag-waiting", "flag-waiting@example.com")
	require.NoError(t, player.setName("Mailtopian"))
	account := player.account()

	// A submission is uploaded, drawn again and judged before an approval: written here as the approval leaves it.
	submission := uuid.New()
	_, err := s.game.schema(t, "flags").On(ctx).ExecContext(ctx, `
		INSERT INTO submissions (id, account_id, flag, name, pin_latitude, pin_longitude, picture_hash, picture_width,
			picture_height, picture_stretch, picture_focus_x, picture_focus_y, picture_other_colors, picture_held,
			state, submitted_at, decided_at)
		VALUES ($1, $2, '', 'Mailtopia', 48.1, -1.7, $3, 300, 200, false, 0.5, 0.5, 3, false, 'approved',
			now() - interval '3 hours', now() - interval '3 hours')
	`, submission, account, strings.Repeat("ab", 32))
	require.NoError(t, err)

	operator := promov1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	since := timestamppb.New(time.Now().Add(-time.Hour))
	var mail *promov1.Mailing
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		listed, err := operator.ListMailings(ctx, connect.NewRequest(&promov1.ListMailingsRequest{Since: since}))
		require.NoError(c, err)
		for _, mailing := range listed.Msg.GetMailings() {
			if mailing.GetAccountId() == account {
				mail = mailing
			}
		}
		require.NotNil(c, mail)
		assert.Equal(c, promov1.MailOutcome_MAIL_OUTCOME_SENT, mail.GetOutcome())
	}, 10*time.Second, 50*time.Millisecond, "the round mails the step due an hour ago")
	assert.Equal(t, "flag-waiting", mail.GetScenario())
	assert.Equal(t, uint32(1), mail.GetStep())
	assert.Equal(t, promov1.MailVersionKind_MAIL_VERSION_KIND_ONE, mail.GetVersion())
	require.Len(t, mail.GetItems(), 1)
	assert.Equal(t, submission.String(), mail.GetItems()[0].GetId())
	assert.Equal(t, "Mailtopia", mail.GetItems()[0].GetName())

	emails := promov1connect.NewEmailServiceClient(http.DefaultClient, s.game.baseURL)
	_, err = emails.MailClicked(ctx, connect.NewRequest(&promov1.MailClickedRequest{MailId: mail.GetId()}))
	require.NoError(t, err)

	// The stack uses a fake provider, so no Stripe page opens: written here as CreateCheckout keeps one with the visit's source.
	_, err = s.game.schema(t, "shop").On(ctx).ExecContext(ctx, `
		INSERT INTO checkouts (session_id, target_kind, target, source, opened_at)
		VALUES ($1, 'submission', $2, $3, now())
	`, "cs_"+strings.ReplaceAll(mail.GetId(), "-", ""), submission.String(), "mail:"+mail.GetId())
	require.NoError(t, err)

	listed, err := operator.ListMailings(ctx, connect.NewRequest(&promov1.ListMailingsRequest{Since: since}))
	require.NoError(t, err)
	var read *promov1.Mailing
	for _, mailing := range listed.Msg.GetMailings() {
		if mailing.GetId() == mail.GetId() {
			read = mailing
		}
	}
	require.NotNil(t, read)
	assert.NotNil(t, read.GetClickedAt(), "the page's link, opened")
	assert.Equal(t, uint32(1), read.GetCheckoutsOpened(), "the shop's count, over the internal listener")
	assert.Equal(t, uint32(0), read.GetPaid())
}
