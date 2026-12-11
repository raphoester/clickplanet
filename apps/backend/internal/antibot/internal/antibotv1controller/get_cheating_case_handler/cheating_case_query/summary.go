package cheating_case_query

import (
	"cmp"
	"slices"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	// A hand that waits longer between two accounts reads as two sittings, not one hand.
	handOverUnder = time.Minute
	handOversKept = 3
)

type ring struct {
	label   string
	takes   []cheating_cases.Take
	seconds *cpcolls.Set[int64]
}

func ringOf(label string, takes []cheating_cases.Take) ring {
	seconds := cpcolls.NewSetWithCapacity[int64](len(takes))
	for _, take := range takes {
		seconds.Add(take.At.Unix())
	}
	return ring{label: label, takes: takes, seconds: seconds}
}

func (r ring) summary(account *antibotv1.CaseAccount) {
	account.Takes = uint32(len(r.takes))            //nolint:gosec // 72 hours of one account's takes.
	account.ActiveSeconds = uint32(r.seconds.Len()) //nolint:gosec // seconds of 72 hours.
	for _, take := range r.takes {
		if !slices.Contains(account.Scopes, take.Scope) {
			account.Scopes = append(account.Scopes, take.Scope)
		}
	}
	if len(r.takes) > 0 {
		account.FirstTakeAt = timestamppb.New(r.takes[0].At)
		account.LastTakeAt = timestamppb.New(r.takes[len(r.takes)-1].At)
	}
}

func pairOf(first, second ring, window time.Duration) *antibotv1.CasePair {
	pair := &antibotv1.CasePair{First: first.label, Second: second.label}
	second.seconds.ForEach(func(at int64) {
		if first.seconds.Contains(at) {
			pair.SharedSeconds++
		}
	})
	if seconds := window.Seconds(); seconds > 0 {
		pair.ChanceSeconds = float64(first.seconds.Len()) * float64(second.seconds.Len()) / seconds
	}

	overs := handOvers(first, second)
	pair.HandOverCount = uint32(len(overs)) //nolint:gosec // bounded by the takes.
	slices.SortStableFunc(overs, func(a, b *antibotv1.HandOver) int {
		return cmp.Or(cmp.Compare(gap(a), gap(b)), a.GetTookAt().AsTime().Compare(b.GetTookAt().AsTime()))
	})
	pair.HandOvers = overs[:min(len(overs), handOversKept)]
	return pair
}

type owned struct {
	label string
	at    time.Time
}

// Each change of account along both accounts' takes, in time order, is a hand-over when it comes within the minute.
func handOvers(first, second ring) []*antibotv1.HandOver {
	both := make([]owned, 0, len(first.takes)+len(second.takes))
	for _, take := range first.takes {
		both = append(both, owned{label: first.label, at: take.At})
	}
	for _, take := range second.takes {
		both = append(both, owned{label: second.label, at: take.At})
	}
	slices.SortStableFunc(both, func(a, b owned) int { return a.at.Compare(b.at) })

	var overs []*antibotv1.HandOver
	for i := 1; i < len(both); i++ {
		left, took := both[i-1], both[i]
		if left.label != took.label && took.at.Sub(left.at) < handOverUnder {
			overs = append(overs, &antibotv1.HandOver{
				From: left.label, To: took.label, LeftAt: timestamppb.New(left.at), TookAt: timestamppb.New(took.at),
			})
		}
	}
	return overs
}

func gap(over *antibotv1.HandOver) time.Duration {
	return over.GetTookAt().AsTime().Sub(over.GetLeftAt().AsTime())
}
