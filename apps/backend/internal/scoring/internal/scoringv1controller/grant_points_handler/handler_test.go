package grant_points_handler_test

import (
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books/inmemory_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books/usecases/grant_points_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/scoringv1controller/grant_points_handler"
)

var at = time.Date(2026, 10, 28, 20, 0, 0, 0, time.UTC)

func setUp() (grant_points_handler.GrantPointsHandler, *inmemory_grant_store.Store) {
	store := inmemory_grant_store.New()
	return grant_points_handler.New(grant_points_usecase.New(store)), store
}

func grantPoints(id, country string, points uint32) *scoringv1.GrantPointsRequest {
	return &scoringv1.GrantPointsRequest{GrantId: id, Country: country, Points: points, GrantedAt: timestamppb.New(at)}
}

func grant(t *testing.T, handler grant_points_handler.GrantPointsHandler, req *scoringv1.GrantPointsRequest) error {
	t.Helper()
	_, err := handler.GrantPoints(t.Context(), connect.NewRequest(req))
	return err //nolint:wrapcheck // the test reads the code.
}

func TestAGrantCalledTwiceIsKeptOnceAndAnsweredTheSame(t *testing.T) {
	handler, store := setUp()

	require.NoError(t, grant(t, handler, grantPoints("grant", "fr", 2)))
	require.NoError(t, grant(t, handler, grantPoints("grant", "de", 3)))

	kept, err := store.Since(t.Context(), at)
	require.NoError(t, err)
	assert.Equal(t, []books.Grant{{ID: "grant", Country: "fr", Points: 2, At: at}}, kept)
}

func TestGrantsCalledInTheOtherOrderKeepTheSame(t *testing.T) {
	inOrder, inOrderStore := setUp()
	reversed, reversedStore := setUp()

	require.NoError(t, grant(t, inOrder, grantPoints("france", "fr", 2)))
	require.NoError(t, grant(t, inOrder, grantPoints("germany", "de", 3)))
	require.NoError(t, grant(t, reversed, grantPoints("germany", "de", 3)))
	require.NoError(t, grant(t, reversed, grantPoints("france", "fr", 2)))

	want, err := inOrderStore.Since(t.Context(), at)
	require.NoError(t, err)
	got, err := reversedStore.Since(t.Context(), at)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestABadIDOrNoTimeIsInvalid(t *testing.T) {
	handler, store := setUp()

	for _, req := range []*scoringv1.GrantPointsRequest{
		grantPoints("", "fr", 2),
		grantPoints(strings.Repeat("a", 65), "fr", 2),
		{GrantId: "grant", Country: "fr", Points: 2},
	} {
		for range 2 {
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(grant(t, handler, req)), "%v", req)
		}
	}

	kept, err := store.Since(t.Context(), time.Time{})
	require.NoError(t, err)
	assert.Empty(t, kept)
}

func TestAGrantOfNoCountryOrNoPointsIsAFailedPrecondition(t *testing.T) {
	handler, store := setUp()

	for _, req := range []*scoringv1.GrantPointsRequest{grantPoints("grant", "", 2), grantPoints("grant", "fr", 0)} {
		for range 2 {
			assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(grant(t, handler, req)), "%v", req)
		}
	}

	kept, err := store.Since(t.Context(), time.Time{})
	require.NoError(t, err)
	assert.Empty(t, kept)
}
