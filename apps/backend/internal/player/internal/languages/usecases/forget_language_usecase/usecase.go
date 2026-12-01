package forget_language_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

type Languages interface {
	Forget(ctx context.Context, account players.AccountID) error
}

type UseCase struct {
	languages Languages
}

func New(languages Languages) *UseCase {
	return &UseCase{languages: languages}
}

func (u *UseCase) Execute(ctx context.Context, account players.AccountID) error {
	if err := u.languages.Forget(ctx, account); err != nil {
		return fmt.Errorf("failed to forget the language: %w", err)
	}
	return nil
}
