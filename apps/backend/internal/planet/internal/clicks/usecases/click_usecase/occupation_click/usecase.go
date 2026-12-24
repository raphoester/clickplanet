// Package occupation_click routes an intentional strike through the ordinary
// bonus pipeline. A stale strike can never become a claim on the flag.
package occupation_click

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/spread_click"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type World interface {
	clicks.SupportReader
	AdvanceOccupation(id uint32, opening clicks.MapVersion, payer clicks.Payer, cost int, debit func() bool, snare clicks.Snare) (clicks.Advance, bool)
	Covered(id uint32) bool
	PaidWorldClick(tile uint32)
	StrikeOccupation(target clicks.OccupationTarget, by cpsession.AccountID, debit func() bool) bool
}

// Guard runs before the throttle. A normal click on a covered tile must
// never cost a click. A strike is counted during its atomic debit instead.
type Guard struct {
	Next  click_usecase.IUseCase
	Board World
}

func (g Guard) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
	side := g.Board.SupportOf(clicks.PayerOf(ctx).Account)
	if side.Supporting != (in.Advance != nil) {
		return click_usecase.Out{}, clicks.ErrOccupationTarget
	}
	if in.Advance != nil {
		if side.Opening != *in.Advance || side.Cost < 1 || in.Occupation != nil || in.Spread || in.Enclose {
			return click_usecase.Out{}, clicks.ErrOccupationTarget
		}
		in.AdvanceCost = side.Cost
		in.CountryID = side.Flag
		return g.Next.Execute(ctx, in)
	}
	if in.Spread && in.Enclose {
		return click_usecase.Out{}, clicks.ErrBonusesTogether
	}
	if in.Occupation == nil && g.Board.Covered(in.TileID) {
		return click_usecase.Out{}, clicks.ErrOccupationTarget
	}
	out, err := g.Next.Execute(ctx, in)
	if in.Occupation == nil && err == nil && out.Limited && out.Budget.Spent > 0 {
		g.Board.PaidWorldClick(in.TileID)
	}
	return out, err
}

type UseCase struct {
	Snare clicks.Snare
	plain click_usecase.IUseCase
	board World
	flags clicks.Flags
}

func New(plain click_usecase.IUseCase, board World, flags clicks.Flags) *UseCase {
	return &UseCase{plain: plain, board: board, flags: flags}
}

func (u *UseCase) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
	if in.Advance != nil {
		if in.Debit == nil || in.AdvanceCost < 1 || in.Spread || in.Enclose || in.Occupation != nil {
			return click_usecase.Out{}, clicks.ErrOccupationTarget
		}
		checked := false
		advance, accepted := u.board.AdvanceOccupation(in.TileID, *in.Advance, clicks.PayerOf(ctx), in.AdvanceCost, func() bool {
			checked = true
			return in.Debit()
		}, u.Snare)
		if !checked {
			return click_usecase.Out{Advance: &advance}, clicks.ErrOccupationTarget
		}
		if !accepted {
			return click_usecase.Out{}, clicks.ErrThrottled
		}
		out := click_usecase.Out{Advance: &advance}
		if advance.Result != clicks.AdvancePlaced {
			out.Outcome = clicks.Shielded
		}
		if advance.Sprung != nil {
			out.Sprung = []clicks.TrapSnapshot{*advance.Sprung}
		}
		return out, nil
	}
	if in.Occupation == nil {
		return u.plain.Execute(ctx, in)
	}
	if in.Occupation.Tile != in.TileID || in.Debit == nil {
		return click_usecase.Out{}, clicks.ErrOccupationTarget
	}
	if err := clicks.CheckFlag(ctx, u.flags, in.CountryID); err != nil {
		return click_usecase.Out{}, fmt.Errorf("occupation strike: %w", err)
	}
	var checked bool
	accepted := u.board.StrikeOccupation(*in.Occupation, clicks.AccountOf(ctx), func() bool {
		checked = true
		return in.Debit()
	})
	if !checked {
		return click_usecase.Out{}, clicks.ErrOccupationTarget
	}
	if !accepted {
		return click_usecase.Out{}, clicks.ErrThrottled
	}
	return click_usecase.Out{Outcome: clicks.Shielded}, nil
}

type Surface interface {
	AimSpread(centre uint32, rings int) clicks.SpreadAim
	SpreadLand(tiles []uint32, before clicks.SpreadAim) []uint32
}

// Prepare preserves the generation of each secondary target across the
// primary hit and the charge-store round trip. A liberation never becomes a
// claim and the same click cannot cut a lobe and hit the heart behind it.
func Prepare(board Surface, land spread_click.Spreader, rings func() int) spread_click.Prepare {
	return func(centre uint32) spread_click.Spreader {
		return spread{land: land, board: board, before: board.AimSpread(centre, rings())}
	}
}

type spread struct {
	land   spread_click.Spreader
	board  Surface
	before clicks.SpreadAim
}

func (s spread) Spread(ctx context.Context, tile uint32, flag string, neighbours []uint32) ([]clicks.TrapSnapshot, error) {
	land := s.board.SpreadLand(neighbours, s.before)
	if len(land) == 0 {
		return nil, nil
	}
	return s.land.Spread(ctx, tile, flag, land) //nolint:wrapcheck // the spread use case names the centre.
}
