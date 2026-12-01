// Package rpc_flags_waiting is the flag-waiting audience, asked of the flags module in its own words: the submissions
// approved in the last 30 days and not paid for, whose name no other flag holds.
package rpc_flags_waiting

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
)

// How long an approved flag is waited on.
const Within = 30 * 24 * time.Hour

type Flags interface {
	ListUnpaidSubmissions(
		context.Context, *connect.Request[flagsv1.ListUnpaidSubmissionsRequest],
	) (*connect.Response[flagsv1.ListUnpaidSubmissionsResponse], error)
}

// page is the game's origin, such as https://clickplanet.lol: an item's link opens its flag's pay page there.
func New(flags Flags, page string) Audience {
	return Audience{flags: flags, page: page}
}

type Audience struct {
	flags Flags
	page  string
}

var _ audiences.Audience = Audience{}

func (a Audience) Members(ctx context.Context, now time.Time) (audiences.Members, error) {
	unpaid, err := a.flags.ListUnpaidSubmissions(ctx, connect.NewRequest(&flagsv1.ListUnpaidSubmissionsRequest{
		ApprovedAfter: timestamppb.New(now.Add(-Within)),
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask the flags module for the flags that wait: %w", err)
	}
	members := audiences.Members{}
	for _, submission := range unpaid.Msg.GetSubmissions() {
		account, err := uuid.Parse(submission.GetAccountId())
		if err != nil {
			return nil, fmt.Errorf("the flags module answered a submission of no account, %q: %w",
				submission.GetAccountId(), err)
		}
		id := audiences.AccountID(account)
		members[id] = append(members[id], audiences.NewItem(
			audiences.ItemID(submission.GetId()), submission.GetName(), submission.GetPictureUrl(),
			a.page+"/play?submission="+url.QueryEscape(submission.GetId()), submission.GetApprovedAt().AsTime(),
		))
	}
	return members, nil
}

// Your flags, where every flag of the account's waits.
func (a Audience) More() string {
	return a.page + "/play?flags=mine"
}
