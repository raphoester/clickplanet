package rooms

import "errors"

// Kind is the kind of room another module opens. The chat knows no game: a kind only names how the room is keyed.
type Kind string

const KindClash Kind = "clash"

var ErrUnknownKind = errors.New("no such kind of room")

// Writer is one account's right to write in a room, at the version of the room's writers that last changed it. The
// facts that change it may come late, twice or out of order: only a newer version changes it, and a final stop is
// never undone.
type Writer struct {
	Version uint64
	Writes  bool
	Final   bool
}

func (w Writer) Allow(version uint64) (Writer, bool) {
	if w.Final || version <= w.Version {
		return w, false
	}
	return Writer{Version: version, Writes: true}, true
}

func (w Writer) Stop(version uint64, final bool) (Writer, bool) {
	if w.Final {
		return w, false
	}
	if final {
		return Writer{Version: max(version, w.Version), Final: true}, true
	}
	if version <= w.Version {
		return w, false
	}
	return Writer{Version: version}, true
}
