# Lobbies (`src/app/lobbies/`)

**A lobby is a battle players organise over a region, betting their own tiles; the page shows the server's facts and
decides no rule.** The plane battle is the [minigame](minigames.md)'s. The backend's side: the backend's
[Lobbies](../../backend/docs/lobbies.md).

## Testers only, and out of the main bundle

- **The entry is behind `?battles=1`**, as the practice room is behind `?battleTest=1`. Without it the page builds no
  lobbies backend and no minigames backend, makes no call and opens no stream.
- **With it, the page asks `GetLobbyRules` first.** A refusal (the server's switch is off) leaves no door: no tab, no
  menu place, no stream. The rules are also the page's numbers: who may organise, the most bet, the seats.
- **The lobbies replace the practice room**: `MinigameLayer` gets `practice={false}`, so the practice entry hides. A
  lobby's match comes on the same minigames stream.
- **Everything of it loads lazily**: the place and the runtime with `lazy()`, the backend with `import()`. The main
  bundle carries `lobbyDoor.ts` only: whether the lobbies play, the board's ground, and the door a chat line opens.

## Two streams, open only when they serve

- **The lobbies' stream is open while the player looks at the place or sits in a lobby**
  (`LobbiesRuntime`). The minigames' stream is open only while the player sits in one: `MinigameLayer` mounts then.
- **A reload comes back in**: the runtime reads `GetMyLobby` once the account is known. A battle that plays comes back
  through the minigames' stream, which tells its match on connect.

## The store applies facts by version

- **A fact older than the lobby the page holds is dropped; a fact of the version it holds applies again.** One version
  can tell several facts (a player left, the locking stopped, the ready marks cleared), and a lobby read at that
  version already holds them, so each fact must change nothing when applied twice. A bet told again does not flash.
- **A gap in the versions is applied, then the lobbies are read again** (`rereads`). The server tells every version in
  order, but a restart can still leave a gap. A stream that opens again is a gap too: its first message counts as one.
- **Facts before the first list wait in `pending`** and are replayed on it.
- **A finished or cancelled lobby stays while it is the player's and unseen**: `GetMyLobby` answers none once a
  battle is over, and the result lives only in the stream's `finished` fact. A reload after the end loses it.
- **A locking that stopped keeps its reason until the next locking** (`stops`). A map that takes no lock (an arena, a
  reset) is not a short bet: the room says the map is busy and marks no one. A player who pledged another flag leaves
  with a reason; its seat shows empty, and the player itself is told why it left.

## The bet picker: a 2D canvas, not a second globe

- **The small planet (`smallPlanet.ts`) draws the globe's own tile points on a 2D canvas**, orthographic, from
  `globe.ground()`: no copy of the board, no second WebGL context. Land is grey, the player's tiles `--action` at
  half strength, the bet's tiles `--war` at full: the bet must stand out from what the player holds. Land is sampled
  with a hashed jitter, not a fixed stride, which drew stripes.
- **The picker frames the player's tiles once**: on the region's centre for the organiser, on the nearest held tile for
  a joiner (the lobby's centre may be far from its land). A ground rebuild keeps the frame and the marks.
- **The bet's tiles are the server's**: `GetHeldTiles{near_tile_id}` answers the player's free tiles nearest first. A
  tap shows the page's own order at once (`nearestFirst`, a port of planet's `NearestFirst`, tested on its fixture),
  and the server's answer 400 ms after the last tap replaces it.
- **The organiser's epicentre is the region's centre** (`regionCentre`, the server's rule): its picker only sets the
  count.
- **The page sends only tiles of the board it draws**: the picker opens only when the page's board is the lobby's. The
  server refuses a tile it does not know (`InvalidArgument`); the page says the map changed.
- **The regions a player may open come from its held tiles and the board's provinces** (`organisableRegions`). The
  server checks again; the page leaves out tiles already locked in another lobby.

## Refusals are plain

- **The server's refusals share codes**: a full country and the day's limit are both `ResourceExhausted`. The backend
  adapter tells them apart by the domain error's sentence (`refusalOf`); a sentence that changes falls through to a
  plain error in the console. Keep `lobbiesBackend.test.ts` in step with the backend's errors.

## The end

- **The count, the battle's end and a cancel open the place wherever the player looks** (`useLobbyDoor.show`).
- **The plane battle's own card comes first**; its Back wakes the globe on the region. The lobby's result (the
  ranking, the tiles each player won or lost) waits in the place below it; its OK flies to the region's centre.

## Chat lines

- **`lobby` and `lobby_battle` announcements name the region only when the line's board is the page's**; another
  board's provinces are not loaded, so the line names none. Where the lobbies play, an opened lobby's line is a button
  that opens the place with that lobby first.
