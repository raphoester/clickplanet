# The flow

`src/app/App.tsx` holds the page. Its screens: home with the list of rooms, joining, then the match in its three
phases.

## The flag

`src/domain/flagChoice.ts`. The flag is `?f=` when the board has a capital for it, else the country of the browser's
time zone (moment-timezone), else `fr`. Only flags in the board's capitals file can be played.

## Play

The big Play button calls `MatchService.Play({flag})`, then `ListenForEvents` on the match it answers. The server picks
the room: one counting down with a seat for the flag, near the flag first, then the most guests, else a new one. Play never asks to change
flag.

## The list of rooms

Under Play, home shows every room still to play under "Open rooms" (`ListRooms`, read every 3 s while home shows): one
button a room, with the flags in it and their guests, the seats taken ("2/12"), the map size and the match length ("Tiny · 5 min"), the countdown and
Join, Waiting when its owner stopped it, or Playing. A playing room cannot be joined. A tap on a room counting down joins
it with the flag (`JoinRoom`).

## The room link

Copy link in the room copies `/?r=<match id>` (no share sheet). A page opened on it, once it has its guest, calls
`GetCurrentMatch` first: a guest already in a room goes there. Else it calls `JoinRoom` with the flag, and drops `?r=`
from the address. `src/domain/rooms.ts` reads and writes the link.

A join answers one of: a seat (the room), the flag full there, the match started ("This match has started"), or the
room gone ("This room is gone"). When the flag is full, the page listens to the room with no seat and shows its seats
with "France is full here. Pick another flag." and the flag list. A pick calls `JoinRoom` again; Back goes home. A
guest who picked no other flag when the countdown ends is left out of the match (`leftOut` in `src/domain/match.ts`):
the page goes home with "This match has started", as for a link to a match that plays.

The stream sends the match's state first, then each tile taken, then the end. `src/backends/backends.ts` turns each
event into a `MatchUpdate`; `src/domain/match.ts` applies it. A take whose version the match already counts changes
nothing, so a reopened stream that sends the state again does no harm.

The stream is ClickPlanet's `openStream`: it reopens after 500 ms, doubling up to 30 s, and stops on `NotFound` or
`Unauthenticated`. A drop it reopens, as during a server restart, is a console warning, not an error; so is a failed read
of the list of rooms, read again 3 s later.

## A server restart

A deploy pauses the match on the server. The stream reopens until the server is back, its first answer carries the new
boot id and the page reloads ([guest-and-funnel.md](guest-and-funnel.md)). Once it has its guest, the page calls
`GetCurrentMatch`: when the guest waits or plays in a room, the page goes straight to that match, with the time it had
left. It never opens a new room on a reload.

## The room

While the phase is countdown: "Starting in 0:24" (the time left to `countdown_ends_at`), then the seats by nation, one
row a nation with its flag, then a row for each nation still free (`seatGroups` in `src/domain/rooms.ts`); every seat
is the same height. Bots are seats with `bot` set, named like "Bot 3". The state comes again at each join, leave and
flag change.

Your name shows in a field, prefilled with your seat's (the generated "Guest 4821" until you pick one). Save calls
`GuestService.SetName`; the room sends its state again with the new name. `src/domain/names.ts` is ClickPlanet's
username check, copied, so the page refuses at once what the server would (the server also refuses its banned names):
a refused name shows "Pick another name" under the field. Enter and Save do the same. The page keeps the name in `localStorage` (`countryclicker-name`,
`src/backends/names.ts`) and sends it again when the guest is new.

Change flag opens the flag list (`src/app/components/FlagList.tsx`, a copy of ClickPlanet's `SelectWithSearch`): a flag
with no seat is marked Full, listed after the open ones, and cannot be picked (`hasSeat`: its nation holds `seats_per_nation`, or the room has all its
nations). The server also refuses a new nation whose capital touches another's; the page then shows "Japan is full
here" under the seats. A pick calls `ChangeFlag`. The flag cannot change once the match plays. The flag picked is the one Play again uses.

## The owner's controls

The room's owner sees one more button in the lobby, Room. It opens the owner's panel
(`src/app/components/OwnerPanel.tsx`); a newcomer's path (Play, the countdown, the match) never shows it.

- Stop timer / Start timer: `StopCountdown`, `RestartCountdown`. A stopped room shows Waiting in place of the countdown.
- Length, Seats, Per nation, Map, Bots: each pick calls `ChangeSettings` at once, from the offer the state carries. Per
  nation lists only what the offer pairs with the seat count; a new seat count keeps the seats a nation, else takes the
  nearest below (`src/domain/roomSettings.ts`). A refusal shows "A player would lose their seat".
- − n bots + and Start now: `StartNow` with 0 up to the free seats, every free seat at first. A refusal (one nation)
  shows "Add a bot to play".

Everyone in the lobby sees the settings under the countdown: "Medium map · 10 min · 12 seats · normal bots".

### Another map

Map picks the room's size, so its board ([the board](board.md)). The page draws one board for its life, as
ClickPlanet's does: a match state naming another board writes that board in `sessionStorage` and reloads the page
(`src/backends/boards.ts`, a copy of ClickPlanet's `BoardChanges`). After the reload the page draws the kept board,
`GetCurrentMatch` finds the room again and the lobby shows on the new map. The open Room panel closes with the reload.
A board this build does not carry reloads once, for a newer build, then fails (`StaleBundleError`). Play's rooms are on
`d100`, so a guest back home from another map reloads onto it the same way.

On a phone (under 760 px) the panel and the open chat would cover each other: opening Room folds the chat, and
unfolding the chat closes Room.

## The match

While the phase is playing: the time left to `ends_at`, rounded down (a 45 s match starts at 0:45), and the nations
with their live tile counts, most first, in one row even on a 390 px phone. Your nation is marked in gold, and a gold ring
circles your capital on the globe ([globe.md](globe.md)). The camera turns to your capital in the room and again at the
start. `you` is unset for a caller with no seat; then no nation is yours.

A click on a tile calls `Click`. The page paints nothing until the stream sends the take. A refused click shows a short
note under the scores: `ResourceExhausted` is too fast, a `ReachRefusal` is out of reach, a `HeldRefusal` (the tile is
already yours) shows nothing, anything else is a miss. The page logs no refusal; the browser itself still logs the
answer's HTTP status (400, 429), as on ClickPlanet.

A capital's shields show on it; a click on an enemy capital with shields removes one. A take of a nation's capital
knocks it out: the stream sends one `KnockedOut` after the take (`withKnockOut` in `src/domain/match.ts`), every other
tile of its land turns the taker's colour, and the note under the scores says ClickPlanet's chat line, "Germany knocked
out France". A nation with no tile left is out: greyed in the list, and for its players "Your nation is out", no
clicks, no slots; they still watch and chat. The result follows at once when one nation is left.

### Loot

Boxes lie on the map as gold boxes; a take of a box's tile loots it, and the note under the scores says what it gave
("+4 Spread", or "Spread full" for a full stack). ClickPlanet's inventory, cut to four slots (spread, enclose, virus,
bomb, `src/app/components/Inventory.tsx`), shows each count: at the bottom centre on desktop, a column on the right
under the scores on a phone (under 760 px), so the chat at the bottom never covers it. A press on a slot picks the
charge (a second press or Escape puts it away); the phase leaving `playing` drops the pick.

- **Spread** and **enclose**: the next clicks call `Click` with `spread` or `enclose` while the slot is picked.
- **Virus**: the next click calls `UseVirus` on the tile, then the slot is put away. Infected tiles wear a purple dot.
- **Bomb**: the globe is armed with the blast's radius and range (below, [the globe](globe.md#the-bombs-aim)); a hold on
  a tile calls `DropBomb`.

The stream's `TilesClaimed`, `BoxLooted`, `BoxesDropped` and `BombDropped` change the map, the boxes, the infected
tiles and the seats' charges (`withClaim`, `withLoot`, `withDropped` in `src/domain/match.ts`). A refusal is a note:
a `RangeRefusal` is "Too far from your land", no bomb is "No bomb", a `VirusRefusal` is "Pick enemy or blank land", no
virus is "No virus".

## The result

On `MatchEnded`, one card, in ClickPlanet's pieces:

- **The winner**: its flag and name in gold, on one baseline (the flag as tall as the capitals, `Flag` with
  `height="cap"`), over ClickPlanet's gold rays, still. The name's size fits the card's width. "Last nation standing"
  under it when the match ended so.
- **Your box** (ClickPlanet's leader frame: a red ring, gold when your nation won): your rank in the match ("11th",
  "of 12"), your takes, and your nation's place with its flag.
- **The nations at their places**, ClickPlanet's coins for the first three, each with its players under it, most takes
  first, bots marked "bot", your line red (`nationsOf` in `src/domain/match.ts`). Two columns, as ClickPlanet's board
  in a battle: **Tiles**, what the nation held at the end, and **Taken**, each player's takes, and the nation's, its
  players' added up. A tile taken back and forth counts once in Tiles and at each take in Taken, so a nation's Taken
  is bigger than its Tiles. A nation with no tile left is grey.

The card is 600 px wide at most and its list scrolls. On a phone it leaves the chat's folded bar free under it; from
760 to 1320 px it keeps clear of the open chat on its left. The result carries its own names and flags: the room's
state may already be its next match. It shows only for a guest who had a seat in that match (`showsResult` in
`src/domain/match.ts`), and the globe keeps the ended match's map behind it.

Two buttons:

- **Rematch** calls `MatchService.Rematch` on the room. The first press opens the room's next match, same room and link,
  for your flag; its 20 s countdown starts then. Once you sit in it, the lobby takes the place of the result. Who has
  not pressed yet sees the countdown and how many are in on the button. Once the rematch plays, the button goes. The
  button waits while its call is on its way: a second press sends nothing.
- **Play again** starts over at Play.

A reload on the result reads it again: `GetCurrentMatch` answers the room whose result you had a seat in, and the
stream sends the result after the room's state.

## The notes

A short note shows for 1.5 s beside the control that caused it: under Play on home ("This match has started", "This room
is gone"), under the seats for a flag change, under Copy link, under the name field, under the result's buttons for
Rematch, under the scores for a click.
