package get_allegiance_of_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_of_handler"
)

const ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

type sides map[string]clicks.Support

func (s sides) SupportOf(account string) clicks.Support { return s[account] }

func TestActiveFlagIsSharedAcrossModulesWithoutReadingTheReturningCountry(t *testing.T) {
	q := &stubQuery{answer: &planetv1.GetAllegianceResponse{Allegiance: &planetv1.Allegiance{CountryId: "fr"}}}
	h := get_allegiance_of_handler.New(q)
	pledges := sides{ada: {Opening: clicks.MapVersion{Epoch: 8}, Flag: "void", Supporting: true}}
	h.Support = pledges
	read := func(temporaryOnly bool) *planetv1.Allegiance {
		t.Helper()
		res, err := h.GetAllegianceOf(t.Context(), connect.NewRequest(&planetv1.GetAllegianceOfRequest{AccountId: ada, TemporaryOnly: temporaryOnly}))
		require.NoError(t, err)
		return res.Msg.GetAllegiance()
	}
	require.Equal(t, "void", read(false).GetCountryId())
	require.True(t, read(true).GetPolicy().GetNoMissions())
	require.True(t, read(false).GetPolicy().GetNoStakes())
	delete(pledges, ada)
	require.Nil(t, read(true))
	require.Empty(t, q.asked)
	require.Equal(t, "fr", read(false).GetCountryId())
	require.Len(t, q.asked, 1)
}

func TestAPledgeDuringTheCountryLookupWinsOverTheStoredFlag(t *testing.T) {
	pledges := sides{}
	q := &stubQuery{answer: &planetv1.GetAllegianceResponse{Allegiance: &planetv1.Allegiance{CountryId: "ie"}}}
	q.onRead = func() {
		pledges[ada] = clicks.Support{Opening: clicks.MapVersion{Epoch: 5}, Flag: "void", Supporting: true}
	}
	h := get_allegiance_of_handler.New(q)
	h.Support = pledges
	got, err := h.GetAllegianceOf(t.Context(), connect.NewRequest(&planetv1.GetAllegianceOfRequest{AccountId: ada}))
	require.NoError(t, err)
	require.Equal(t, "void", got.Msg.GetAllegiance().GetCountryId())
}

type stubQuery struct {
	onRead func()
	answer *planetv1.GetAllegianceResponse
	err    error
	asked  []allegiances.Account
}

func (s *stubQuery) Allegiance(_ context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error) {
	s.asked = append(s.asked, account)
	if s.onRead != nil {
		s.onRead()
	}
	return s.answer, s.err
}

func ask(t *testing.T, query *stubQuery, account string) (*connect.Response[planetv1.GetAllegianceOfResponse], error) {
	t.Helper()

	return get_allegiance_of_handler.New(query).GetAllegianceOf(t.Context(), //nolint:wrapcheck // the test reads the handler's own error.
		connect.NewRequest(&planetv1.GetAllegianceOfRequest{AccountId: account}))
}

func TestTheAccountsAllegianceIsTheQuerys(t *testing.T) {
	query := &stubQuery{answer: &planetv1.GetAllegianceResponse{Allegiance: &planetv1.Allegiance{CountryId: "fr"}}}

	res, err := ask(t, query, ada)

	require.NoError(t, err)
	assert.True(t, proto.Equal(&planetv1.Allegiance{CountryId: "fr"}, res.Msg.GetAllegiance()))
	assert.Equal(t, []allegiances.Account{ada}, query.asked)
}

func TestAnAccountWithNoFlagHasNoAllegiance(t *testing.T) {
	res, err := ask(t, &stubQuery{answer: &planetv1.GetAllegianceResponse{}}, ada)

	require.NoError(t, err)
	assert.Nil(t, res.Msg.GetAllegiance())
}

func TestAnIDThatIsNotAnAccountIsInvalidAndReadsNothing(t *testing.T) {
	query := &stubQuery{}

	for _, account := range []string{"", "nope", "00000000-0000-0000-0000-000000000000"} {
		_, err := ask(t, query, account)

		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), "%q", account)
	}
	assert.Empty(t, query.asked)
}
