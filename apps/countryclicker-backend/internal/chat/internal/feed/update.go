package feed

import "github.com/raphoester/countryclicker-backend/internal/chat/internal/message"

type Update struct {
	room    message.Room
	message *message.Snapshot
	removed *message.ID
}

func MessageSent(m message.Snapshot) Update {
	return Update{room: m.Room, message: &m}
}

func MessageRemoved(room message.Room, id message.ID) Update {
	return Update{room: room, removed: &id}
}

func (u Update) Message() (message.Snapshot, bool) {
	if u.message == nil {
		return message.Snapshot{}, false
	}
	return *u.message, true
}

func (u Update) Removed() (message.ID, bool) {
	if u.removed == nil {
		return message.ID{}, false
	}
	return *u.removed, true
}
