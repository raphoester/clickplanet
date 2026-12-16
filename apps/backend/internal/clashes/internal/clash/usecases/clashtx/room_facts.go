package clashtx

import (
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

// roomFacts are the facts the clash's chat room tells, one line each, and the chat's writers of the room. A finished
// clash is told by the reconciler's ClashEnded, with its gifts.
func roomFacts(snapshot clash.Snapshot, facts []clash.Fact, at time.Time) []proto.Message {
	told := make([]proto.Message, 0, len(facts))
	for _, fact := range facts {
		if event := roomFact(snapshot, fact, timestamppb.New(at)); event != nil {
			told = append(told, event)
		}
	}
	return told
}

func roomFact(snapshot clash.Snapshot, fact clash.Fact, at *timestamppb.Timestamp) proto.Message {
	switch f := fact.(type) {
	case clash.Joined:
		return &clashesv1.ClashPlayerJoined{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(), CountryId: string(f.Country), At: at,
		}
	case clash.Left:
		return &clashesv1.ClashPlayerLeft{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(),
			Reason: clashmessage.LeaveReason(f.Reason), At: at,
		}
	case clash.Kicked:
		return &clashesv1.ClashPlayerKicked{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(), At: at,
		}
	case clash.BetChanged:
		if f.Previous == f.Bet.Count {
			return nil
		}
		return &clashesv1.ClashBetChanged{
			ClashId: f.Clash.String(), Version: f.Version, AccountId: f.Account.String(),
			PreviousCount: f.Previous, Count: f.Bet.Count, At: at,
		}
	case clash.Changed:
		return &clashesv1.ClashRulesChanged{
			ClashId: f.Clash.String(), Version: f.Version, Game: clashmessage.Game(f.Game), TeamSize: f.TeamSize,
			WasGame: clashmessage.Game(f.WasGame), WasTeamSize: f.WasTeamSize, At: at,
		}
	case clash.LockingDone:
		return &clashesv1.ClashBetsLocked{ClashId: f.Clash.String(), Version: f.Version, At: at}
	case clash.Cancelled:
		return &clashesv1.ClashEnded{
			ClashId: f.Clash.String(), Board: snapshot.Board, ProvinceId: snapshot.Province, EndedAt: at,
			CancelReason: clashmessage.CancelReason(f.Reason), Test: snapshot.Kind == clash.KindTest,
		}
	}
	return nil
}
