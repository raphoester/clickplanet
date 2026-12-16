package clash_room_subscriber

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_fact_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

// Each clashes.v1 fact of a clash's room has its subscriber here, and each turns it into one lines.ClashFact. A new
// fact is a new subscriber, a new lines constructor and the page's sentence for it.

type UseCase interface {
	Execute(ctx context.Context, in announce_clash_fact_usecase.In) error
}

var (
	errNoClash   = errors.New("the fact names no clash")
	errNoTime    = errors.New("the fact has no time")
	errNoAccount = errors.New("the fact names no account")
)

func tell(ctx context.Context, useCase UseCase, clash string, at *timestamppb.Timestamp, in announce_clash_fact_usecase.In) error {
	if clash == "" {
		return errNoClash
	}
	if err := at.CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}
	in.At = at.AsTime()

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return useCase.Execute(ctx, in) //nolint:wrapcheck // the use case named it.
}

func accountOf(id string) (lines.AccountID, error) {
	account := lines.AccountIDOf(id)
	if account == lines.NoAccount {
		return lines.NoAccount, fmt.Errorf("%w: %q", errNoAccount, id)
	}
	return account, nil
}

// The enum's name as the page reads it: LEAVE_REASON_CHOSE is "chose".
func reasonOf(name string, prefix string) string {
	return strings.ToLower(strings.TrimPrefix(name, prefix))
}

// Opened opens the clash's room with its organiser as its first writer, at the clash's first version.
type Opened struct{ useCase UseCase }

func NewOpened(useCase UseCase) Opened { return Opened{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashOpened] = Opened{}

func (s Opened) Handle(ctx context.Context, event *clashesv1.ClashOpened) error {
	organiser, err := accountOf(event.GetOrganiserAccountId())
	if err != nil {
		return err
	}
	clash := event.GetClashId()
	return tell(ctx, s.useCase, clash, event.GetCreatedAt(), announce_clash_fact_usecase.In{
		Room: func(ctx context.Context, rooms announce_clash_fact_usecase.Rooms) error {
			if err := rooms.Open(ctx, clash); err != nil {
				return err //nolint:wrapcheck // the port names the room.
			}
			return rooms.Allow(ctx, clash, organiser, 1) //nolint:wrapcheck // the port names the room.
		},
	})
}

type Joined struct{ useCase UseCase }

func NewJoined(useCase UseCase) Joined { return Joined{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashPlayerJoined] = Joined{}

func (s Joined) Handle(ctx context.Context, event *clashesv1.ClashPlayerJoined) error {
	account, err := accountOf(event.GetAccountId())
	if err != nil {
		return err
	}
	return tell(ctx, s.useCase, event.GetClashId(), event.GetAt(), announce_clash_fact_usecase.In{
		Account: account,
		Room: func(ctx context.Context, rooms announce_clash_fact_usecase.Rooms) error {
			return rooms.Allow(ctx, event.GetClashId(), account, event.GetVersion()) //nolint:wrapcheck // the port names the room.
		},
		Fact: func(name string) lines.ClashFact {
			return lines.ClashJoinedOf(event.GetClashId(), event.GetVersion(), event.GetAccountId(), name, event.GetCountryId())
		},
	})
}

type Left struct{ useCase UseCase }

func NewLeft(useCase UseCase) Left { return Left{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashPlayerLeft] = Left{}

func (s Left) Handle(ctx context.Context, event *clashesv1.ClashPlayerLeft) error {
	account, err := accountOf(event.GetAccountId())
	if err != nil {
		return err
	}
	reason := reasonOf(event.GetReason().String(), "LEAVE_REASON_")
	return tell(ctx, s.useCase, event.GetClashId(), event.GetAt(), announce_clash_fact_usecase.In{
		Account: account,
		Room: func(ctx context.Context, rooms announce_clash_fact_usecase.Rooms) error {
			return rooms.Stop(ctx, event.GetClashId(), account, event.GetVersion(), false) //nolint:wrapcheck // the port names the room.
		},
		Fact: func(name string) lines.ClashFact {
			return lines.ClashLeftOf(event.GetClashId(), event.GetVersion(), event.GetAccountId(), name, reason)
		},
	})
}

type Kicked struct{ useCase UseCase }

func NewKicked(useCase UseCase) Kicked { return Kicked{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashPlayerKicked] = Kicked{}

func (s Kicked) Handle(ctx context.Context, event *clashesv1.ClashPlayerKicked) error {
	account, err := accountOf(event.GetAccountId())
	if err != nil {
		return err
	}
	return tell(ctx, s.useCase, event.GetClashId(), event.GetAt(), announce_clash_fact_usecase.In{
		Account: account,
		Room: func(ctx context.Context, rooms announce_clash_fact_usecase.Rooms) error {
			return rooms.Stop(ctx, event.GetClashId(), account, event.GetVersion(), true) //nolint:wrapcheck // the port names the room.
		},
		Fact: func(name string) lines.ClashFact {
			return lines.ClashKickedOf(event.GetClashId(), event.GetVersion(), event.GetAccountId(), name)
		},
	})
}

type BetChanged struct{ useCase UseCase }

func NewBetChanged(useCase UseCase) BetChanged { return BetChanged{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashBetChanged] = BetChanged{}

func (s BetChanged) Handle(ctx context.Context, event *clashesv1.ClashBetChanged) error {
	account, err := accountOf(event.GetAccountId())
	if err != nil {
		return err
	}
	return tell(ctx, s.useCase, event.GetClashId(), event.GetAt(), announce_clash_fact_usecase.In{
		Account: account,
		Fact: func(name string) lines.ClashFact {
			return lines.ClashBetOf(event.GetClashId(), event.GetVersion(), event.GetAccountId(), name,
				event.GetPreviousCount(), event.GetCount())
		},
	})
}

type RulesChanged struct{ useCase UseCase }

func NewRulesChanged(useCase UseCase) RulesChanged { return RulesChanged{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashRulesChanged] = RulesChanged{}

func (s RulesChanged) Handle(ctx context.Context, event *clashesv1.ClashRulesChanged) error {
	from := reasonOf(event.GetWasGame().String(), "GAME_")
	to := reasonOf(event.GetGame().String(), "GAME_")
	return tell(ctx, s.useCase, event.GetClashId(), event.GetAt(), announce_clash_fact_usecase.In{
		Account: lines.NoAccount,
		Fact: func(string) lines.ClashFact {
			return lines.ClashRulesOf(event.GetClashId(), event.GetVersion(), from, to, event.GetWasTeamSize(), event.GetTeamSize())
		},
	})
}

type Locked struct{ useCase UseCase }

func NewLocked(useCase UseCase) Locked { return Locked{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashBetsLocked] = Locked{}

func (s Locked) Handle(ctx context.Context, event *clashesv1.ClashBetsLocked) error {
	return tell(ctx, s.useCase, event.GetClashId(), event.GetAt(), announce_clash_fact_usecase.In{
		Account: lines.NoAccount,
		Fact: func(string) lines.ClashFact {
			return lines.ClashLockedOf(event.GetClashId(), event.GetVersion())
		},
	})
}

// Ended tells the room the winner, or that the clash was cancelled. The world's clash_ended line is another
// subscriber's.
type Ended struct{ useCase UseCase }

func NewEnded(useCase UseCase) Ended { return Ended{useCase: useCase} }

var _ cpredis.Handler[*clashesv1.ClashEnded] = Ended{}

var errNoWinner = errors.New("a finished clash has no ranking")

func (s Ended) Handle(ctx context.Context, event *clashesv1.ClashEnded) error {
	clash := event.GetClashId()
	closeRoom := func(ctx context.Context, rooms announce_clash_fact_usecase.Rooms) error {
		return rooms.Close(ctx, clash) //nolint:wrapcheck // the port names the room.
	}
	if event.GetCancelReason() != clashesv1.CancelReason_CANCEL_REASON_UNSPECIFIED {
		reason := reasonOf(event.GetCancelReason().String(), "CANCEL_REASON_")
		return tell(ctx, s.useCase, clash, event.GetEndedAt(), announce_clash_fact_usecase.In{
			Account: lines.NoAccount,
			Room:    closeRoom,
			Fact:    func(string) lines.ClashFact { return lines.ClashCancelledOf(clash, reason) },
		})
	}
	if len(event.GetRanking()) == 0 {
		return errNoWinner
	}
	winner := event.GetRanking()[0]
	return tell(ctx, s.useCase, clash, event.GetEndedAt(), announce_clash_fact_usecase.In{
		Account: lines.NoAccount,
		Room:    closeRoom,
		Fact:    func(string) lines.ClashFact { return lines.ClashWonOf(clash, winner) },
	})
}
