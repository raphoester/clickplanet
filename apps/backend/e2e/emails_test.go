package e2e_test

import (
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1/promov1connect"
)

// A signed-in player says no on the page, its mail's link turns the mails back on with no token, and the mailbox's
// one-click POST stops them again. Once its player asks it deleted, promo hears it leaving, and once the purge forgets
// it, promo keeps nothing of it.
func (s *testSuite) TestAPlayersNoIsPromosAndItsMailsLinksNeedNoToken() {
	t := s.T()
	ctx := t.Context()
	player := s.game.namedPlayer(t, "google-emails", "Mailed")
	account := player.account()
	emails := promov1connect.NewEmailServiceClient(http.DefaultClient, s.game.baseURL)
	on := func() bool {
		req := connect.NewRequest(&promov1.GetEmailsRequest{})
		player.send(req.Header())
		res, err := emails.GetEmails(ctx, req)
		require.NoError(t, err)
		return res.Msg.GetOn()
	}

	assert.True(t, on(), "no row means in")
	set := connect.NewRequest(&promov1.SetEmailsRequest{On: false})
	player.send(set.Header())
	_, err := emails.SetEmails(ctx, set)
	require.NoError(t, err)
	assert.False(t, on())

	_, err = emails.SetEmails(ctx, connect.NewRequest(&promov1.SetEmailsRequest{On: true}))
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err), "the caller's own needs its token")

	// The mails draw the keys: written as they will.
	const key = "0123456789abcdef0123456789abcdef"
	promo := s.game.schema(t, "promo")
	_, err = promo.On(ctx).ExecContext(ctx, `INSERT INTO keys (account_id, key, drawn_at) VALUES ($1, $2, now())`, account, key)
	require.NoError(t, err)

	_, err = emails.ResumeEmails(ctx, connect.NewRequest(&promov1.ResumeEmailsRequest{Key: key}))
	require.NoError(t, err)
	assert.True(t, on(), "the page's Turn them back on")

	post, err := http.NewRequestWithContext(ctx, http.MethodPost, s.game.baseURL+"/promo/unsubscribe?k="+key,
		strings.NewReader("List-Unsubscribe=One-Click"))
	require.NoError(t, err)
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(post)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.False(t, on(), "the mailbox's one-click, on the public listener")

	kept := func(c *assert.CollectT, table string) bool {
		var found bool
		require.NoError(c, promo.On(ctx).QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM `+table+` WHERE account_id = $1)`, account).Scan(&found))
		return found
	}
	player.deleteAccount()
	assert.EventuallyWithT(t, func(c *assert.CollectT) {
		var leaving bool
		require.NoError(c, promo.On(ctx).QueryRowContext(ctx,
			`SELECT leaving FROM departures WHERE account_id = $1`, account).Scan(&leaving))
		assert.True(c, leaving)
	}, deletionGrace, 20*time.Millisecond, "player's outbox tells promo of the request")
	assert.EventuallyWithT(t, func(c *assert.CollectT) {
		for _, table := range []string{"optouts", "keys", "departures"} {
			assert.False(c, kept(c, table), table)
		}
	}, deletionGrace+5*time.Second, 20*time.Millisecond, "the purge forgets it, and promo with it")
}
