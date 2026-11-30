package languages

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

var (
	ErrGuest           = errors.New("only a signed-in account keeps a language")
	ErrUnknownLanguage = errors.New("not a language the page speaks")
)

// The page's tags, in the order of its src/i18n/languages.ts.
type Tag string

var tags = []Tag{
	"en", "fr", "de", "tr", "pt-BR", "pl", "id", "es", "cs",
	"ru", "bg", "sv", "hu", "ar", "hi", "vi", "ms", "zh-Hans", "ja",
}

// The language an account reads the game in; the zero value is none.
type Language struct {
	snapshot Snapshot
}

type Snapshot struct {
	Tag    Tag
	Picked bool
	ToldAt time.Time
}

func LanguageOf(linked bool, told Snapshot) (Language, error) {
	if !linked {
		return Language{}, ErrGuest
	}
	return told.Restore()
}

// A pick replaces any language, the browser's only the browser's: a device with no pick never undoes one.
func (l Language) Told(told Language) Language {
	if l.snapshot.Picked && !told.snapshot.Picked {
		return l
	}
	return told
}

func (l Language) TakeSnapshot() Snapshot { return l.snapshot }

func (s Snapshot) Restore() (Language, error) {
	if !slices.Contains(tags, s.Tag) {
		return Language{}, fmt.Errorf("%w: %q", ErrUnknownLanguage, s.Tag)
	}
	return Language{snapshot: s}, nil
}

type Store interface {
	Change(ctx context.Context, account players.AccountID, change func(Language) Language) error
	Forget(ctx context.Context, account players.AccountID) error
}
