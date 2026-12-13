package inmemory_tile_storage

type tileState struct {
	owner   uint16
	shields uint8
	holder  uint32
	lock    uint32
}
