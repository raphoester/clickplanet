# Clashes (`src/app/clashes/`)

**A clash is a fight players organise over a region, betting their own tiles.** The page shows the rules and stakes
from the [backend](../../backend/docs/clashes.md). The [minigames](minigames.md) module plays the match.

**Players see "Clash", and the code, the wire and the chat's kinds (`clash_opened`, `clash_ended`) say it too;
"Battle" is the world battles' word.** The owner's choice: a world battle (the Final Battle, a scheduled battle) and a
clash two players open are different things, and one word for both mixed them up. Every line a player reads says
clash, in each language's own word (the glossary's `clash`). The game inside a clash is a match.

## The server opens the door, and out of the main bundle

- **The server controls availability with `clashes.enabled`.** The page asks `GetClashRules` once after it loads.
- **A flag without stake rights cannot play.** Its [policy](flag.md) closes the Clash UI,
  drops pending invitations, stops spectating and disconnects the stream. Switching back
  loads the current rooms and outstanding results afresh.
- **During a map freeze or a Battle, the page hides Clash controls and matches.** It stops spectating and keeps
  the stream open for cancellations and results. Controls return once the click budget reports an unfrozen map
  and the gamemaster reports no active Battle.
- **When clashes are disabled, the page logs the refusal at info level.** It skips retries, the Clash UI,
  the stream and the minigames backend. Both backends are
  `lazily()` promises: nothing loads before the runtime reads the clashes one, and the minigames one waits for a seat or
  a watched clash. The rules are also the page.s numbers: who may organise, the most bet, the seats.
- **A practice switch (`?planeTest=1`, `?loopTest=1`, `?flagTest=1`) builds no clashes backend**: the practice room
  needs `practice={true}`, which the clashes turn off.
- **The clashes replace the practice room**: `MinigameLayer` gets `practice={false}`, so the practice entry hides. A
  clash's match comes on the same minigames stream.
- **Everything of it loads lazily**: the place and the runtime with `lazy()`, the backend with `import()`. The main
  bundle carries `clashDoor.ts` only: whether the clashes play, the board's ground, and the door a chat line opens.

## Two streams, open only when they serve

- **The clashes' stream is open while the clashes play** (`ClashesRuntime`): every clash has its pin on the map, so
  the page follows every clash, not only while the place shows. The minigames' stream is open only while the player
  sits in one or watches one: `MinigameLayer` mounts then.
- **A reload comes back in**: the runtime reads `GetMyClash` once the account is known. A match that plays comes back
  through the minigames' stream, which tells its match on connect.

## The store applies facts by version

- **A fact older than the clash the page holds is dropped; a fact of the version it holds applies again.** One version
  can tell several facts (a player left, the locking stopped, the ready marks cleared), and a clash read at that
  version already holds them, so each fact must change nothing when applied twice. A bet or a change of the rules told
  again does not flash.
- **A fact this build does not know is skipped, never guessed** (`factOf` answers none for an unknown event, and an
  unknown enum value reads as `unknown`, never as a known one). An old tab that skips a fact catches up at the next
  version gap, by one read: it never loops on it. A refusal reason it does not know is a plain failure.
- **A gap in the versions is applied, then the clashes are read again** (`rereads`). The server tells every version in
  order, but a restart can still leave a gap. A stream that opens again is a gap too: its first message counts as one.
- **Facts before the first list wait in `pending`** and are replayed on it.
- **A finished or cancelled clash stays while it is the player's and unseen**: `GetMyClash` answers none once a
  clash is over.
- **The server keeps which ends the player saw, for every device** (`endsSeen.ts`, `backlog`): an end is seen once its
  card is up, the match's end card or the place's result or called-off card, and `MarkResultSeen` says so. Up means
  in sight once the tap is over: the OK of one result shows the next end, then its payoff closes the place in the same
  tap, and a mark then lost a result the player never saw; that end now waits in the place until it opens. The page
  keeps no list of its own: a device-local one showed a new device every end again. `ListMyEndedClashes` answers the
  player's unseen ends, the newest first, with each winner's tiles (`awards`); the page reads it when it opens and each
  time the stream opens again, never per render, and shows each as a live end: the result card then the payoff, or the
  called-off card. The payoff turns the awarded tiles, not the losers' stakes. A clash the player sits in comes first;
  the end waits behind it. A mark refused for the pace waits and asks again; one that fails lets the end show again at
  the next open. A player sent out of a clash that goes on saw no end, and marks none.
- **A locking that stopped keeps its reason until the next locking** (`stops`). A map that takes no lock (an arena, a
  reset) is not a short bet: the room says the map is busy and marks no one. A short bet stops it too: the short
  player's line gives its count, and every other player's room names the player (`ShortNote`). The server reads a stake
  again only at a bet, a Ready and the lock, so a tile lost before shows only when Start bounces; without the name,
  the organiser saw every Ready mark clear with no reason. The short player is told in the same place, with the count
  when a refused start gave one and without it otherwise (`clashes.shortMine`): the seat's chip alone did not say why. A player who pledged another flag leaves
  with a reason; its seat shows empty.
- **A room closed on the player shows a card saying why** (`closed`): each cancel reason the server sends, and the
  player kicked or gone for its flag, whose clash goes on for the others. The card is the room's strip in colour, a
  stamp under it ("Called off", "Kicked out" or "You left") and the reason, which ends with "You keep your bet.": a
  player who sees a room close fears first for the tiles. It stays until its OK, then the list shows. A player who
  leaves by choice goes back to the list at once.

## Simple and Custom bets

- **Simple is the default in the open form.** The organiser sets one buy-in for everyone. The Open button
  shows the selected amount even when the slider is offscreen. The server picks
  each player's free tiles nearest the region centre and marks them ready on entry, including the organiser.
  The list and the map pin show the individual buy-in separately from the total at stake before Join. Both
  send the amount shown, including zero, so the server can check that the player saw the terms. On a short
  screen the pin's details can scroll above the buy-in and Join.
- **Simple keeps the buy-in, game and team size fixed.** The room shows ready marks on seats and lets the
  organiser start when the teams are full. Players can still inspect the tiles at stake. If someone loses
  too many tiles before the lock, only that player sees Check tiles. It calls `MarkReady` to recheck the full
  buy-in once they have enough tiles again.
- **Custom keeps individual bet editing and Ready.** An absent `buyIn` means Custom, including for existing
  clashes. Joining starts with as much of the opening bet as the player can cover. Players can change the
  amount, and joiners can move their own epicentre. Roster, bet and rule changes clear ready marks.

## The bet picker: a planet on a 2D canvas, not a second globe

- **The small planet (`smallPlanet.ts`) is the main globe's camera and controls with a 2D drawing**: a Three.js
  `OrthographicCamera` turned by `OrbitControls` (one finger turns, a pinch and the wheel zoom), the tile under a tap
  from `TilePicker`, the tiles out of sight skipped by `ChunkSight`, a tap told from a drag by `ClickOrDrag`, and
  `endStrayFingers` for iOS. No renderer: a second WebGL context would cost a phone's GPU memory. `globe.ground()`
  hands over the positions, the cells, the chunks and the scale it already holds: nothing is copied.
- **Only the drawing is the picker's own**: a dark sea disc, grey land darkening toward the rim, the player's tiles
  light, the bet's tiles in `--gold` (the "at stake" look), the epicentre ringed in `--ink`. A legend by the planet names
  the two colours; its dots take the same tokens (`--gold`, `--text`), so they cannot drift apart. The ring stays out of
  both: a white ring read as one of the player's tiles. The picture keeps its own colours, as
  the globe does (DESIGN.md).
- **The land is solid at every zoom.** Past a budget of tiles a frame, one tile of each run of tiles is drawn, as wide
  as the run: drawing fewer, smaller dots left gaps that read as bands. When a tile is under a pixel, the land is drawn
  at half size and scaled up: the whole planet took 17 ms a frame at a 4x slower CPU, and now takes about 8.
- **The picker opens on the bet**: the bet's tiles and the epicentre fill about a third of the view; a bet of no tile
  is framed as 40 tiles would be. The player zooms out for the rest.
- **The planet is a round lens with the game's ink outline**, as the quiz's round marks are: a square canvas in a
  sunk disc, so the planet reads as an object, not as a map cut by the panel's edges.
- **The bet's button stays in view, and the planet is never under 220 px**: the planet takes the height the panel has
  left (a size container), at least 220 px; below that, as the 107 px an 800 px desktop frame left, its tiles could not
  be picked. A panel too short for it scrolls, and the foot (Back beside the action) sticks to its bottom as the
  settings' foot does. The picker scrolls that panel once as it opens, so the whole planet shows above the foot; the
  open form's picker never does (`under`), since its region cards above must stay in view.
- **On the desktop the open form's planet sits beside the seats and the bet, at 170 px**: the menu's body is 433 px high
  at 1280 × 800 and 353 px at 1280 × 720, and stacked the form needs 600. The open form's planet is fixed (no tile is
  picked on it), so the 220 px floor does not hold for it. The buttons take the whole width under them, stuck to the
  bottom: "Open the clash" does not fit beside Back in the narrow column.
- **On a phone held sideways the open form takes the full width, as the room does**: the game, the region and the seats
  on the left, the planet, the bet and Open on the right. In the drawer beside the globe the form stacked to about 510 px
  on a 324 px body at 844x390, and the planet and Open started below the fold. The planet takes what the buttons leave
  (about 120 px at 667x375), as the open form's planet picks no tile. The game names sit under their clips there: a
  name that wraps over a 4:1 clip stuck out above its card.
- **The open form lives in `clashDoor`** (`draft`): a phone turned sideways moves the place from the sheet to the menu,
  and the form goes with it.
- **The bet's tiles are the server's**: `GetHeldTiles{near_tile_id}` answers the player's free tiles nearest first. A
  tap shows the page's own order at once (`nearestFirst`, a port of planet's `NearestFirst`, tested on its fixture),
  and the server's answer 400 ms after the last tap replaces it.
- **The server reads a player's held tiles once a second, two at once at most** (`heldTilesLimiter` in production). So
  the page reads once per player action: the list and the form share one read of the regions (`useRegions` in
  `ClashesPlace`), keyed on the board's ground, which `globe.ground()` gives as the same object while its parts are the
  same; a new read in the picker drops the one under way. A read the server refuses waits and asks again
  (`heldTiles`), never shows a refusal: one refused read once said "You can't open a clash there".
- **The organiser's epicentre is the region's centre** (`regionCentre`, the server's rule): its picker only sets the
  count.
- **The page sends only tiles of the board it draws**: the picker opens only when the page's board is the clash's. The
  server refuses a tile it does not know (`InvalidArgument`); the page says the map changed.
- **The regions a player may open come from tiles held under their current flag and the board's provinces** (`organisableRegions`). The
  server checks again; the page leaves out tiles already locked in another clash.
- **The rule is told, never guessed from an empty form** (`RegionRule`): the form says, under its region cards, which
  regions can host a clash, and a player with none reads the same line over the list, with the level when its own is
  too low. Without it, a form that picks the one region a player holds reads as a bug. The numbers are the rules'.
- **The form is cards, not fields**: the regions are cards in a row that scrolls sideways, each with the share the
  player holds, picked as the shop's plans are; the seats are `Choices` chips (1v1, 2v2, 3v3); the bet is a big gold
  number, as the room's pot.

## The globe is the stage

- **From the form to the result, the main globe shows the clash's region** (`clashStage.ts` → `globe.setClashStage`):
  the region outlined as the territory card outlines one, every player's stake tiles marked, each epicentre marked. A
  bet changed in the picker marks its tiles at once (`clashDoor.preview`), before it is sent.
- **One look means "at stake": the tile keeps its flag and gets a beating gold ring and a passing light** (the display
  shader's `staked()`). It is the war paint's technique (a mark in the tile's pulse bits, drawn in the shader) and never
  its look: a clash must not look like a world battle. The pulse byte's eight bits are taken, so the stake and
  epicentre marks use the compact layout's free fourth mark byte and, in the plain layout, the pulse float's bits 256
  and 512.
- **The flight frames the region above the sheet.** On a phone the room's sheet takes at most 58% of the screen
  (`sheet--stage`), so a room of two countries of two seats fits whole at 390x844, and the camera is lifted
  (`STAGE_COVER`) so the region sits between the status bar and the sheet. It zooms in until the
  tiles show rather than the painted flags: a stake on a painted flag cannot be seen.
- **The room is no stage while a bet picker shows, nor on a phone held sideways, nor on a phone under 820 px high**
  (`clashDoor.picking`, `useLandscape`, `STAGE_TALL`). The picker needs its planet, its hint and its foot, more than
  half a phone's screen; sideways the sheet is a drawer beside the globe, and half its height left 127 px for the
  room. A 2v2 room needs about 470 px: 58% of 664 px hid its seat cards under the buttons. Under 640 px high the
  room drops its flag strip, as the side heads name the countries, so its four seat cards still show whole at 360x612.
- **The globe paints the server's stake tiles, never a guess of its own** (`stake_tile_ids` on each player, on
  `BetChanged` and `BetShort`; `ClashLocked.stakes` once locked). Only the player's own bet, while its picker shows,
  is the page's: the tiles the picker counted. A short bet's stake holds only the tiles the player still has.

- **A stake off the screen gets an arrow at its edge, with its flag** (`stakeArrows.ts`): the plane's arrows to rivals
  out of view, drawn in the page over the globe. The edge is the part of the screen the stage is seen in: under the top
  bar, above the room's sheet on a phone. A stake round the back of a small globe points round its edge, as a rally's
  arrow does. On a desktop the edge starts right of the menu (`--menu-right`, the menu's `useEdge`): an arrow under the
  menu cannot be seen or tapped. Stakes often lie the same way, so arrows closer than 40 px are one arrow
  (`groupArrows`): its flags stacked, at most three, and a count of the stakes it points to. The arrows hide under the
  splash.
- **A tap on an arrow flies to its stake**, and on a merged arrow each tap to its next stake. Its flags are a button,
  as a rally's mark is, so the tap never turns the globe.
- **A tap on a slot flies to that player's stake, then back to the region** (`globe.peekStake`, asked through
  `clashDoor.peek`). A drag on the globe meanwhile keeps the camera where the player put it.

## Every clash is a pin on the map

- **Every player whose page has the clashes on sees a pin for each clash of the board it draws** (`ClashPins.tsx`,
  `clashPins.ts`), from the list and the stream the page already has: no read of its own. The pin stands on the clash's
  `centre`, the region's centre tile the server names. The player's own clash has none: its room and the stage show it.
- **The pin is a map marker, not a badge** (`ClashPinMarker.tsx`): a round head on a pointed tip whose point is the
  region's centre, over a shadow on the ground, drawn in the bonus icons' recipe (thick dark outline, gradient, white
  gloss). The head holds the Clash tab's own picture, `art/swords.svg`, its ink centred on the head's centre with a
  margin to the outline, as the winner's flag is: placed by the box, the swords sat high and touched the outline. One
  hand for the tab, the pin and the bonus icons, and thin white swords in a ring read as a close sign. A teardrop won over a shield
  (it reads as defence, the shields bonus) and a medallion (its thin tail reads less as a pin): everyone reads a
  teardrop as "a place on the map". It is 40 px tall, 44 px for a finger, and keeps that size from orbit, so it reads
  from far out.
- **One colour per state** (`lookOf`): gold while it waits for players, with its seats taken of `teamSize ×
  mostCountries` in a badge on the head's shoulder; red (`--threat`, its only use) with a pulse ring on
  the ground from the lock to the result; the winner's flag filling the head, round, once the result is known. A
  called-off clash's pin just goes.
- **The end is a burst over the pin**: "{country} wins {count} tiles!" for 5 s (`BURST_MS`), then the pin goes. It
  drops under its pin when another pin's head or seats stand where it would show, so it never hides another clash. The
  count is the gifts' sum, as the chat line counts it. No toast, no sound. The store keeps each clash whose winner is
  known (`endings`), since a finished clash that is not the player's leaves `clashes` at once.
- **A pin is DOM, drawn by the page and placed by the globe on each tick it runs** (`viewer/clashPins.ts`, the rally
  pin's way): it asks for no frame, and its pulse ring and burst are CSS animations the loop never sees. The page makes
  each pin's element and draws into it with a portal; the globe only moves it. A pin behind the globe hides. It stays
  in the globe's layer, so every panel covers it, and the pins hide while the player plays a match.
- **The globe ignores every pointer event on a pin or its card** (`clashPins.holds`): the pins sit inside the globe's
  event target, so its native listeners hear them before React's `stopPropagation`. A mouse over a pin ends the
  globe's hover, so no territory card opens under a pin card.
- **The card over a pin**: a mouse's hover opens it and a click keeps it; it closes `HOVER_GRACE_MS` after the mouse
  leaves, so the mouse crosses the gap to the card's Join without the card closing; a tap opens it on a phone, and a tap outside
  closes it. Its Join shows only when the server would take it (`joinable`): the day's joins must be read, which a card
  asks when it opens, where the list shows Join until its read. A Join opens the place on the room, or on the refusal.
  `onWatch`, when given, adds Watch to a clash being fought.
- **The globe does not spin while a pin's card is open** (`clashPins.opened`): zoomed out, the idle spin carried the
  pin and its card away at about 45 px a second, and a finger aimed at Join missed it.
- **The card opens in the map's free area** (`placeCard`, `freeArea`): above the pin, else below, right or left, always
  whole on screen and, where a side has room, never over its own pin: its head, its seats badge and the card's drop
  shadow all keep clear. With no room on any side (a 360x640 phone) it takes the side with the most and may cover the
  seats badge: whole on screen comes first, since a Join under a bar cannot be tapped. The badge hides while its card is
  open, as the card's state line names the same count: half covered, its digits peeked out under the card's edge.
  The free area is read from the page each frame: the `.panel`s stacked over each screen edge push it in, up to three
  deep. Only the nearest was read, and on a phone the click bar sits on the tab bar: the card opened under the click
  bar and hid its Join. A bar or side panel that is not a `.panel` is not avoided. A fight counts from the lock (`startsAt` less
  `startDelayMs`), on a clock of the card's own: the pins' clock ticks only every 30 s.
- **The card says when a fight started, not the time left**: the clashes do not know the match's length, a rule of the
  plane match (`planes/rules.go`'s round).

## Icons in the bonus bar's recipe

- **The clash's own icons (`clashes/icons/`, `minigames/plane/bomb.svg`, `loop.svg`) copy the bonus icons of
  `packages/ui/src/bonus/`**: the same viewBox, gradients, thick dark outline and white gloss, drawn as `<img>` as
  `BonusIcon` does. A flat glyph beside them read as from another game.
- **The trophy is the winner, never the crown**: the crown is the capital's ([Capitals](capitals.md)).
- **The mode card's "Drag to steer" is the game's tap hand** (`viewer/tapPointer.ts`'s glove) drawn in this recipe,
  with a gold two-headed arc (`icons/drag.svg`).
- **Three land tiles are "at stake"** wherever a count of tiles is bet (the pot, the chips, the picker): flat hexes in a
  honeycomb, in the globe's land green. A stack of gold tiles read as coins at 16 px, and coins are another currency.

## The list is posters

- **Each open clash is a poster, drawn as its room's head**: the region and the pot on top, the strip of its countries
  with their seats taken (below), the organiser and Join at the foot.
- **The foot speaks for the viewer's own country**: Join while it has a seat or may still come in; its flag and its
  seats taken ("🇫🇷 2/2") when its seats are full; nothing when no place is left for it. A clash is never "Full" while
  another country may still join.
- **No Join or Open the server will refuse**: a player the organiser kicked (`kicked_account_ids`) sees "Kicked out" in
  its place. The day's clashes the player organised and joined (`GetMyAllowance`) hide Open and every Join once they
  reach the rules' free counts, with one line over the list. The page reads them when the place opens, after each of
  the player's own clash actions, when its own clash changes phase (another player's ready locks it, a leave cancels
  it), and when the game day ends. "New day in" shows two units ("4h 22m"): a ticking second moved the row.
- **The day's opens and joins are always in view, and a clash's only cost is said at its button.** A signed-in player
  sees what is left of both (`ClashDay`: "Opens 2/3", "Joins 9/10") and when the new day starts, not only near 0: a
  limit seen only when it bites reads as a refusal. Open the clash and every Join (the list's and the pin card's) say
  "Free · N of M left today", and the bet says the player risks only its tiles: no coin or Shekel is spent, and a
  player who sees no price at a button fears one. The counts are the server's (`leftToday` only subtracts), so a
  cancelled clash, which the server stops counting, comes back at the next read. The counters are muted text in a
  sunk box, never a currency's colour (in the shop, a button's colour is its currency), and they are not called
  tickets: they are not a thing a player holds or buys. A read refused for its pace waits and asks again, as the
  held tiles' read does: the clash calls are one a second, ten at once.
- **A fighting clash stays on the list, after the open ones, with Watch at its foot** (`listedClashes`): locked or
  playing, for anyone who does not play in it: a guest too, whose account id the page does not know (the server refuses
  a pilot). The page watches the match by the clash's id: a clash's
  match bears its id, so watching needs no call to the clashes. A watcher who taps Watch on a locked clash waits on a
  card until its match starts (`ClashDoor.watching.live`, set when the clash leaves `locked`); it sees no splash. A
  watch of a match already playing shows no card: the match shows with its first frame. A
  watch steps the clashes' place aside, the phone's sheet as the desktop's panel, as the payoff does: the card sits at
  the top of the map, under the status bar and centred in the room the menu or the rail leaves, where the sheet or
  the panel hid it.
- **A watcher's end card shows each player's tiles won or lost, and none as its own** (`WatchedStakes`). A clash the
  player does not sit in leaves the store once over, so the card keeps the last one it read.
- **The pot is the tiles at stake, not the bets** (`potOf`): a player who holds fewer tiles than its bet puts only those
  at stake, and its seat shows both ("5/8"). Ready reads the stake again from the tiles held then, and refuses while it
  is short of the bet (`shortBet`).

## The room is a stake screen

- **The pot is the big number on top** (`ClashRoom.tsx`). Gold is the
  stake, as it is the reward it becomes. A bet that grows sends its tiles flying into the pot, which counts up and
  shakes; the slot flashes. When every seat is taken and set, the room glows and the organiser's start beats.
- **In Custom, the organiser can change the game and team size until the lock** ("Change rules", beside the
  room's game tag and "2v2" chip): the open form's game cards and seat choices, with the clash's settings picked.
  The region is not there: it never changes. Every other player sees the tag and the chip flash (the bet's flash) and
  its ready mark clear, so a yes is never for a fight it did not see. A size smaller than a country's seats is refused
  (`seatsTaken`): the organiser kicks first. Players ask for a change in the clash's chat, not with a vote.
- **The organiser's Leave asks first, as a kick does**: it calls the clash off for everyone, so one stray tap ended
  every player's room. Another player's Leave asks nothing: it ends only its own seat.
- **The organiser picks no country**: any country may join, up to the rules' `mostCountries`. The strip's dashed "+"
  are the places still open; the room shows each flag and each open place once, there.
- **Three or four countries are all against all, never two teams**: two by two with a VS between the rows read as
  "France and Germany against Italy and Brazil". So one strip says who fights (`ClashStrip.tsx`): flag VS flag VS flag,
  then VS and a dashed "+" for each place still free up to `mostCountries`. The room shows it under the rule, and every
  poster of the list draws the same strip.
- **Under the strip each country is its name over its seats**, without its flag (the strip has it). Two countries are
  two columns; three or four are one column, each country's seats two to a row, so no two countries sit side by side
  as a pair. The seats get compact, so that four countries of five fit a phone.
- **The player's own seat has a gold ring**, gold being the player's own in the plane match too; green stays the ready
  mark, and red is never on a seat: it read as "not ready".
- **The room's buttons are a foot that sticks to the panel's bottom**, as the picker's foot does, in the display
  face: a room of four countries is taller than a phone's sheet, and Ready was under the dock. Each button is as wide
  as its words and a word never breaks: four buttons go on two rows ("READ / Y" was the price of one row).
- **Held sideways the room is two columns in a drawer as wide as the screen beside the rail**: the region, the pot,
  the rule and the strip on the left, pinned while the seats scroll; the seats on the right; the buttons in one row
  across the foot. In the 400 px drawer a 2v2 room scrolled and its seats showed half drawn under the buttons.
- **A kick asks first**: it is for good, the player cannot join that clash again.
- **The pot's label never holds the number**: the number is drawn big above it, so a label with `#` or `{count}`
  showed it twice, and "no tiles" under a 0. `catalogue.test.ts` refuses such a line in any language.
- **Every button of the place is 44 px tall at least**, a finger's size; a small one, as the kick, gets a 44 px hit
  area round it.
- **Under the pot, the rule in one line: the 1st country takes all.** There is no 2nd prize: the 1st country takes
  every tile the others bet, and its players keep their own. The mode card says it as its third step, with the
  trophy.
- **A slot shows the player's level as the "LV" chip** (`ClashPlayer.level`): the level it sat with, which the server
  sends on each player and on `PlayerJoined`.
- **Short sounds mark a join, a bet, a ready mark and everyone ready**, built from the game's own synths: the owner
  prefers a short click and a thump to rich sounds.

## The lock's tease

- **At the lock a full-screen splash counts to the start** (`ClashSplash.tsx`: a slam, a shake, rays and a flash, in
  keyframes of its own, since `Moment.css` loads only with a moment): one column centred on the whole screen, inside the safe areas only, since the overlay covers the screen and
  the eye judges it whole. Two flags face each other across the VS. Three or four are one row, flag VS flag VS flag,
  where it fits, and a column with a VS between each pair on a narrow screen: a triangle read as one against two, and
  two rows as teams. The splash asks its own width (a container query), not the compact layout's: a phone held sideways
  is short, and a column would not fit its height. The region and the pot are under them, then 3-2-1 with a tick each.
  "Clash!" and its rays are in the middle, while the globe dives into the region. It is timed on the clash's `startsAt`,
  not on the page's clock of the lock, so a late or reloaded page shows the same moment.
- **It is a moment, not a place**: the runtime shows it wherever the player looks, it holds no button and catches no
  pointer, and its scrim clears at "Clash!" so the dive shows.
- **The room steps aside while it shows**: the sheet or the menu slides out (`:root:has(.clash-splash)`), so its text
  never meets the count, and comes back under the match.

## The game is picked on its pictures

- **The open form shows the games in the order the server offers them.** Each card plays its own clip
  (`ClashGameCards`, a radio group with the shared `panel-box-picked` look). The cards share one row, with room for
  names to wrap so all three games are in sight on a phone. A single offered game is picked without showing cards.
  The offer only governs opening. Joiners still see the game an organiser picked before the offer changed.
- **Every place that names a clash names its game** (`ClashGameTag`: the list's poster, the pin card, the room, the
  splash), so a joiner sees the fight before betting. A game this page does not know shows as the plane's, the game
  of every clash opened before the pick.
- **The tag's picture is an icon in the bonus bar's recipe, not a frame of the clip** (`icons/game-plane.svg`,
  `icons/game-loop.svg`, `icons/game-flag.svg`, one file for every size): at 28x20 px a frame of the loop clip read as a plain green pill.
  The dogfight is a plane firing gold tracers; the loop is a gold trail closing on green land round hatched ground,
  a plane at its tip. Flag Chase trails a red banner edged in gold. All three share the blue plane. Their viewBox has
  the tag's 1.4 ratio, not the bonus icons' square, and leaves room past the outline at every edge: an `<img>` cuts
  what is outside it, and a box drawn tight to the art cut a tracer and a wing tip.

## The mode card

- **There is one card per game, each shown once per account** (`clash` for Dogfight, `loopClash` for Loop battle,
  `flagClash` for Flag Chase, see [Guides](guides.md)). Knowing one game's controls says nothing about the others.
  The card appears on the first attempt to join that game from the list or a pin, or when an organiser first
  submits the open form for that game. The organiser picks the game inside the form, so the card has to wait for
  that choice. A seated player meets it at "Ready" after the organiser changed the game: a change clears every ready
  mark, so each player taps Ready again before the match. "Got it" resumes the action. Closing any other way (the
  close button, a tap outside, Escape) cancels the action and still marks the card as seen.
- **One gate for every door** (`clashDoor`'s `first`): a pin's Join is the door a new player finds first, and a second
  gate would let one door skip the card. The card shows where it was asked (`ClashModeGate`), since the place may be
  shut when a pin asks.
- **The card shows the game's clip, objective and controls** alongside the shared bet and award rules. The level and
  region share needed to open one come from the rules and stay hidden until those arrive. The place's "?" opens
  on the first game and lets the player switch between all offered games. A guide shown before joining stays on
  that particular game. Every game lists its controls the same way: one icon and one short line each, drag to steer
  first. Dogfight says what its guns, bomb and loop do, Loop battle closing loops and cutting trails.
- **Flag Chase adds up the time a team holds each flag.** Its guide shows where to steal a flag, ramming, and how to
  use stored pickups. When all three games are offered, the switch has its own line on a phone. In the creation form,
  the game names sit below the clips so translated names can wrap without covering the pictures.
- **The card keeps one size whichever game is picked.** Every game's panel sits in the same grid cell; the others are
  hidden (`visibility`, `inert`, `aria-hidden`) and only the picked one has a video. The tallest game sets the
  height in each language, so switching tabs never moves the card. Each panel runs from the top and leaves the spare
  space at the bottom: controls pinned to the bottom left a hole in the middle of the shorter games.
- **The switch is a radio group with one tab stop.** Only the picked game takes focus (arrows move the pick), and a
  tap focuses the game it picks: the dialog focuses its first stop on open, and a focus ring left on Dogfight read as
  a second picked game.
- **Record clips from a watched match** at 960 × 540 and pixel ratio 2, without its HUD. A clip shows the game's point:
  two countries fight and tiles change hands, a flag is stolen. Bots that chase the nearest enemy (Dogfight) or a
  local round with bots in every seat and the camera on the carrier (Flag Chase), or a local Loop round where a bot
  flies the own seat too, give such footage. The match canvas itself draws the Dogfight's minimap and edge arrows:
  hide them in the recording build. The frame fills the card's width and crops the clip (`object-fit: cover`), so a
  button in the recording could get cut off. Use H.264 for iPhone playback and keep each muted loop under about 700 KB;
  a short crossfade from the end into the start hides the loop's seam. Vite gives it a hashed name under `/assets/`,
  cached for a year.
- **On short screens held sideways the card has three columns**: the clip, the steps, then the controls in one
  column. The steps and the controls set the clip's height.

## Refusals are plain

- **The server's refusals share codes**: a full country and the day's limit are both `ResourceExhausted`. So each
  refusal the page names carries a `ClashRefusal` detail with its reason, and `refusalOf` reads only that, as support's
  `NoteRefusal` is read. Only `NotFound` and `Unauthenticated` say it alone. A refusal without a detail, or a call that
  did not reach the server, is an error in the console, and the place says only that something went wrong
  (`clashes.refused.failed`, the refusal's own box): a player who taps Ready and sees nothing would think it worked.
- **The page never shows the server's sentence**: it is English. Each refusal shows a line of the
  catalogue.
- **The day's limit is named by the action refused**: a refused Join says the joins are used, a refused open says the
  opens are used, as the list's line does. While the refusal shows, the list's line hides, so it is not said twice.

## The end

- **The lock, a closed room and a result the player did not see open the place wherever it looks**
  (`useClashDoor.show`).
- **The match's end card also ends the clash.** It shows who took the tiles (`Takings`, given to the minigame
  through `clashDoor.matchEnd`): one group per country under its flag, the 1st first with the trophy and
  each of its players' share (+N), then the others in the server's ranking with each player's loss (−N); or "Moving
  the tiles…" until the server tells them. The player's own row is bold. No rank is shown past the 1st: there is no
  prize for it. Its button closes the match and the clash's end; Escape does too, and only it: the page
  under the match hears no Escape, so no card hidden there closes unseen.
- **A clash called off after its match ends as called off, never as a victory**: the end card's title is the closed
  card's stamp (`clashDoor.matchEnd.title`) and its takings say why, with "You keep your bet.".
- **A match cut short is a clash called off at once** (`endedAs`): the server calls the match off before the clash's
  cancel comes, or a restart lost it and the cancel follows. Either way no tile moves and the bets are kept, so the
  card never says "Moving the tiles…": it says the clash is off until the cancel brings its reason.
- **The kicked card shows no flags**: it shows the room as it is now, and the player is no longer in it, so its strip
  was another country's lone flag, as if that country had sent the player out.
- **The result card is only for a player who did not see the end card**: one who closed it before the result came, or
  who comes back after the match. It shows the same takings.
- **Spectators see the same transfer after closing the score card.** The runtime keeps the stakes while the card is open,
  even after the map pin expires. Closing during settlement waits for the finished event. Leaving during play skips the
  animation. A spectator sees the winning flag spread without a personal gain or loss.
- **Closing the card plays the payoff on the globe where the tiles turn** (`payoffOf` → `clashDoor.payoff` →
  `globe.playPayoff`): the sheet closes on a phone and the menu on a desktop, so the "−40" is never under the panel. A
  joiner's stake lies round its own epicentre, often far outside the region, so the globe frames the tiles that turn,
  not the region (`payoffLegs`). The camera never zooms out past the stake marks, so one look is only as wide as the
  screen shows at that zoom (`marksSpread`): tiles within it turn in one look, far ones each in turn, and a bet wider
  than one look is cut. The player's own lost tiles come first. The pop is the payoff's own, not a rally pop: it is
  placed again every frame over its tiles and kept inside the room the panels leave (`popPlace`), since a rally pop is
  placed once and was left over empty land while the camera moved. The globe does not spin while the payoff plays
  (`payoffUntil`): its idle spin carried a wide stop away from the turning tiles. Every leg flies after a short lead,
  the first too, so its room is measured once the menu has closed. In each stop a wave from its middle tile turns the losers' tiles to the winning flag, as a fortification's
  wave shows its shields, each tile with a click's glint. The player's own tiles won ("+40", `--gain`) rise on the first
  stop; tiles lost (`--loss`) rise only from the player's own stake. Where nothing turns, nothing rises and the camera
  stays. The planet stream sleeps during a match. On return, the payoff waits up to 10 s for the
  stream to reopen and the stake's map ranges to catch up. The globe paints the winner's tiles
  back in the loser's flag for the flight. Only tiles the winner still holds turn.
- **The payoff holds the announcements queue until its last stop's tiles have turned** (`playPayoff` answers how long;
  `announcements.hold`), as a moment does: a nudge or a moment drawn over the payoff hid the tiles it shows.
- **Dogfight's end card distinguishes close finishes.** Shares get decimals until two different lands
  read apart, and add up to 100 % (`shownShares`). The match's top bar uses the same rule, so the bar, the card and the
  payoff never name different leaders. When two hold the same land a line says what put one first, in the server's
  order: more kills, then fewer planes lost, then a draw by lot (`tieBreakOf`, `planes/rank.go`).
- **On the end card a player's name is one line, cut with an ellipsis, and its chip keeps its row**: a long name
  wrapped and pushed the chip under it on a phone. Held sideways, the card puts the takings in a second column, as the
  sideways bet picker puts its planet beside its foot, so three or four countries fit with no scroll.
- **A crowd's end card is compact** (`CROWD`, more than 8 players): its takings go three to a row under smaller heads,
  with a smaller title, tighter standings and a shorter Back. Two to a row, four countries of five needed a scroll on a
  phone, on a desktop and held sideways, and "Back to the map" fell under the screen.
- **A signed number comes from Intl** (`signDisplay`), in a `<bdi>` on the page: a "+" written by hand landed after
  the number in Arabic.
- **Ready on is green, with its check, as the seat's mark**, and never looks disabled: a player must see at a glance
  that it is set. Both use `--online`: a player present and set.

## Chat lines

- **`clash_opened` and `clash_ended` announcements name the region only when the line's board is the page's**; another
  board's provinces are not loaded, so the line names none. Where the clashes play, an opened clash's line is a button
  that opens the place with that clash first.

## The clash's chat

- **The room's chat is the live chat's own parts** (`ClashChat.tsx`): the log, the composer, the report modal. Replies,
  reactions, GIFs and reports work as in the world.
- **While seated in a lobby, the player gets the clash's room as the default tab in [Chat](chat.md#rooms).**
  Only the chat panel subscribes to that room so switching phone menus keeps its messages and unread count.
  Outside the lobby, the room header and posters open the separate clash chat. `clashDoor` keeps that chat open
  across changes between the phone and desktop layouts.
- **Only a seated player, while the clash runs, gets an input, reactions and replies**: the server refuses a reader's
  reaction, so a reader sees none of them, only Report. After the end the chat stays readable, with a line
  that it is closed: the server keeps its messages for reports. The chat's `closed` closes it, as does the clash's
  end: a test clash's room closes the same way.
- **A test clash wears a "Test" chip** (`ClashTestChip`, from `Clash.test`) in the room's header, on its poster, its pin's card and its end cards. It moves no tile, so its end card shows the winner and the ranking with no tile count and never "Moving the tiles…", and its pin's burst names the winner with no count.
- **What happened in the clash is told in its room**: joins, leaves, kicks, bet changes, a change of the rules (old → new game and team size), the lock and the end, as
  `clash_fact` lines. A fact this build does not know is dropped.
