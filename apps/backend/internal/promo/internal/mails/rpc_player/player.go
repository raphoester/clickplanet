// Package rpc_player asks player, in its words, where and in what language to write to an account: promo never
// speaks auth's language.
package rpc_player

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

type Player interface {
	GetEmail(context.Context, *connect.Request[playerv1.GetEmailRequest]) (*connect.Response[playerv1.GetEmailResponse], error)
	GetLanguages(
		context.Context, *connect.Request[playerv1.GetLanguagesRequest],
	) (*connect.Response[playerv1.GetLanguagesResponse], error)
}

func New(player Player) Addressees {
	return Addressees{player: player}
}

type Addressees struct {
	player Player
}

// Email is the address player would write to the account at; false for none, a guest's.
func (a Addressees) Email(ctx context.Context, account accounts.AccountID) (cpmail.Address, bool, error) {
	answer, err := a.player.GetEmail(ctx, connect.NewRequest(&playerv1.GetEmailRequest{AccountId: account.String()}))
	if err != nil {
		return "", false, fmt.Errorf("failed to ask player for the account's address: %w", err)
	}
	if answer.Msg.Email == nil {
		return "", false, nil
	}
	address, err := cpmail.AddressOf(answer.Msg.GetEmail())
	if err != nil {
		return "", false, fmt.Errorf("player answered no address it could write to: %w", err)
	}
	return address, true, nil
}

// Languages is the language each account reads the game in; one that keeps none is left out.
func (a Addressees) Languages(
	ctx context.Context, asked []accounts.AccountID,
) (map[accounts.AccountID]scenarios.Tag, error) {
	ids := make([]string, 0, len(asked))
	for _, account := range asked {
		ids = append(ids, account.String())
	}
	answer, err := a.player.GetLanguages(ctx, connect.NewRequest(&playerv1.GetLanguagesRequest{AccountIds: ids}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask player for the accounts' languages: %w", err)
	}
	read := make(map[accounts.AccountID]scenarios.Tag, len(answer.Msg.GetLanguages()))
	for _, language := range answer.Msg.GetLanguages() {
		account, err := uuid.Parse(language.GetAccountId())
		if err != nil {
			return nil, fmt.Errorf("player answered a language for %q: %w", language.GetAccountId(), err)
		}
		read[accounts.AccountID(account)] = scenarios.Tag(language.GetLanguage().GetTag())
	}
	return read, nil
}
