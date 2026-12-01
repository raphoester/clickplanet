package rpc_player_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/rpc_player"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

var (
	ada = accounts.AccountID{15: 1}
	bob = accounts.AccountID{15: 2}
)

type player struct{}

func (player) GetEmail(
	_ context.Context, req *connect.Request[playerv1.GetEmailRequest],
) (*connect.Response[playerv1.GetEmailResponse], error) {
	if req.Msg.GetAccountId() != ada.String() {
		return connect.NewResponse(&playerv1.GetEmailResponse{}), nil
	}
	email := "ada@example.com"
	return connect.NewResponse(&playerv1.GetEmailResponse{Email: &email}), nil
}

func (player) GetLanguages(
	context.Context, *connect.Request[playerv1.GetLanguagesRequest],
) (*connect.Response[playerv1.GetLanguagesResponse], error) {
	return connect.NewResponse(&playerv1.GetLanguagesResponse{Languages: []*playerv1.AccountLanguage{
		{AccountId: ada.String(), Language: &playerv1.Language{Tag: "pt-BR", Picked: true}},
	}}), nil
}

func TestTheAddressAndTheLanguageArePlayers(t *testing.T) {
	addressees := rpc_player.New(player{})

	address, ok, err := addressees.Email(t.Context(), ada)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, cpmail.Address("ada@example.com"), address)
	_, ok, err = addressees.Email(t.Context(), bob)
	require.NoError(t, err)
	assert.False(t, ok, "a guest holds none")

	languages, err := addressees.Languages(t.Context(), []accounts.AccountID{ada, bob})
	require.NoError(t, err)
	assert.Equal(t, map[accounts.AccountID]scenarios.Tag{ada: "pt-BR"}, languages, "bob keeps none: English")
}
