package anonymize_push_asks_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/inmemory_ask_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/usecases/anonymize_push_asks_usecase"
)

var (
	at  = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	ada = pushasks.AccountID{15: 1}
	bob = pushasks.AccountID{15: 2}
)

func TestTheAccountsStepsKeepTheirAnswerAndLoseTheirAccount(t *testing.T) {
	store := inmemory_ask_store.New()
	kept := pushasks.Snapshot{ID: pushasks.AskID{15: 3}, Account: bob, Step: pushasks.StepShown, Device: pushasks.DeviceDesktop, At: at}
	store.Seed(
		pushasks.Snapshot{ID: pushasks.AskID{15: 1}, Account: ada, Step: pushasks.StepShown, Device: pushasks.DeviceAndroid, At: at},
		pushasks.Snapshot{ID: pushasks.AskID{15: 2}, Account: ada, Step: pushasks.StepYes, Device: pushasks.DeviceAndroid, At: at},
		kept,
	)

	require.NoError(t, anonymize_push_asks_usecase.New(store).Execute(t.Context(), ada))

	assert.ElementsMatch(t, []pushasks.Snapshot{
		{ID: pushasks.AskID{15: 1}, Step: pushasks.StepShown, Device: pushasks.DeviceAndroid, At: at},
		{ID: pushasks.AskID{15: 2}, Step: pushasks.StepYes, Device: pushasks.DeviceAndroid, At: at},
		kept,
	}, store.Kept())
}
