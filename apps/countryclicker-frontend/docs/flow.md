# The flow

`src/app/App.tsx` holds the page: home with Play and the list of rooms, the room, then the match and its result. The
rules (who sits where, what a click costs, when a match ends) are the server's: see the backend's
[matches](../../countryclicker-backend/docs/matches.md).

- **The flag is `?f=` when the board has a capital for it, else the country of the browser's time zone, else `fr`.**
  Only the flags in the board's capitals file can be played.
- **Every flag on the page is ClickPlanet's `CountryFlag`** (`packages/ui`). It sits on the text's baseline, so its row
  is `align-items: baseline`, never centred. Do not write another flag component.
- **Play asks the server for a room; the page never picks one.** A link (`/?r=<match id>`) calls `GetCurrentMatch`
  first, so a guest already in a room goes there, then `JoinRoom`.
- **A full flag is read from the `FullRefusal` detail alone**: the server answers `ResourceExhausted` for its rate limit
  too. The page then listens to the room with no seat and offers the flag list. A guest who picked no other flag when
  the countdown ends is left out, and goes home.
- **A take whose version the match already counts changes nothing**, so a reopened stream that sends the state again
  does no harm.
- **A name is checked on the page with ClickPlanet's username rules, copied** (`src/domain/names.ts`), so the page
  refuses at once what the server would. The page keeps the name in `localStorage` and sends it again for a new guest.
- **The layout is chosen in code at 760 px** (`useWide`), as the chat and the CSS: two columns wide, one sheet on a
  phone. On a phone the owner's Settings tab folds the chat, since the two would cover each other.

## The network layer

**It is ClickPlanet's, from `packages/net`, not a copy** ([shared packages](../../../docs/packages.md)): the stream that
reopens, the retries of the reads, the connection card, `?diag`.

- **A click is tried five times with no wait, and never again after a timeout**: it may have landed.
- **A shield and a refill are sent once**, as on ClickPlanet: a second one that lands would spend a second charge, and
  the wire names no request. A lost one says nothing; the player presses again.
- **A guest the server no longer knows** mid-page (`renewalInterceptor`): the page makes a new guest once, gives it the
  kept name, and sends the call once more.
- **`ListRooms` is not retried**: it is read again 3 s later anyway, while home shows and the tab is in view.

## Back from the background

A phone that puts the page away cuts its stream, often without a word, and a room whose last listener left closes two
minutes after its match ended. The page once stayed on the match as it last saw it: the clock ran to 0:00 by itself,
and no result came.

- **Every wake reopens the match's stream** (`reopenOnWake`, unless it spoke in the last second), and the server sends
  the match whole first. ClickPlanet's stream waits a minute of silence on a wake; a match is too short for that.
- **A gap in the sequence ends the old stream.** Its buffered events are ignored, even if they arrive after the next
  stream has delivered a fresh match.
- **What the page held beside the state goes when the stream opens again after a gap** (`onResumed`): the last box
  opened, the last knock-out, the charge switched on, the note.
- **The room is gone** (`onStopped`): the page asks `GetCurrentMatch`; with no room, home says "This room is gone".
- **An event missed reopens the stream** (`listenToMatch`): an event more than one past the last `seq` heard, or a
  heartbeat ahead of it, means the page missed one, as ClickPlanet reads its map again on a gap in its version.
- **The clock is the server's**: the page sets the phase's end from `time_left` on its own clock, so a wrong device
  clock shows the right timer. Each heartbeat tells it again.
- **At 0:00 with no end told for 2 s** (`overdue`), the page opens the stream again, then every 15 s.
- **A silent stream is dead after 15 s** (`MATCH_SILENCE_MS`): three of the server's 5 s heartbeats, in place of
  ClickPlanet's minute. A stream that has not spoken yet keeps the minute, so a slow connect is not cut.

## A server restart

The stream reopens until the server is back, and its first answer carries a new boot id, so the page reloads
([guest-and-funnel.md](guest-and-funnel.md)). **A reload never opens a new room**: `GetCurrentMatch` sends the guest
back to the room it waits or plays in, with the time it had left.

## The room

- **Leave goes home only once the server answers** (`LeaveRoom`), so a reload stays home: `GetCurrentMatch` no longer
  answers that room, nor a result read before it. **The page keeps no room id past its boot**: `?r=` leaves the address,
  and `sessionStorage` holds only the board. A match that plays has no Leave: only [Home](#home), once the nation is out.
- **Change flag lists a flag with no seat as Full, last, and not pickable** (`hasSeat`). The server may still refuse a
  new nation whose capital touches another's.

## The owner's controls

`src/app/components/RoomSettings.tsx`. A newcomer's path (Play, the countdown, the match) needs none of them.

- **A pick shows at once and stays until the room's state names it** (`useRoomSettings.ts`, `settingsSaver.ts`), as
  ClickPlanet's saved switches do. A row once waited for the stream's state (300 to 450 ms on a phone), and the next tap
  was built on the older state: Seats 4 then Per nation 4 sent 12 seats again.
- **One `ChangeSettings` is in flight at a time, and the next carries the newest pick**: two saves never race, the last
  tap wins, and a state of an older save never draws over a newer pick. A pick the stream never names is dropped after
  3 s.
- **A new seat count keeps the seats a nation the owner last asked for** (`withSeatCount`), else the nearest the count
  has, so the owner's choice comes back with a count that holds it.
- **A refusal puts the room's settings back** and says why in the refused row for 3.5 s.
- **A setting with one value is still a row with its one button**: a bare value made the row shorter, and every row
  under it moved under the finger.

### Another map

**The page draws one board for its life, as ClickPlanet's does**: a state that names another board writes it in
`sessionStorage` and reloads the page (`src/backends/boards.ts`, a copy of ClickPlanet's `BoardChanges`). After the
reload `GetCurrentMatch` finds the room again on the new map, with no setting lost. The owner's Settings tab opens
again (`hostingMemory.ts`), and a pick the reload overtook is sent again (`sessionPicks`). A board this build does not
carry reloads once, for a newer build, then fails. Play's rooms are on `d100`, so a guest back home from another map
reloads onto it the same way.

## The match

**A click paints the tile at once, ClickPlanet's claim** ([globe](globe.md#your-click-painted-at-once)). Before it
calls, the page checks what it can know, in ClickPlanet's order:

1. **Your own tile**: nothing is sent, since the server would refuse it. With a box on it, it is sent: the click opens
   the box.
2. **The reach**, your clicks in flight counted, so a row of fast taps reaches each next tile. Out of reach, nothing is
   sent.
3. **The clicks held**: the meter is the server's budget (`ClickMeter` of `packages/ui`), filled between readings by
   `tokensAt`, less the clicks in flight (`withInFlight`). With too few for the click's cost (`clickCost`), it shakes and
   nothing is sent. The clicks in flight are taken off the last reading, not off its value now, as on ClickPlanet.
4. **A shield**: the click is sent and strikes it; nothing to paint.

- **A refusal undoes the paint**, told by its detail. **An answer lost after the five tries undoes it with no sound and
  no note**, as on ClickPlanet: if the click did land, the stream paints it again. **The server's word always wins**: a
  state, or a change of the tile, replaces a click in flight on it.
- **Two clicks 100 ms apart can land in the other order** when the first waits for a CORS preflight: the second is then
  out of reach, and undone. The API's two-hour `Access-Control-Max-Age`
  ([configuration](../../countryclicker-backend/docs/configuration.md)) leaves this to a browser's first clicks.
- **Land cut off goes blank with the change that cut it**: each event carries its `cut`, applied at that event's
  version.
- **One `BoardChange` applies a whole event in order.** It copies each layer on its first change and tallies moves
  against the owner at that step. A tile taken and then cut in the same event counts both moves. Untouched layers
  keep their identity so the globe can skip them.
- **A knock-out's note gives the whole country names** (`fullCountryName`, ClickPlanet's chat names), never the
  catalogue's cut ones ("Liechtenst...").

### Home

**Home shows only where the server would accept it**: while "Your nation is out" shows, and on the result. It calls
`LeaveRoom` and goes home, the call failed or not.

### Loot

- **A refill is no pick**: one press calls `UseRefill`, and the meter jumps to full from the answer. With the stock
  full, nothing is sent.
- **A bomb drops on a hold, never a tap**, as on ClickPlanet.
- **A tap on a box on your land opens it**, with the shield switched on too (`shieldTapOf`).
- **On a phone the slots are a column on the right**, under the scores, so the chat at the bottom never covers them.

## The result

- **One card with no ×**: Escape and a press beside it do nothing. It shows only for a guest who had a seat in that
  match (`showsResult`), and carries its own names and flags: the room's state may already be its next match.
- **Tiles and Taken are two columns**: a tile taken back and forth counts once in Tiles (what the nation held at the
  end) and at each take in Taken, so a nation's Taken is bigger than its Tiles.
- **Rematch waits while its call is on its way**: a second press sends nothing.
- **Play again leaves the room as Home does**, then starts over: the crown does not stay with a guest who plays
  elsewhere.
- **A reload on the result reads it again**: `GetCurrentMatch` answers the room whose result the guest had a seat in.

## The notes

**One short note shows at a time**, for 3.5 s, in ClickPlanet's `Bubble` over the control that caused it
(`NoteLine.tsx`). A newer note takes the place, and the one before shows again after it.
