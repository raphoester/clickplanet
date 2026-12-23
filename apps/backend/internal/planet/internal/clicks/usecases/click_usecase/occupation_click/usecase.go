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
	Covered(id uint32) bool
	PaidWorldClick()
	StrikeOccupation(target clicks.OccupationTarget, by cpsession.AccountID, debit func() bool) bool
}

// Guard runs before the throttle. A normal click on a covered tile must
// never cost a click. A strike is counted during its atomic debit instead.
type Guard struct {
	Next  click_usecase.IUseCase
	Board World
}

func (g Guard) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
	if in.Spread && in.Enclose {
		return click_usecase.Out{}, clicks.ErrBonusesTogether
	}
	if in.Occupation == nil && g.Board.Covered(in.TileID) {
		return click_usecase.Out{}, clicks.ErrOccupationTarget
	}
	out, err := g.Next.Execute(ctx, in)
	if in.Occupation == nil && err == nil && out.Limited && out.Budget.Spent > 0 {
		g.Board.PaidWorldClick()
	}
	return out, err
}

type UseCase struct {
	plain click_usecase.IUseCase
	board World
	flags clicks.Flags
}

func New(plain click_usecase.IUseCase, board World, flags clicks.Flags) *UseCase {
	return &UseCase{plain: plain, board: board, flags: flags}
}

func (u *UseCase) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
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
