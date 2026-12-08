package get_account_takes_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_account_takes_handler"
)

const (
	ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	bob = "5a0c2f1e-7d3b-4c8a-9e6f-1b2d3c4e5f60"
)

type asked struct {
	accounts []ledger.AccountID
	before   map[ledger.AccountID]ledger.Position
}

type stubQuery struct {
	answer *planetv1.GetAccountTakesResponse
	asked  []asked
}

func (s *stubQuery) TakesBefore(
	_ context.Context, accounts []ledger.AccountID, before map[ledger.AccountID]ledger.Position,
) (*planetv1.GetAccountTakesResponse, error) {
	s.asked = append(s.asked, asked{accounts: accounts, before: before})
	return s.answer, nil
}

func ask(t *testing.T, query *stubQuery, bounds ...*planetv1.AccountBound) (*connect.Response[planetv1.GetAccountTakesResponse], error) {
	t.Helper()

	return get_account_takes_handler.New(query).GetAccountTakes(t.Context(), //nolint:wrapcheck // the test reads the handler's own error.
		connect.NewRequest(&planetv1.GetAccountTakesRequest{Accounts: bounds}))
}

func id(t *testing.T, account string) ledger.AccountID {
	t.Helper()

	parsed, err := ledger.AccountIDOf(account)
	require.NoError(t, err)
	return parsed
}

func TestEachAccountIsReadBeforeItsBoundAndOneWithNoneToTheEnd(t *testing.T) {
	query := &stubQuery{answer: &planetv1.GetAccountTakesResponse{End: 42}}

	res, err := ask(t, query, &planetv1.AccountBound{AccountId: ada, Before: proto.Uint64(7)}, &planetv1.AccountBound{AccountId: bob})

	require.NoError(t, err)
	assert.True(t, proto.Equal(query.answer, res.Msg))
	assert.Equal(t, []asked{{
		accounts: []ledger.AccountID{id(t, ada), id(t, bob)},
		before:   map[ledger.AccountID]ledger.Position{id(t, ada): 7},
	}}, query.asked)
}

func TestAnIDThatIsNotAnAccountIsInvalidAndReadsNothing(t *testing.T) {
	query := &stubQuery{}

	for _, account := range []string{"", "nope", "00000000-0000-0000-0000-000000000000"} {
		_, err := ask(t, query, &planetv1.AccountBound{AccountId: ada}, &planetv1.AccountBound{AccountId: account})

		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), "%q", account)
	}
	assert.Empty(t, query.asked)
}

func TestMoreThanAPageOfAccountsIsInvalidAndReadsNothing(t *testing.T) {
	query := &stubQuery{}
	bounds := make([]*planetv1.AccountBound, get_account_takes_handler.MaxAccounts+1)
	for i := range bounds {
		bounds[i] = &planetv1.AccountBound{AccountId: ada}
	}

	_, err := ask(t, query, bounds...)

	require.ErrorIs(t, err, get_account_takes_handler.ErrTooManyAccounts)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, query.asked)
}
