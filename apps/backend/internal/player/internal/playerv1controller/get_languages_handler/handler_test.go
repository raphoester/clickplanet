package get_languages_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/get_languages_handler"
)

const adaID = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

type stubQuery struct {
	asked [][]players.AccountID
}

func (s *stubQuery) Languages(_ context.Context, accounts []players.AccountID) (*playerv1.GetLanguagesResponse, error) {
	s.asked = append(s.asked, accounts)
	return &playerv1.GetLanguagesResponse{Languages: []*playerv1.AccountLanguage{
		{AccountId: adaID, Language: &playerv1.Language{Tag: "fr", Picked: true}},
	}}, nil
}

func TestTheLanguagesAreTheQuerysForTheAccountsAsked(t *testing.T) {
	query := &stubQuery{}

	res, err := get_languages_handler.New(query).GetLanguages(t.Context(),
		connect.NewRequest(&playerv1.GetLanguagesRequest{AccountIds: []string{adaID}}))

	require.NoError(t, err)
	assert.Equal(t, "fr", res.Msg.GetLanguages()[0].GetLanguage().GetTag())
	ada, err := players.AccountIDOf(adaID)
	require.NoError(t, err)
	assert.Equal(t, [][]players.AccountID{{ada}}, query.asked)
}

func TestAnIDThatIsNotAnAccountIsInvalidArgumentAndReadsNothing(t *testing.T) {
	query := &stubQuery{}

	_, err := get_languages_handler.New(query).GetLanguages(t.Context(),
		connect.NewRequest(&playerv1.GetLanguagesRequest{AccountIds: []string{adaID, "ada"}}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, query.asked)
}
