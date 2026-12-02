package rates

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
)

var ErrInvalidRates = errors.New("these rates cannot play")

type Kind string

type Rate struct {
	Coins uint32
	Per   uint32
}

func (r Rate) Of(goals uint64) uint64 {
	return goals * uint64(r.Coins) / uint64(r.Per)
}

type Rates map[Kind]Rate

func RatesOf(snapshot *coinsv1.Rules) (Rates, error) {
	missions := snapshot.GetMissions().ProtoReflect()
	fields := missions.Descriptor().Fields()
	rates := make(Rates, fields.Len())
	var refused []error
	for i := range fields.Len() {
		field := fields.Get(i)
		rate := &coinsv1.CoinRate{}
		if missions.Has(field) {
			rate = missions.Get(field).Message().Interface().(*coinsv1.CoinRate) //nolint:forcetypeassert,errcheck // every field of MissionCoins is a CoinRate.
		}
		if rate.GetPer() == 0 {
			refused = append(refused, fmt.Errorf("missions.%s.per is 0", field.Name()))
		}
		rates[KindOf(field)] = Rate{Coins: rate.GetCoins(), Per: rate.GetPer()}
	}
	if err := errors.Join(refused...); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRates, err)
	}
	return rates, nil
}

func (r Rates) Snapshot() *coinsv1.Rules {
	missions := (&coinsv1.MissionCoins{}).ProtoReflect()
	fields := missions.Descriptor().Fields()
	for i := range fields.Len() {
		rate := r[KindOf(fields.Get(i))]
		missions.Set(fields.Get(i), protoreflect.ValueOfMessage((&coinsv1.CoinRate{
			Coins: proto.Uint32(rate.Coins), Per: proto.Uint32(rate.Per),
		}).ProtoReflect()))
	}
	return &coinsv1.Rules{Missions: missions.Interface().(*coinsv1.MissionCoins)} //nolint:forcetypeassert,errcheck // built as one.
}

func KindOf(field protoreflect.FieldDescriptor) Kind {
	return Kind(strings.ToLower(string(field.Name())))
}

type Store interface {
	Rates(ctx context.Context) (Rates, error)
	Save(ctx context.Context, rates Rates) error
}
