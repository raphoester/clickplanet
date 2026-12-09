# The flow

`src/app/App.tsx` holds the page. Its screens: home with the list of rooms, joining, then the match in its three
phases.

## The flag

`src/domain/flagChoice.ts`. The flag is `?f=` when the board has a capital for it, else the country of the browser's
time zone (moment-timezone), else `fr`. Only flags in the board's capitals file can be played.

**Every flag in the page is ClickPlanet's `CountryFlag`**, from `packages/ui` ([shared packages](../../../docs/packages.md)):
the home's nation, the rooms' list, the room's nations, players and flag list, the match's nations, the result's title,
box and rows. It sits on the text's baseline, so its row is `align-items: baseline` (or the flag is inline), never
centred. A flag with no name beside it is in a `<span role="img" aria-label>`. Do not write another flag component.

## Play

The big Play button calls `MatchService.Play({flag})`, then `ListenForEvents` on the match it answers. The server picks
the room: one counting down with a seat for the flag, near the flag first, then the most guests, else a new one. Play never asks to change
flag.

## The list of rooms

Under Play, home shows every room still to play under "Open rooms" (`ListRooms`, read every 3 s while home shows and
the tab is in view, ClickPlanet's `usePageVisible`): one
button a room, with the flags in it and their guests, the seats taken ("2/12"), the map size and the match length ("Tiny · 5 min"), the countdown and
Join, Waiting when its owner stopped it, or Playing. A playing room cannot be joined. A tap on a room counting down joins
it with the flag (`JoinRoom`).

## The room link

Copy link in the room copies `/?r=<match id>` (no share sheet). A page opened on it, once it has its guest, calls
`GetCurrentMatch` first: a guest already in a room goes there. Else it calls `JoinRoom` with the flag, and drops `?r=`
from the address. `src/domain/rooms.ts` reads and writes the link.

A join answers one of: a seat (the room), the flag full there, the match started ("This match has started"), or the
room gone ("This room is gone"), or too many calls ("Too many tries. Wait a moment", back home). The server answers
`ResourceExhausted` for a full flag and for its rate limit: the page reads a full flag from the `FullRefusal` detail
alone (`seatingOf` in `src/backends/backends.ts`), and Change flag and Rematch say the same line. When the flag is full, the page listens to the room with no seat and shows its seats
with "France is full here. Pick another flag." and the flag list. A pick calls `JoinRoom` again; Leave goes home. A
guest who picked no other flag when the countdown ends is left out of the match (`leftOut` in `src/domain/match.ts`):
the page goes home with "This match has started", as for a link to a match that plays.

The stream sends the match's state first, then each tile taken, then the end. `src/backends/backends.ts` turns each
event into a `MatchUpdate`; `src/domain/match.ts` applies it. A take whose version the match already counts changes
nothing, so a reopened stream that sends the state again does no harm.

## The network layer

It is ClickPlanet's, from the shared package `packages/net` ([Shared packages](../../../docs/packages.md)), not a copy:

- **The stream** is `openStream`: it reopens 500 ms after a drop, doubling up to 30 s, after a minute of silence, and
  when the page wakes. It stops for good on `NotFound` or `Unauthenticated`, and says so (`onStopped`).
- **Reads are sent again** (`retrying`: `GetGuest`, `GetCurrentMatch`, the chat's `GetHistory`), eight tries over about
  30 s while the server cannot be reached. `ListRooms` is not: it is read again 3 s later anyway. **A click**
  goes through `retryingAtOnce`: five tries with no wait, and never again after a timeout, since it may have
  landed. **A shield and a refill are sent once**, as ClickPlanet's `PlaceShield` and `UseRefill`: a second one that
  lands would spend a second charge, and the wire names no request. A lost one says nothing; the player presses again.
- **A guest the server no longer knows** in the middle of a page's life (`renewalInterceptor`): the page makes a new
  guest once, gives it the name the browser kept, and sends the call once more.
- **The connection card**: two calls missed in a row show ClickPlanet's "Connection lost. Check your network"
  (`ConnectionLost` of `packages/ui`), and the first answer removes it.
- **`?diag`** on the address shows the page's errors and storage on screen after 10 s, as on ClickPlanet.

## Back from the background

A phone that puts the page away stops it and cuts its stream, often without a word. A room whose last listener left
closes two minutes after its match ended ([matches](../../countryclicker-backend/docs/matches.md#the-results-lifetime)).
Until 2026-12-09 the page then stayed on the match as it last saw it: the clock ran down to 0:00 by itself, the
scores, the boxes and "Your nation is out" stayed, and no result came (the reopened stream met `NotFound`, stopped,
and told nobody).

- **Every wake reopens the match's stream** (`reopenOnWake`, unless it spoke in the last second), and the server
  sends the match whole first: the map, the scores, the boxes that lie now, the shields, your charges and clicks,
  then the result when the match ended. ClickPlanet's stream waits a minute of silence on a wake; a match is too
  short for that.
- **What the page held beside that state goes** when the stream opens again after a gap (`onResumed`): the last box
  opened, the last knock-out, the charge switched on, the note. The match and the camera stay until the new state
  replaces the match.
- **The room is gone** (`onStopped`): the page asks `GetCurrentMatch`. Another room the guest is in opens; with none,
  home shows with "This room is gone" (`afterGone` in `src/domain/resync.ts`). The boxes are drawn in a match only,
  so none stays on the home globe.
- **An event missed** (`listenToMatch`): every event carries the room's count, `seq`. An event more than one past the
  last heard, or a heartbeat ahead of it, means the page missed one: the stream opens again for the whole state, as
  ClickPlanet reads its map again on a gap in its version. A reopened stream counts from its first event.
- **The clock is the server's**: a state carries `time_left`, and the page sets the phase's end from it on its own
  clock (`matchOf`), so a wrong clock on the device shows the right timer. Each heartbeat tells it again
  (`withTimeLeft`). A server that tells no `time_left` leaves `ends_at`.
- **The clock at 0:00 and no end told for 2 s** (`overdue`): the page opens the stream again, then every 15 s until
  the end comes.
- **A silent stream is dead after 15 s** (`MATCH_SILENCE_MS`, `openStream`'s `silenceLimitMs`): three of the server's
  5 s heartbeats missed, in place of ClickPlanet's minute. A stream that has not spoken yet keeps the minute, so a slow
  connect is not cut.
- **The camera**: a finger iOS took for its own gesture (the swipe home that puts the page away) never ends for the
  page, and the next drag then pinches the view out to the whole earth. ClickPlanet's `endStrayFingers` ends it
  ([the globe](globe.md#a-finger-ios-never-ended)).

## A server restart

A deploy pauses the match on the server. The stream reopens until the server is back, its first answer carries the new
boot id and the page reloads ([guest-and-funnel.md](guest-and-funnel.md)). Once it has its guest, the page calls
`GetCurrentMatch`: when the guest waits or plays in a room, the page goes straight to that match, with the time it had
left. It never opens a new room on a reload.

## The room

`src/app/room/Room.tsx`. While the phase is countdown, over the globe: "Starting in 0:24" (the time left to
`countdown_ends_at`) at the top, the nations in play at the bottom, one button a nation with its flag and its seats
("1/2"), yours in gold, a full one greyed (`nationPicks` in `src/domain/rooms.ts`), then Change flag. The state comes
again at each join, leave and flag change.

The players list holds one row a seat, by nation then by arrival (`players`): the flag, the name, a crown on the
owner's seat (`Seat.owner`), a bot icon and "bot" on a bot's (`bot` set, named like "Bot 3"). Then one muted "bot" row
for each free seat (`freeSeats`): bots fill those at 0. Every row is the same height.

The layout is picked in code (`src/app/useWide.ts`, `min-width: 760px`, as the chat and the CSS):

- Wide: the room link with Copy at the top left, the chat under it ([chat.md](chat.md)); the countdown and the nations
  over the globe, then Change flag, the owner's Start now and Leave; at the right, the name field and the players list,
  then the room's settings under it. No tabs: both views show.
- Phone: the countdown at the top; at the bottom, one sheet with the nations and the players list in two columns, then
  Change flag, Copy link and Leave. The owner's sheet has two tabs at its top, ClickPlanet's `Tabs` from `packages/ui`
  (the open one blue): Players, the view above, and Settings, the owner's controls with Copy link and Leave under them. The phone
  shows the others no settings and no tabs.

### Leave

Leave ends the row of buttons, on both tabs and on a wide screen. It calls `LeaveRoom` and goes home once the server
answers: the seat goes, the crown passes to the next oldest guest, and a reload stays home, since `GetCurrentMatch` no
longer answers that room, nor a result the guest read before it. The page keeps no room id past its boot: `?r=` leaves
the address then, and `sessionStorage` holds only the board. A match that started meanwhile shows; a failed call shows
"That did not go through" under the row. A guest with no seat (its flag full) has none to free: Leave goes home at once.
A match that plays has no Leave: only [Home](#home), once your nation is out.

Your name shows in a field over the players list, prefilled with your seat's (the generated "Guest 4821" until you pick one). Save calls
`GuestService.SetName`; the room sends its state again with the new name. `src/domain/names.ts` is ClickPlanet's
username check, copied, so the page refuses at once what the server would (the server also refuses its banned names):
a refused name shows "Pick another name" under the field. Enter and Save do the same. The page keeps the name in `localStorage` (`countryclicker-name`,
`src/backends/names.ts`) and sends it again when the guest is new.

Change flag opens the flag list (ClickPlanet's `SelectWithSearch`, from `packages/ui`): a flag
with no seat is marked Full, listed after the open ones, and cannot be picked (`hasSeat`: its nation holds `seats_per_nation`, or the room has all its
nations). A tap on an open nation's button picks it too. The server also refuses a new nation whose capital touches
another's; the page then shows "Japan is full here" over the nations. A pick calls `ChangeFlag`. The flag cannot change once the match plays. The flag picked is the one Play again uses.

## The owner's controls

`src/app/components/RoomSettings.tsx`. On a wide screen the settings panel shows to everyone: the owner edits it, the
others read the values. The owner's − n bots + and Start now sit beside Change flag, over the globe. On a phone the owner
opens the same controls in the sheet's Settings tab. A newcomer's path (Play, the countdown, the
match) needs none of them.

- Stop timer / Start timer: `StopCountdown`, `RestartCountdown`. A stopped room shows Waiting in place of the countdown.
- Length, Seats, Per nation, Map, Bots, Knock-out (Blank or To taker): each is ClickPlanet's `Choices`, a button a
  value in one row, 44 px high as ClickPlanet's (a select past five values). A setting with one value is still a row
  with its one button, picked: 16 seats play 4 a nation only (the server's offer), and until 2026-12-09 that row
  showed the bare value, 26 px shorter, so every row under it moved under the finger.
- **A pick shows at once** (`src/app/room/useRoomSettings.ts`, `settingsSaver.ts`), as ClickPlanet's saved switches
  do (`EmailsSwitch`): the row shows the pick in the frame of the tap and keeps it until the room's state names it.
  Until 2026-12-09 a row waited for the stream's state (300 to 450 ms on a phone), and the next tap was built on the
  room's older state: Seats 4 then Per nation 4 within that time sent 12 seats again.
- **One `ChangeSettings` is in flight at a time**, and the next carries the newest pick: two saves never race on the
  wire, and the last tap wins on the page and in the room, at 5 taps a second too (60 taps made 43 calls). A state of
  an older save never draws over a newer pick. A saved pick the stream never names is dropped after 3 s (`SETTLE_MS`).
- **Per nation** lists what the offer pairs with the seat count shown. A new seat count keeps the seats a nation the
  owner last asked for (`asked`), else takes the nearest the count has, the smaller of two as near, in the frame of
  the tap; the owner's own choice comes back with a count that holds it (12 seats at 3, 4 seats shows 2, 12 seats
  shows 3 again). `withSeatCount` in `src/domain/roomSettings.ts`.
- **A refusal puts the room's settings back** and says why for 3.5 s at the end of the refused row's label line
  (`Choices`' `note`), over no option: "3 nations are seated, not 2", "A nation has 3 players seated", "A nation has
  no place on that map" (the server answers `FailedPrecondition` for the three; `refusalWords` tells them apart from
  the seats the page shows), "Too many changes. Wait a moment" for the rooms' rate limit (`ResourceExhausted`), "No
  answer. Check your network" for a call with no answer. The timer's own refusal stays a bubble over its button.
- − n bots + and Start now: `StartNow` with 0 up to the free seats, every free seat at first. A refusal (one nation)
  shows "Add a bot to play".

### Another map

Map picks the room's size, so its board ([the board](board.md)). The page draws one board for its life, as
ClickPlanet's does: a match state naming another board writes that board in `sessionStorage` and reloads the page
(`src/backends/boards.ts`, a copy of ClickPlanet's `BoardChanges`). After the reload the page draws the kept board,
`GetCurrentMatch` finds the room again and the lobby shows on the new map: the same room, no setting lost. The owner's
sheet opens on Settings again (`src/app/room/hostingMemory.ts` keeps the room whose Settings tab was open in
`sessionStorage`), and a pick the reload overtook is sent again (`sessionPicks` in `settingsSaver.ts`).
A board this build does not carry reloads once, for a newer build, then fails (`StaleBundleError`). Play's rooms are on
`d100`, so a guest back home from another map reloads onto it the same way.

On a phone (under 760 px) the settings and the open chat would cover each other: the Settings tab folds the chat, and
unfolding the chat goes back to Players.

## The match

While the phase is playing: the time left to `ends_at`, rounded down (a 45 s match starts at 0:45), and the nations
with their live tile counts, most first, in one row even on a 390 px phone. Your nation is marked in gold, and your
capital's tile has a gold outline on the globe, under its shield badge ([globe.md](globe.md#your-capital)). The camera
turns to your capital in the room and again at the start. `you` is unset for a caller with no seat; then no nation is
yours.

A click on a tile calls `Click`, and the tile wears your flag at once: ClickPlanet's claim (`TileOwnership` of
`packages/globe`, [globe.md](globe.md#your-click-painted-at-once)). Before it calls, the page reads what it can know,
in ClickPlanet's order:

- **your own tile**: the click plays and nothing is sent, since the server would refuse it. With a box on it, it is sent:
  the click opens the box.
- **the reach**: a tile that touches none of your flag's, your clicks in flight counted, so a row of fast taps reaches
  each next tile. Nothing is sent: "Out of reach", and ClickPlanet's refused sound.
- **the clicks held**, below.
- **a shield**: the click is sent and strikes it, and the tile keeps its flag: nothing to paint, nothing to undo.
- A nation knocked out has no tile left, so its clicks stop at the reach.

The stream's take confirms the paint. A refusal undoes it (`rollback`), with the refused sound and a short note under
the scores: a `ReachRefusal` is out of reach, a `HeldRefusal` (the tile is already yours) shows nothing,
`ResourceExhausted` with a `ClickBudget` detail (no click left) shows nothing either and shakes the meter,
`ResourceExhausted` with none is the rate limit, "Too many clicks. Slow down", and anything else is a miss. An answer
lost after the five tries undoes the paint with no sound and no note, as on ClickPlanet: if the click did land, the
stream paints it again. The server's word always wins: a state, or a change the stream sends for the tile, replaces a
click in flight on it.

Two clicks sent 100 ms apart can land in the other order when the first waits for a CORS preflight: the second is then
out of reach, and undone. The API answers preflights with a two-hour `Access-Control-Max-Age`
([configuration](../../countryclicker-backend/docs/configuration.md)), so this is left to a browser's first clicks.

**The clicks you hold** show in ClickPlanet's meter (`ClickMeter` from `packages/ui`, the same component as
ClickPlanet's dock): the count, and a bar that fills as the stock refills, red when it runs low, shaking on a click
with none left. It sits in a dock at the bottom: centred from 1100 px, beside the folded chat under it. The budget is
the server's ([the click quota](../../countryclicker-backend/docs/matches.md#the-click-quota)): read from
`MatchState.budget` as the match starts, then from each `ClickResponse.budget` and from the `ClickBudget` detail of a
`ResourceExhausted` refusal, and filled between two readings by the page's clock (`tokensAt`). Before it calls, the
page checks the click's cost (`clickCost` in `src/domain/match.ts`: `enemy_click_cost` on a tile another nation holds,
else 1, 0 for a box on your own tile) against it, less the clicks in flight (`withInFlight` of `packages/ui`,
ClickPlanet's `inFlight`): with too few clicks it shakes the meter and sends nothing, as ClickPlanet's page does. The
meter shows the stock less the clicks in flight too, until each answer brings the server's count. As on ClickPlanet,
they are taken off the last reading, not off its value now: on a stock read full a while ago they do not show until
the first answer. The page logs no refusal; the browser itself still logs the
answer's HTTP status (400, 429), as on ClickPlanet.

Your click glints at once, as on ClickPlanet, with ClickPlanet's juice: the flag's colours puff off the tile, a streak
counts by the finger ("×2"…), the click's sound rises a semitone a take, and a phone buzzes
([globe.md](globe.md#your-click-painted-at-once)). Another seat's take glints when the stream sends it, and the seat's name
shows over the tile, a bot's in the muted text ([globe.md](globe.md#the-seats-names)).

A tile's shields show on it, a capital's or placed ([shield](#loot)); a click on an enemy tile with shields removes
one. A take of a nation's capital
knocks it out: the stream sends one `KnockedOut` after the take (`withKnockOut` in `src/domain/match.ts`), every other
tile of its land goes blank (its `cleared`), or turns the taker's colour (its `taken`) when the room's Knock-out says To
taker, and the note under the scores says ClickPlanet's chat line, the same for both, "Germany knocked
out France", with the whole names ClickPlanet's chat gives (`fullCountryName` in `src/domain/countries.ts`: its own
five names, else CLDR's short English name unless it is an abbreviation, else its long one), not the catalogue's cut
ones ("Liechtenst...").

Land cut off from its nation's capital goes blank with the change that cut it
([matches](../../countryclicker-backend/docs/matches.md#war)): each `TileTaken`, `TilesClaimed`, `BombDropped` and
`KnockedOut` carries its `cut`, and `withTake`, `withClaim`, `withBlast` and `withKnockOut` blank those tiles at the
change's version, with their shields and infection; a box on one stays. The globe draws the owners, so the land goes
blank in the same frame as the take. A nation with no tile left is out: greyed in the list, and for its players "Your nation is out", no
clicks, no slots; they still watch and chat, or go [Home](#home). The result follows at once when one nation is left.

### Home

ClickPlanet's icon button with a house. It shows in two places: in the top left corner of the screen while "Your nation
is out" shows (`.hud-home`, beside the clock and over the nations, clear of the chat at the bottom, at 390 px too), and
on the result's card. It calls `LeaveRoom`, then goes home (`goHome` in `App.tsx`); it goes home when the call fails
too, with a console warning. The server takes the guest out of the room
([matches](../../countryclicker-backend/docs/matches.md#the-room)): a reload stays home, Play opens another room, the
crown passes, and the others keep the guest's line in the result. A guest whose nation lives has no Home in the match:
the server would refuse it.

### Loot

Boxes lie on the map as ClickPlanet's bonus boxes ([globe.md](globe.md#boxes)); a take of a box's tile loots it, and the note under the scores says what it gave
("+4 Spread", or "Spread full" for a full stack). ClickPlanet's inventory, six slots in its order (refill, spread,
enclose, shield, virus, bomb, `src/app/components/Inventory.tsx`), shows each count: at the bottom centre on desktop, over the clicks' dock, a column on the right
under the scores on a phone (under 760 px), so the chat at the bottom never covers it (at 390 x 664 the six slots end at 496 px and the clicks' dock starts at
605 px). A press on a slot picks the
charge (a second press or Escape puts it away); the phase leaving `playing` drops the pick.

- **Refill**: ClickPlanet's blue slot and battery icon, first in the row. It is no pick: one press calls `UseRefill`,
  and the meter jumps to full from the answer's `ClickBudget` (`spendRefill` in `App.tsx`). With the stock full the
  page sends nothing and says ClickPlanet's line, "Your clicks are already full". A refusal says nothing, as on
  ClickPlanet. ClickPlanet plays no sound for a refill, so none here.
- **Spread** and **enclose**: the next clicks call `Click` with `spread` or `enclose` while the slot is picked. Each
  plays ClickPlanet's animation on the globe, for every seat, and its sound for you
  ([globe.md](globe.md#a-spread-and-an-enclosure)).
- **Shield**: ClickPlanet's switch, its steel slot and shield icon. The press says ClickPlanet's line for it, "Tap one
  of your tiles to shield it", under the scores. While it is on and shields are held, a tap on your own tile with fewer
  than `loot.shield_per_tile` (5) glints steel at once (`shielded`, ClickPlanet's `playShielded`) and calls
  `PlaceShield`; a refusal says nothing, as on ClickPlanet. A tap on your tile at the cap, or on a capital above it,
  sends nothing and says "That tile holds all the shields it can". A tap on any other tile is a plain click; once
  accepted, the note says "Tile taken. Tap it again to shield it", or "Shields go on your own tiles" when it struck a
  shield. A tap on a box on your land opens it, as with the slot off (`shieldTapOf` in `src/domain/match.ts`).
  ClickPlanet's "Full" chip on the slot is not copied: this game's slots carry no chip. ClickPlanet's click sound on
  a placement is not either.
- **Virus**: the next click calls `UseVirus` on the tile, then the slot is put away. Infected tiles wear ClickPlanet's virus look.
- **Bomb**: the globe is armed with the blast's radius and range (below, [the globe](globe.md#the-bombs-aim)); a hold on
  a tile calls `DropBomb`, never a tap, as on ClickPlanet. The press that arms it says ClickPlanet's line for it, "Hold
  your finger still on the planet to drop it", under the scores; ClickPlanet says it for a player's first 3 bombs only.

The stream's `TilesClaimed`, `BoxLooted`, `BoxesDropped`, `BombDropped`, `ShieldPlaced` and `RefillUsed` change the map, the boxes,
the infected tiles, the shields and the seats' charges (`withClaim`, `withLoot`, `withDropped`, `withBlast`,
`withPlacement`, `withRefill` in `src/domain/match.ts`); another seat's placement glints steel. Every seat's `BombDropped` goes off
on the globe as ClickPlanet's bomb, with its sound, and its tiles clear when it lands
([globe.md](globe.md#a-bomb-going-off)). Every seat's spread or enclosure in a `TilesClaimed` plays ClickPlanet's
animation, and its tiles change as it reaches them ([globe.md](globe.md#a-spread-and-an-enclosure)). A refusal is a note:
a `RangeRefusal` is "Too far from your land", no bomb is "No bomb", a `VirusRefusal` is "Pick enemy or blank land", no
virus is "No virus".

## The result

On `MatchEnded`, one card, ClickPlanet's `Modal` with no × (Escape and a press beside it do nothing; the focus stays
in it, and its scrim covers the globe, under the chat), in ClickPlanet's pieces:

- **The winner**: its flag and "Andorra wins" in gold (the flag as tall as the capitals, `Flag` with `height="cap"`),
  over ClickPlanet's gold rays, still. The name is the whole one (`fullCountryName`: "United Kingdom", "Liechtenstein"),
  never the catalogue's cut one. The title's size fits the card's width, down to 30 px; a longer title goes on two
  balanced lines there. "Last nation standing" under it when the match ended so.
- **[Home](#home)**, in the card's top left corner, the title under it. The guest has no seat in the room's next
  match, so it counts in no rematch.
- **Your box**, three of ClickPlanet's `StatTiles`: your rank in the match ("11th", "of 12"), your takes, and your
  nation's place with its flag.
- **The nations at their places**, ClickPlanet's `RankCoin` for the first three, each with its players under it, most takes
  first, bots marked "bot", your line red (`nationsOf` in `src/domain/match.ts`). Two columns, as ClickPlanet's board
  in a battle: **Tiles**, what the nation held at the end, and **Taken**, each player's takes, and the nation's, its
  players' added up. A tile taken back and forth counts once in Tiles and at each take in Taken, so a nation's Taken
  is bigger than its Tiles. A nation with no tile left is grey.

The card is 600 px wide at most and its list scrolls. On a phone it leaves the chat's folded bar free under it; from
760 to 1320 px it keeps clear of the open chat on its left. The result carries its own names and flags: the room's
state may already be its next match. It shows only for a guest who had a seat in that match (`showsResult` in
`src/domain/match.ts`), and the globe keeps the ended match's map behind it.

Two buttons under the list:

- **Rematch** calls `MatchService.Rematch` on the room. The first press opens the room's next match, same room and link,
  for your flag; its 20 s countdown starts then. Once you sit in it, the lobby takes the place of the result. Who has
  not pressed yet sees the countdown and how many are in on the button. Once the rematch plays, the button goes. The
  button waits while its call is on its way: a second press sends nothing.
- **Play again** leaves the room as Home does (`LeaveRoom`), then starts over at Play: the crown does not stay with a
  guest who plays elsewhere.

A reload on the result reads it again: `GetCurrentMatch` answers the room whose result you had a seat in, and the
stream sends the result after the room's state. Not after Home or Play again: the guest left that room.

## The notes

A short note shows for 3.5 s in ClickPlanet's `Bubble` (`packages/ui`), over the control that caused it: Play on home
("This match has started", "This room is gone"), the nations for a flag change, Copy link, the name field, the timer's
button for the timer (a setting's refusal is in its row, [above](#the-owners-controls)), Start now for a start, the result's buttons for Rematch, the charge slots for a click (the
clicks' dock on a phone). One shows at a time (`src/app/NoteLine.tsx`, on `told.ts`): a newer note takes the place, and
the one before shows again after it.
