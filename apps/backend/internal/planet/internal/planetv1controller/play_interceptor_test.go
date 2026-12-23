package planetv1controller

import (
	"context"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/allegiance_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type readFlag func() string

type supportFor string

func (s supportFor) SupportOf(account string) clicks.Support {
	return clicks.Support{Supporting: account == string(s)}
}

func TestOnlySupportersLoseFlagPowersAndPrivateDefenceReads(t *testing.T) {
	const supporter = "holder"
	ran := false
	call := NewSupportInterceptor(supportFor(supporter)).WrapUnary(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		ran = true
		return connect.NewResponse(&planetv1.ClickResponse{}), nil
	})
	for _, account := range []string{supporter, "flag"} {
		ctx := cpctx.AddAccountToContext(t.Context(), account)
		for _, procedure := range playProcedures {
			ran = false
			_, err := call(ctx, fakeRequest{spec: connect.Spec{Procedure: procedure}})
			if account == supporter && procedure != planetv1connect.ClickServiceClickProcedure {
				require.Equal(t, connect.CodeAborted, connect.CodeOf(err), procedure)
				require.False(t, ran, procedure)
			} else {
				require.NoError(t, err)
				require.True(t, ran, procedure)
			}
		}
		for _, procedure := range []string{planetv1connect.ClickServiceGetMinesProcedure, planetv1connect.ClickServiceGetTrapsProcedure} {
			ran = false
			res, err := call(ctx, fakeRequest{spec: connect.Spec{Procedure: procedure}})
			require.NoError(t, err)
			require.NotNil(t, res)
			require.Equal(t, account != supporter, ran)
		}
	}
}

func (read readFlag) Played(context.Context, clicks.Payer, string) (string, error) {
	return read(), nil
}

func TestAnOldFlagClickCannotRetakeThePlayersJustMovedTile(t *testing.T) {
	ctx := cpctx.AddIPToContext(t.Context(), "127.0.0.1")
	verifier := validVerifier()
	ada, bob := verifier.valid["good-token"], cpsession.AccountID{15: 2}
	rows := inmemory_tile_storage.NewMemoryPersistence(map[uint32]string{1: "fr", 2: "fr"})
	rows.Hold(1, ada)
	rows.Hold(2, bob)
	clock, played := cptime.SystemClock{}, clicks.NewPlayed()
	tiles := inmemory_tile_storage.New(clicks.OneGround{Ground: clicks.GroundOf(clicks.BordersOf(2))}, played,
		clicks.NoCapitals(), inmemory_tile_storage.Config{}, rows, cpatomic.FakeTransactioner{},
		&inmemory_tile_storage.RecordedPlacements{}, clock, nil)
	require.NoError(t, tiles.Load(ctx, clicks.WorldStage))
	events := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, nil, nil)
	writer := ledger.NewRecording(tiles, clicks.NewClaiming(tiles, func() int { return 1 }, nil), events, clock)
	move := func(account cpsession.AccountID, want error) {
		t.Helper()
		read := clock.Now().Add(time.Nanosecond)
		_, err := tiles.MoveHeld(account, "de", read)
		require.ErrorIs(t, err, want)
	}
	flag := "fr"
	click := allegiance_click.New(click_usecase.New(played, writer, catalog.NewOpenCatalog()), readFlag(func() string {
		if flag == "fr" {
			// A second tab finishes while the first still has the old flag.
			tiles.BeginPlay(ada.String())()
			move(ada, clicks.ErrWorldBusy)
			move(bob, nil)
		}
		return flag
	}))
	play := NewPlayInterceptor(tiles.BeginPlay).WrapUnary(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		out, err := click.Execute(ctx, click_usecase.In{TileID: 1, CountryID: "fr"})
		require.NoError(t, err)
		require.Equal(t, clicks.Unchanged, out.Outcome)
		return connect.NewResponse(&planetv1.ClickResponse{}), nil
	})
	call := NewSessionInterceptor(verifier, clock, prometheus.NewRegistry()).WrapUnary(play)
	req := fakeRequest{spec: connect.Spec{Procedure: planetv1connect.ClickServiceClickProcedure}, header: http.Header{}}
	req.header.Set(cpconnect.SessionHeader, "good-token")
	_, err := call(ctx, req)
	require.NoError(t, err)
	move(ada, nil)
	flag = "de"
	_, err = call(ctx, req)
	require.NoError(t, err)
	require.Zero(t, events.Replay(func(clicks.Stage, ledger.Event) {}))
}
