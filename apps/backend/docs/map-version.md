# The map's version, its read and the counts it orders

**Every write of the map counts one, and every answer and every live event says at which version it was.**
`clicks.MapVersion` is `{epoch, seq}`: `seq` counts the writes since the map last started, and `epoch` is the second it
started. The map starts again at boot, at a reset, when an arena opens or closes and when the world switches boards
(`restartLocked`, every stream cut), and a new epoch is always later than the one before. A client compares two
versions of one epoch; a version of another epoch means the map started again, and the client reads everything again.

## One counter, under the tiles lock

- **The counter lives beside the tiles, the landmasses and the provinces, under the same lock (`s.mu`).**
  `publishLocked` raises it and stamps the change it publishes. A write that changes nothing (a click on a tile already
  its flag) counts nothing.
- **Every publish runs under `s.mu`**, so every stream gets the changes in the order of their versions. `feed.publish`
  never blocks (a full channel is cut, see [The live streams](live-streams.md)), so the lock is held no longer than a
  click already holds it. **The lock order is `s.mu`, then `feed.mu`**; nothing takes them the other way. No log line is
  written under the lock: the feed counts the cut streams, and the tally tick logs them after it lets the lock go.
- **`Subscribe` answers the version read under the same lock as the subscription**: every change after it is on the
  channel, and none before it. The stream's opening heartbeat carries it.
- **No write is told twice and none is kept**: there is no replay buffer. A client that misses a change reads again.
- **A change of owner goes through `putLocked`**, which moves the tile, the landmass count, the province count and the
  flag counts together.

## The map read (`GetMap`)

- **`GetMap` is a cached HTTP GET.** It is marked `NO_SIDE_EFFECTS` in the proto, so Connect sends it as a GET, and the
  answer is `Cache-Control: public, max-age=5, s-maxage=5`. A burst of visitors shares one answer from the origin; the
  stream carries everything after the batch's version, so a client that starts from a slightly old map converges anyway.
- **A batch is the map at exactly its version**: `StateBatchDense` reads it under the read lock with the version.
- **Shield counts use the same order as owners.** The storage returns one byte per tile, or no bytes for an
  unprotected range. A client that sets `accept_dense_shields` can receive this array as `dense_shields`.
  Below one protected tile per 500 tiles the server keeps the short list of `TileShields` entries. On 10,000-tile
  samples with scattered single shields, gzip favoured the list at 16 protected tiles and the array at 24.
  An empty array tells the client to read the list. An empty list then means zero shields throughout the range.
  Earlier clients and replay openings always get the list.
- **Two bytes a tile, no tile id repeated**: the answer holds the board's name, the first tile id, a table of flag codes
  and a `bytes` field of indexes into it. Tile ids are implicit in the position, so a full map is about 7 times smaller
  than a map of ids to codes. Protobuf does all the framing: there is no hand-written format with an encoder and a
  decoder to edit together.
- **The tile map is one preallocated array indexed by tile id**: the owner (a `uint16` index into a table of codes),
  the shields (a `uint8`) and the holder (a `uint32` index into a table of accounts), 8 bytes a tile with padding.

## Occupation by the Void

The dense owner indexes keep the underlying flags. During a [world event](void.md#binding-the-world-adapter)
each batch adds `occupation` at that same version with the event header and the occupied cells inside its
range. The first range also carries the complete set of crossings. The stream sends changed cells, freed IDs
and any replacement crossing list. A terminal event with zero area clears the occupation.
Planet carries opaque `appearance` bytes. The game resolves kind `void` using [Void's messages](../../../proto/void/v1/void.proto).
It advances the stream version even for an unrecognised kind.

For an advance, `ClickResponse.advance` can deliver the placement before the stream.
A refused tap can carry an `AdvanceFeedback` detail on the `Aborted` error. A correction
includes the target and its land neighbours, including explicit absences in `freed`.
The client checks the opening and merges each cell by version. A reply never advances
the stream cursor or marks a whole range as read. After a gap, successful reads stand
and only the outstanding ranges need another request.

An advance can spring a mine or trap and fail to take the tile. The stream then includes its ID in
`occupation.disarmed` even if neither the flag nor the occupied area changes. The client clears both
marks and remembers the version so that a late placement receipt or an older inventory read cannot
put them back. A newer placement can arm the tile again.

Clients compare versions for ownership, occupation and crossings independently. An old ownership batch may
still fill in the flag under a newer wound. It cannot cover a tile freed by a later strike. New epochs discard
the entire layer. A pulse that changes only private state publishes nothing. Heart energy is visible.

## The tally: what each flag holds

- **`Storage.Tally()` walks the held counts under one read lock**: every flag that holds a tile, and every landmass and
  province with a tile held, whole, at the version it read. `GetHoldings` serves it, and the internal `GetTerritories`
  reads it too. The shields per flag are a count kept beside the held counts by every write of a tile, so no read walks
  the tiles.
- **`holdings_changed` carries what changed, at most once a second.** Each change of owner marks its landmass, province
  and two flags. A one-second tick drains the marks under the write lock and publishes one change with the whole row of
  each landmass and province marked and the total of each flag marked, at the current version; it counts no write of its
  own. **Always totals, never "+1"**: a bomb, an enclosure or an operator's batch is one event at the next tick, and a
  missed event is healed by the next.

## Caching by version

The opt-in bit is part of the serialized Connect GET request, so the two formats have distinct query strings
and cache entries. A new client also understands the list from an older server. Both use the same map clock.

- **`GetMap` and `GetHoldings` carry an `ETag` of their version, `"<epoch>.<seq>"`.** The interceptor answers an
  `If-None-Match` that names the current version with a 304 before the handler runs, so nothing is read and no
  `MapRead` is told.
- **It compares weakly, as RFC 9110 asks**: Cloudflare makes a tag weak (`W/`) when it compresses. Caddy adds `-zstd` or
  `-gzip` to a strong tag it compresses and takes it off the `If-None-Match` it passes on, so the backend sees its own
  tag.
