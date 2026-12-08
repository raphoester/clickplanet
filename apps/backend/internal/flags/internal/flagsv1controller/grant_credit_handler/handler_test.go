package grant_credit_handler_test

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

type answering struct {
	err error
	in  []grant_credit_usecase.In
}

func (a *answering) Execute(_ context.Context, in grant_credit_usecase.In) error {
	a.in = append(a.in, in)
	return a.err
}

func valid() *flagsv1.GrantCreditRequest {
	return &flagsv1.GrantCreditRequest{
		CreditId: "coins:1", AccountId: "00000000-0000-0000-0000-000000000001",
		Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, Source: flagsv1.CreditSource_CREDIT_SOURCE_COINS,
	}
}

func TestTheCreditIsGivenUnderTheCallersId(t *testing.T) {
	useCase := &answering{}
	_, err := grant_credit_handler.New(useCase).GrantCredit(t.Context(), connect.NewRequest(valid()))
	require.NoError(t, err)
	assert.Equal(t, []grant_credit_usecase.In{{
		Credit: "coins:1", Account: catalog.AccountID{15: 1}, Period: grants.Month, Source: credits.Coins,
	}}, useCase.in)
}

func TestWhatDoesNotReadIsInvalid(t *testing.T) {
	for name, change := range map[string]func(*flagsv1.GrantCreditRequest){
		"no id":      func(r *flagsv1.GrantCreditRequest) { r.CreditId = "" },
		"no account": func(r *flagsv1.GrantCreditRequest) { r.AccountId = "" },
		"no period":  func(r *flagsv1.GrantCreditRequest) { r.Period = flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED },
		"no source":  func(r *flagsv1.GrantCreditRequest) { r.Source = flagsv1.CreditSource_CREDIT_SOURCE_UNSPECIFIED },
	} {
		req := valid()
		change(req)
		useCase := &answering{}
		_, err := grant_credit_handler.New(useCase).GrantCredit(t.Context(), connect.NewRequest(req))
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
		assert.Empty(t, useCase.in, name)
	}
}

func TestAnIdGivenAnotherCreditAlreadyExists(t *testing.T) {
	_, err := grant_credit_handler.New(&answering{err: fmt.Errorf("wrapped: %w", credits.ErrGrantedOther)}).
		GrantCredit(t.Context(), connect.NewRequest(valid()))
	assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
}
