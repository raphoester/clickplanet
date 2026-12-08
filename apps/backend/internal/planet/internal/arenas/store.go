package arenas

import "context"

// Store keeps each arena: when it opened and for which end, moved sooner since, when its game finished, and when it
// closed. Its map is the tile map's, named by its id.
type Store interface {
	// Find is the arena kept under id: one never kept is an Arena of that id that never opened.
	Find(ctx context.Context, id ID) (Arena, error)
	// Playing is the arena open now: opened and not closed; none is an Arena that never opened.
	Playing(ctx context.Context) (Arena, error)
	// Stretches are the times each arena that opened played, by open.
	Stretches(ctx context.Context) ([]Stretch, error)
	Open(ctx context.Context, opening Opening) error
	// Finish keeps the arena finished: once, in the transaction ctx carries.
	Finish(ctx context.Context, finishing Finishing) error
	// MoveEnd keeps the arena's new end.
	MoveEnd(ctx context.Context, moving Moving) error
	Close(ctx context.Context, closing Closing) error
}
