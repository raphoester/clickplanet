package clashmessage_test

import (
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

func refusalOf(t *testing.T, err error) (*connect.Error, *clashesv1.ClashRefusal) {
	t.Helper()
	var refused *connect.Error
	require.ErrorAs(t, err, &refused)
	if len(refused.Details()) == 0 {
		return refused, nil
	}
	require.Len(t, refused.Details(), 1)
	detail, err := refused.Details()[0].Value()
	require.NoError(t, err)
	refusal, isRefusal := detail.(*clashesv1.ClashRefusal)
	require.True(t, isRefusal)
	return refused, refusal
}

func TestARefusalThePageNamesCarriesItsReasonAndKeepsItsCode(t *testing.T) {
	for _, tc := range []struct {
		err    error
		code   connect.Code
		reason clashesv1.ClashRefusalReason
	}{
		{clash.ErrDailyLimit, connect.CodeResourceExhausted, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_DAILY_LIMIT},
		{clash.ErrCountryFull, connect.CodeResourceExhausted, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_FULL},
		{clash.ErrTooManyCountries, connect.CodeResourceExhausted, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_FULL},
		{clash.ErrKicked, connect.CodePermissionDenied, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_KICKED},
		{clash.ErrNotOpen, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NOT_OPEN},
		{clash.ErrOver, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NOT_OPEN},
		{clash.ErrLevel, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_MAY_NOT_ORGANISE},
		{clash.ErrRegion, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_MAY_NOT_ORGANISE},
		{clash.ErrNoFlag, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NO_FLAG},
		{clash.ErrBusy, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_BUSY},
		{clash.ErrOtherBoard, connect.CodeInvalidArgument, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_MAP_CHANGED},
		{clash.ErrShortBet, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_SHORT_BET},
		{clash.ErrNotReady, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NOT_READY},
		{clash.ErrUnevenTeams, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_TEAMS_NOT_FULL},
		{clash.ErrTooFewCountries, connect.CodeFailedPrecondition, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_TEAMS_NOT_FULL},
		{clash.ErrGameRefused, connect.CodeInvalidArgument, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_GAME_NOT_OFFERED},
		{clash.ErrSeatsTaken, connect.CodeInvalidArgument, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_SEATS_TAKEN},
	} {
		t.Run(tc.err.Error(), func(t *testing.T) {
			refused, refusal := refusalOf(t, clashmessage.ToConnect(fmt.Errorf("wrapped: %w", tc.err)))

			assert.Equal(t, tc.code, refused.Code())
			require.NotNil(t, refusal)
			assert.Equal(t, tc.reason, refusal.GetReason())
		})
	}
}

func TestARefusalItsCodeSaysAloneCarriesNoReason(t *testing.T) {
	for _, err := range []error{clash.ErrNotFound, clash.ErrInvalidBet, clash.ErrNotOrganiser, clash.ErrNotOver} {
		_, refusal := refusalOf(t, clashmessage.ToConnect(err))

		assert.Nil(t, refusal, err.Error())
	}
}

func TestChangingAFixedBuyInFailsThePrecondition(t *testing.T) {
	refused, _ := refusalOf(t, clashmessage.ToConnect(clash.ErrFixedBuyIn))
	assert.Equal(t, connect.CodeFailedPrecondition, refused.Code())
}

func TestAnyOtherErrorIsNoRefusal(t *testing.T) {
	err := errors.New("postgres is down")

	assert.Equal(t, err, clashmessage.ToConnect(err))
}
