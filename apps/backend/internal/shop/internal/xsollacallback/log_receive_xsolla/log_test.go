package log_receive_xsolla_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/xsollacallback/log_receive_xsolla"
)

type receiver struct {
	notice wallet.XsollaNotice
	err    error
}

func (r receiver) ReceiveXsolla(context.Context, []byte, string) (wallet.XsollaNotice, error) {
	return r.notice, r.err
}

func logged(t *testing.T, r receiver) map[string]any {
	t.Helper()
	var out bytes.Buffer
	_, _ = log_receive_xsolla.New(r, slog.New(slog.NewJSONHandler(&out, &slog.HandlerOptions{}))).
		ReceiveXsolla(t.Context(), nil, "signed")
	var line map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &line))
	return line
}

func TestARefusedPaymentAndARefusedRefundTellTheOperatorDifferentThings(t *testing.T) {
	unsettled := fmt.Errorf("%w: %w", wallet.ErrUnsettled, wallet.ErrMismatch)

	payment := logged(t, receiver{notice: wallet.XsollaNotice{Kind: wallet.XsollaPaid, Order: "o1"}, err: unsettled})
	refund := logged(t, receiver{notice: wallet.XsollaNotice{Kind: wallet.XsollaPartialRefund, Order: "o2"}, err: unsettled})

	assert.Equal(t, "ERROR", payment["level"])
	assert.Contains(t, payment["msg"], "refund the buyer")
	assert.Equal(t, "o1", payment["order"])
	assert.Equal(t, "ERROR", refund["level"])
	assert.Contains(t, refund["msg"], "take the order's Shekels back by hand")
	assert.NotContains(t, refund["msg"], "refund the buyer")
	assert.Equal(t, "o2", refund["order"])
}

func TestAnUndatedPartialRefundIsTakenWithAWarning(t *testing.T) {
	line := logged(t, receiver{notice: wallet.XsollaNotice{Kind: wallet.XsollaPartialRefund, Order: "o3", Undated: true}})

	assert.Equal(t, "WARN", line["level"])
	assert.Contains(t, line["msg"], "without its date")
	assert.Equal(t, "o3", line["order"])
}
