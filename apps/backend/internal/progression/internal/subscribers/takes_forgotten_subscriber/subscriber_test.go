package takes_forgotten_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/takes_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
)

const (
	ada   = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	grace = "6f1c2f0e-3a8b-4c5d-9e7f-1a2b3c4d5e6f"
)

var at = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

type takenOff struct {
	account   accounts.AccountID
	forgotten []takes_by_country.Forgotten
}

type recordingProjection struct {
	takenOff []takenOff
}

func (r *recordingProjection) TakeOff(_ context.Context, account accounts.AccountID, forgotten []takes_by_country.Forgotten) error {
	r.takenOff = append(r.takenOff, takenOff{account: account, forgotten: forgotten})
	return nil
}

func forgotten(account string, position uint64) *planetv1.TakesForgotten {
	return &planetv1.TakesForgotten{
		AccountId: account, Position: position, TakenAt: timestamppb.New(at),
		Taken: &planetv1.FlagTakes{Country: "fr", From: []*planetv1.PreviousTiles{{Previous: "de", Tiles: 2}, {Previous: "", Tiles: 1}}},
	}
}

func id(t *testing.T, account string) accounts.AccountID {
	t.Helper()

	parsed, err := accounts.AccountIDOf(account)
	require.NoError(t, err)
	return parsed
}

func TestEachAccountsForgottenEventsOfABatchAreTakenOffInOneCall(t *testing.T) {
	projection := &recordingProjection{}

	err := takes_forgotten_subscriber.New(projection).HandleBatch(t.Context(), []*planetv1.TakesForgotten{
		forgotten(ada, 9), forgotten(grace, 10), forgotten(ada, 11),
	})

	require.NoError(t, err)
	takes := takes_by_country.Takes{Flag: "fr", From: map[takes_by_country.Country]uint32{"de": 2, takes_by_country.Nobody: 1}}
	assert.Equal(t, []takenOff{
		{account: id(t, ada), forgotten: []takes_by_country.Forgotten{{Position: 9, Takes: takes}, {Position: 11, Takes: takes}}},
		{account: id(t, grace), forgotten: []takes_by_country.Forgotten{{Position: 10, Takes: takes}}},
	}, projection.takenOff)
}

func TestABatchWithAnEventOfNoAccountOrNoFlagIsRefused(t *testing.T) {
	projection := &recordingProjection{}
	subscriber := takes_forgotten_subscriber.New(projection)

	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TakesForgotten{forgotten(ada, 1), forgotten("", 2)}),
		accounts.ErrInvalidAccount)
	noFlag := forgotten(ada, 3)
	noFlag.Taken = &planetv1.FlagTakes{}
	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TakesForgotten{noFlag}), takes_by_country.ErrNoFlag)
	assert.Empty(t, projection.takenOff)
}
