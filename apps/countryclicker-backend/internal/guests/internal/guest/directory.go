package guest

import (
	"context"
	"sync"
)

// Directory reads a guest by its token, and keeps each one it read: a guest changes only by its own calls, which tell
// the directory.
type Directory struct {
	store Store
	known sync.Map
}

func NewDirectory(store Store) *Directory {
	return &Directory{store: store}
}

func (d *Directory) ByToken(ctx context.Context, token Token) (Guest, error) {
	if known, ok := d.known.Load(token); ok {
		return known.(Guest), nil //nolint:forcetypeassert // the map holds guests alone.
	}
	g, err := d.store.ByToken(ctx, token)
	if err != nil {
		return Guest{}, err //nolint:wrapcheck // the store names it.
	}
	d.known.Store(token, g)
	return g, nil
}

// Remember keeps a guest just made or renamed, so its next call reads no row.
func (d *Directory) Remember(token Token, g Guest) {
	d.known.Store(token, g)
}
