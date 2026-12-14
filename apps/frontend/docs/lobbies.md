# Lobbies (`src/app/lobbies/`)

**A lobby is a fight players organise over a region, betting their own tiles; the page shows the server's facts and
decides no rule.** The plane battle is the [minigame](minigames.md)'s. The backend's side: the backend's
[Lobbies](../../backend/docs/lobbies.md).

**Players see "Clash"; the code says lobbies; "Battle" is the world battles' word.** The owner's choice: a world
battle (the Final Battle, a scheduled battle) and a clash two players open are different things, and one word for both
mixed them up. Every line a player reads says clash, in each language's own word (the glossary's `clash`); the code,
the wire and the chat's kinds (`lobby`, `lobby_battle`) keep their names.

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
  with a reason; its seat shows empty.
- **A room closed on the player shows a card saying why** (`closed`): each cancel reason the server sends, and the
  player kicked or gone for its flag, whose lobby goes on for the others. The card stays until its OK, then the list
  shows. A player who leaves by choice goes back to the list at once.

## The bet picker: a planet on a 2D canvas, not a second globe

- **The small planet (`smallPlanet.ts`) is the main globe's camera and controls with a 2D drawing**: a Three.js
  `OrthographicCamera` turned by `OrbitControls` (one finger turns, a pinch and the wheel zoom), the tile under a tap
  from `TilePicker`, the tiles out of sight skipped by `ChunkSight`, a tap told from a drag by `ClickOrDrag`, and
  `endStrayFingers` for iOS. No renderer: a second WebGL context would cost a phone's GPU memory. `globe.ground()`
  hands over the positions, the cells, the chunks and the scale it already holds: nothing is copied.
- **Only the drawing is the picker's own**: a dark sea disc, grey land darkening toward the rim, the player's tiles
  light, the bet's tiles in `--war`, the epicentre ringed. The picture keeps its own colours, as the globe does
  (DESIGN.md).
- **The land is solid at every zoom.** Past a budget of tiles a frame, one tile of each run of tiles is drawn, as wide
  as the run: drawing fewer, smaller dots left gaps that read as bands. When a tile is under a pixel, the land is drawn
  at half size and scaled up: the whole planet took 17 ms a frame at a 4x slower CPU, and now takes about 8.
- **The picker opens on the bet**: the bet's tiles and the epicentre fill about a third of the view; a bet of no tile
  is framed as 40 tiles would be. The player zooms out for the rest.
- **The bet and its button stay in view**: the planet takes the height the panel has left (a size container), at
  least 160 px, and the foot sticks to the bottom of the place as the settings' foot does.
- **The open form lives in `lobbyDoor`** (`draft`): a phone turned sideways moves the place from the sheet to the menu,
  and the form goes with it.
- **The bet's tiles are the server's**: `GetHeldTiles{near_tile_id}` answers the player's free tiles nearest first. A
  tap shows the page's own order at once (`nearestFirst`, a port of planet's `NearestFirst`, tested on its fixture),
  and the server's answer 400 ms after the last tap replaces it.
- **The organiser's epicentre is the region's centre** (`regionCentre`, the server's rule): its picker only sets the
  count.
- **The page sends only tiles of the board it draws**: the picker opens only when the page's board is the lobby's. The
  server refuses a tile it does not know (`InvalidArgument`); the page says the map changed. It reads that refusal from
  the sentence, as the others: the server sends no code for it yet.
- **The regions a player may open come from its held tiles and the board's provinces** (`organisableRegions`). The
  server checks again; the page leaves out tiles already locked in another lobby.

## The globe is the stage

- **From the form to the result, the main globe shows the clash's region** (`clashStage.ts` → `globe.setClashStage`):
  the region outlined as the territory card outlines one, every player's stake tiles marked, each epicentre marked. A
  bet changed in the picker marks its tiles at once (`lobbyDoor.preview`), before it is sent.
- **One look means "at stake": the tile keeps its flag and gets a beating gold ring and a passing light** (the display
  shader's `staked()`). It is the war paint's technique (a mark in the tile's pulse bits, drawn in the shader) and never
  its look: a clash must not look like a world battle. The pulse byte's eight bits are taken, so the stake and
  epicentre marks use the compact layout's free fourth mark byte and, in the plain layout, the pulse float's bits 256
  and 512.
- **The flight frames the region above the sheet.** On a phone the room's sheet takes at most half the screen
  (`sheet--stage`, `STAGE_COVER`), and the camera is lifted so the region sits in the half left. It zooms in until the
  tiles show rather than the painted flags: a stake on a painted flag cannot be seen.
- **The globe paints the server's stake tiles, never a guess of its own** (`stake_tile_ids` on each player, on
  `BetChanged` and `BetShort`; `ClashLocked.stakes` once locked). Only the player's own bet, while its picker shows,
  is the page's: the tiles the picker counted. A short bet's stake holds only the tiles the player still has.

## The room is a stake screen

- **The countries face each other across a VS; the pot is the big number on top** (`ClashRoom.tsx`). Gold is the
  stake, as it is the reward it becomes. A bet that grows sends its tiles flying into the pot, which counts up and
  shakes; the slot flashes. When every seat is taken and set, the room glows and the organiser's start beats.
- **A slot shows the player's level when the server sends it** (`LobbyPlayer.level`): no read gives other players'
  levels yet.
- **Short sounds mark a join, a bet, a ready mark and everyone ready**, built from the game's own synths: the owner
  prefers a short click and a thump to rich sounds.

## The lock's tease

- **At the lock a full-screen splash counts to the start** (`ClashSplash.tsx`, the title reveal's slam, shake, rays
  and flash): the flags slam in from each side with a thump, the region and the pot, 3-2-1 with a tick each, then
  "Clash!" while the globe dives into the region. It is timed on the lobby's `startsAt`, not on the page's clock of the
  lock, so a late or reloaded page shows the same moment.
- **It is a moment, not a place**: the runtime shows it wherever the player looks, it holds no button and catches no
  pointer, and its scrim clears at "Clash!" so the dive shows.

## The mode card

- **Before a player's first clash, a card shows the mode**: its name, the plane battle playing, three steps, the
  controls. Later the place's "?" opens it. It is marked once per account (the `clash` guide, see
  [Guides](guides.md)), so a second browser does not show it again.
- **The clip is the real plane battle, recorded at a phone's size**: H.264 so an iPhone plays it, muted, looping, under
  600 KB. Vite gives it a hashed name under `/assets/`, cached for a year. The card and its clip load only when the card
  shows.

## Refusals are plain

- **The server's refusals share codes**: a full country and the day's limit are both `ResourceExhausted`. The backend
  adapter tells them apart by the domain error's sentence (`refusalOf`); a sentence that changes falls through to a
  plain error in the console. Keep `lobbiesBackend.test.ts` in step with the backend's errors.
- **The page never shows the server's sentence**: it says "battle", and it is English. Each refusal shows a line of the
  catalogue.

## The end

- **The lock, a closed room and a result the player did not see open the place wherever it looks**
  (`useLobbyDoor.show`).
- **One card ends a clash: the plane battle's.** It shows the player's tiles won or lost (`LobbyStakes`, given to the
  minigame through `lobbyDoor.battleEnd`), or "Moving the tiles…" until the server tells them. Its button closes the
  battle and the lobby's end.
- **The ranking card is only for a player who did not see the end card**: one who closed it before the result came, or
  who comes back after the battle. Its OK flies to the region's centre.
- **Ready on is green, with its check, as the seat's mark**, and never looks disabled: a player must see at a glance
  that it is set. Both use `--online`: a player present and set.

## Chat lines

- **`lobby` and `lobby_battle` announcements name the region only when the line's board is the page's**; another
  board's provinces are not loaded, so the line names none. Where the lobbies play, an opened lobby's line is a button
  that opens the place with that lobby first.
