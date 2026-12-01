package announce_bomb_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Authors interface {
	Author(ctx context.Context, account messages.AccountID) (messages.Author, error)
}

type Announcer interface {
	Execute(ctx context.Context, announcement announcements.Announcement) error
}

type In struct {
	Position uint64
	Account  messages.AccountID
	Country  string
	Ground   string
	Landmass uint32
	Tile     uint32
	Cleared  uint32
	Grounds  []string
	Fish     uint64
	At       time.Time
}

func New(authors Authors, announcer Announcer) *UseCase {
	return &UseCase{authors: authors, announcer: announcer}
}

type UseCase struct {
	authors   Authors
	announcer Announcer
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	author, err := u.authors.Author(ctx, in.Account)
	if err != nil {
		return fmt.Errorf("failed to name the bomb's dropper: %w", err)
	}

	told, err := announcements.BombOf(in.Position, author.Name(), in.Country, in.Ground, in.Landmass, in.Tile,
		in.Cleared, in.Grounds, in.Fish).Announcements(in.At)
	if err != nil {
		return fmt.Errorf("cannot announce the bomb: %w", err)
	}

	for _, announcement := range told {
		if err := u.announcer.Execute(ctx, announcement); err != nil {
			return err //nolint:wrapcheck // the announcer named it.
		}
	}
	return nil
}
