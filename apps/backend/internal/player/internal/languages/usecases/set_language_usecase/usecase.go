package set_language_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Languages interface {
	Change(ctx context.Context, account players.AccountID, change func(languages.Language) languages.Language) error
}

type UseCase struct {
	languages Languages
	clock     cptime.Clock
}

func New(languages Languages, clock cptime.Clock) *UseCase {
	return &UseCase{languages: languages, clock: clock}
}

type In struct {
	Account players.AccountID
	Linked  bool
	Tag     languages.Tag
	Picked  bool
}

func (u *UseCase) Execute(ctx context.Context, in In) (languages.Language, error) {
	told, err := languages.LanguageOf(in.Linked, languages.Snapshot{Tag: in.Tag, Picked: in.Picked, ToldAt: u.clock.Now()})
	if err != nil {
		return languages.Language{}, err //nolint:wrapcheck // the handler maps the domain's sentinel.
	}

	var kept languages.Language
	if err := u.languages.Change(ctx, in.Account, func(language languages.Language) languages.Language {
		kept = language.Told(told)
		return kept
	}); err != nil {
		return languages.Language{}, fmt.Errorf("failed to keep the language: %w", err)
	}
	return kept, nil
}
