# Live chat

The client for the backend's second bounded context: `chat.ts` declares
`ChatSender`, `ChatHistoryGetter`, `ChatListener`, `ChatReactor` and
`ChatSeenMarker` (plus `ChatBackend`, the five together, for one room, and
`ChatRooms`, the World's that also opens a flag's room), `chatBackend.ts`
implements them against `/chat.v1.ChatService/` alone — `SendMessage`,
`GetHistory`, `React`, `MarkSeen` and the `ListenForEvents` stream — and
`fakeChatBackend.ts` is the dev stand-in. On a desktop `ChatPanel` is the
right-hand column, folded and unfolded from its own header. **The fold is kept**: the player's last open or fold is in
the screen's store (`chatOpen`, in `clickplanet-chat-open`) and wins at every later visit; with none, the chat starts
folded in a frame under 1600px wide and open above it (see [The screen](screen.md)). On a phone it is the
Chat tab's sheet, and `PlayScreen` passes whether it is open (`open`,
`onOpenChange`) from the screen's store; see [The screen](screen.md). **It is always
mounted**, open or not, on both: it owns each room's history load, stream, unread
count and sound (see [Rooms](#rooms)). **A resumed stream reads the history again**: `addMessages`
takes what it missed, and `withNewerReactions` the reactions that moved meanwhile. Closed on a phone it draws only the
peek (below) and puts the unread count in the chat's store, which the tab bar reads for its badge.

**The chat's store holds what the panel only passed on** (`useChat`, `app/chat/chatStore.ts`, see
[Stores](stores.md)): the unread count of both rooms, which went up through `PlayScreen` to `TabBar`, and the messages
this page reported, which went from the report's modal through the panel to `ChatLog`. The panel takes both away
with it when it goes. **What the panel uses itself stays in it**: each room (`useChatRoom`, over `useRoomLog` and
`useSeenMark`: one per backend, with its stream), the tab shown, the message being answered (its send drops
it on another tab and puts it back on a refusal) and the message being reported (it draws the modal). `ChatLog` keeps
its own scroll, picker and spotlight, and the composer its text.

**The log and the composer are shared with Country Clicker** (`packages/ui/src/chat/`, see
[Shared packages](../../../docs/packages.md)): the scroll, the pill, the Unread line, the flash, the quote, the
composer's field and the peek's look are there, and take everything as props. `app/chat/ChatLog.tsx` and
`ChatComposer.tsx` are this game's wrappers: they read the stores (names, reported, the player's card), and hand in
the flag, the crown, the title and streak, the reactions, the announcements' lines, the GIF picker and the words.
`useChatRoom` gets the flash and the peek from the shared `useNewLines`.

**The chat and who is online share the panel**: with a roster wired, its header
is two tabs, Chat and "Online · N" (see [Who is playing](who-is-playing.md)),
and three when the player holds a flag: World, the flag's room, and "Online · N".
**Each tab is as wide as its words, and the room left is shared out evenly**:
equal widths cramped World and "Online · N" beside a long flag name. Only the
flag's tab gives way in a narrow panel, its name cut, then hidden under 280px.
A room's tab wears its own unread badge while another tab is shown: its log is
not on screen, so nothing is marked seen, and the open panel has no other badge.

**A Discord bar sits over the log** (`DiscordBar`), on a desktop and in the
phone's sheet: one call to action, Discord, for the alert when the flag is under
attack. While the game's Discord server is offered and the player is not in it,
a `panel-box` says "Get pinged when France is attacked" on its top
line, with a cross beside it, and under it the "Join Discord" button
(`button button-mini` in Discord's color) across the box: the Discord sign-in
that joins the server (see [Discord pings](discord-alerts.md)). Once the player
is in, the button and the cross share one row: "Open Discord". **With nothing
offered there is no bar**: no plain invite, since a member who came in by one
has no flag's role and is never pinged. **Nothing else goes in
the box**: TikTok, YouTube and Instagram sat beside the button, three more calls
to action that had nothing to do with joining Discord, and they are on the About
panel. The cross hides all of it for
`DISCORD_BAR_RETURNS_AFTER_MS` (20 hours), from the time of the press kept in
`clickplanet-discord-bar` (`discordBar.ts`, `useDiscordBar`). **20 hours and
not 24**, so a player who comes back at the same hour each day finds it again
each day. It is read when the chat is drawn, so it comes back on the next
visit, or the next time the chat is opened, and never under a player who is
reading. **Nothing is sent to Discord before a click**, as the privacy page
says: it asks Discord for no member count.

**The log gives way, never the composer**: its minimum is 0, on a desktop and in the phone's sheet. With the keyboard
up the sheet is short, and a log held at 96px ran out of its shell and under the reply line; in the shortest desktop
panel, under the Discord bar, a log held at 120px ran under the field and put the "New messages" pill over a message. **While the field has the
focus, or the GIFs are open, the Discord bar is hidden** (`.chat-sheet:has(.chat-input:focus)`,
`.chat-sheet:has(.gif-picker)`), to leave the log some lines over the keyboard and the GIFs their room. The bar with the arrows and the check mark over the keyboard is Safari's own form bar: no page can hide it.

**The open panel has one left edge, 12px in**: the tabs, the Discord bar, the
messages and the composer all start there, on a desktop (`.chat`'s 8px and the
head's 4px) and in the phone's sheet (whose head is set to 12px, against 16px
in the other sheets, to meet the body). The bar sat 4px wider than the tabs
when the two were on different edges.

**The open panel is resized from its top edge, its left edge or its top-left
corner**, and a double-click on one puts the default back (`useChatSize`). Not
on a phone, where it is a sheet. What the player dragged to is kept
in `clickplanet-chat-size` and written on `:root` as `--chat-wanted-width` and
`--chat-wanted-height`; `index.css` clamps them into `--chat-width` and
`--chat-height`, at least 360px high, which leaves the log 160px under the Discord bar. **The clamp keeps the chat 16px clear of the dock**, centred at
the bottom: the width stops at `50vw - var(--dock-width) / 2 - 32px`, and under
1100px wide, where that leaves too little, the chat sits above the dock instead
(`--chat-lift`). The log stays pinned
to its newest line while the panel changes size (a `ResizeObserver` in `ChatLog`).

**`MAX_TEXT_LENGTH` in `chat.ts` mirrors `chat.service.maxTextLength` on the
backend**, counted in code points as the server counts runes. It is the
composer's bound, not a defence — the server sanitizes and rejects on its own.

**Message text is rendered as text, never as HTML.** The backend stores it raw
and says so; React escaping is what makes that safe, so never reach for
`dangerouslySetInnerHTML` here.

**An address in a message is a link** (`@clickplanet/ui/chat/chatLinks.ts`): `messageParts`
cuts the text into text and links, and `ChatLog` draws each link as an `<a>`
that opens a new tab with `rel="noopener noreferrer nofollow ugc"`.

- **Only `http://` and `https://`, written in full.** A bare `clickplanet.lol`
  stays text: telling a domain from two words and a dot needs a list of TLDs.
- **A guest's address stays text.** A guest account is free, and a private tab
  is a new one, so a mute does not stop a guest who posts links.
- **An address with a user name is not linked**: `https://clickplanet.lol@evil.example`
  reads as this site and opens the other one.
- The punctuation that ends a sentence, and a bracket the address did not open,
  are left out of the link.
- **Only the balloon links.** The quote of a reply, the folded header's line and
  the phone's peek are buttons, so they show the text.

**A message says whose it is, and the page names it; the client sends no name.** A message, a quote and a reaction
carry account ids (`authorAccountId`, `ChatQuote.authorAccountId`, `ReactionCount.reactorAccountIds`), and the name,
its color and the crown are the account's nameplate, read from player by account id (see
[Nameplates](nameplates.md)). A player with a username is shown under it. Every other account is a guest, shown as
`guest_` and a 6-hex code the server drew once for that account (`guest_a1b2c3`, `GUEST_PREFIX`) — no username starts
with the prefix, so a guest cannot pass for a player, and no two accounts share a code. **A name is one account at one
moment only**: a rename frees it and another account can take it, so nothing here tells a player by its name.
**An account the other players cannot name** (deleted, or asked deleted) reads `[deleted]`, in grey, with no card to
open and nothing to report; what it said stays. **Nothing about the sender's address is public**: the `#tag` beside
every name is gone from the wire. **A message waits for its names**, its author's and its quote's, so no line shows a
blank name: an author online is named by the roster at once, any other in one read. The composer asks nobody for a
name; its foot reads "as <username>", or for a guest "as a guest" until its first message comes back, then the
nameplate of the account it posted as (`accountSentUnder`). The client still keeps a UUID in
`clickplanet-chat-identity` (`chatIdentity.ts`, `useChatIdentity.ts`, held by
`ChatPanel`): it is the customer id the GIF search sends KLIPY. A name stored
there by an older build is dropped.

**`SendMessage` and `React` always carry the click token**, guests included:
the server refuses a caller with no account (`unauthenticated`). So
`ChatServiceBackend` calls `token()`, which mints when none is held, as a click
does — chatting before the first click costs a Turnstile check. A token the
server refuses is dropped and the call made once more with a fresh one (a
refused call posted nothing, so this cannot post twice); a second refusal, or a
mint that failed, is `ChatNoSessionError`, and nothing is sent. `PlayScreen` reads
the username and the account id off the `AccountStore` and hands both to
`ChatPanel`: the name for the composer's foot, the id to tell the player's own
messages. **A message is yours when its id is in `mine`, or its
`authorAccountId` is your account** (`useRoomLog`'s `own`): the id the
`AccountStore` read from the profile of a signed-in player, or, for a guest,
the account of the last message it sent (`accountSentUnder`). The badge, the
peek and the sound all ask `own`. Never the name: another account can hold the
name you left, and its messages are not yours. A guest's very first message
can ping if its broadcast beats the answer.

**`sendMessage` is the one call that is not wrapped in `retrying`.** A retry
after a connection dropped mid-request would post the message twice, visibly, to
everyone; a message the player can retype is the cheaper failure. `getHistory`
is retried like every other read.

The refusals map to their own error classes and are reported **inline in the
composer, not as a modal** — unlike a refused click, the text is still in the box
and the advice is one line:

- `resource_exhausted` → `ChatRateLimitedError`, chat's own bucket (one message
  every 3s), unrelated to the click bucket
- `permission_denied` → `ChatBlockedError`, the address is in `chat.blockedIPs`
- `permission_denied` with a `MuteRefusal` detail → `ChatMutedError`, an operator
  muted the account or its network; the composer says until when (the time, or
  the date and time past 20 hours). A muted reaction is undone and says the same.
  The detail's `kind` is what the mute takes away: the whole chat (`chat`), or a
  post with a GIF (`gifs`, the failure `gifs-muted`: "You may not post GIFs until
  …"), where the player still writes and reacts
- `invalid_argument` → `ChatRejectedError`, the server refused the content
- `not_found` → `ChatMessageGoneError`, the message a reply answers is no longer
  shown (see [Replies](#replies))
- `unauthenticated` twice, or no token to be had → `ChatNoSessionError`

The server always runs chat, so there is no "chat is off" error. **A history that
cannot be loaded hides the panel entirely** rather than showing a broken box:
`useRoomLog` goes to `unavailable` and `ChatPanel` renders nothing. So does a build
with no chat backend wired.

The composer **clears the box when the send starts, not when it lands**, and puts
the text back only if the box is still empty when a refusal comes in. Clearing on
success instead wipes whatever was typed while the message was in flight, which
is exactly what a fast typer does.

## Rooms

**Beside the World chat, each flag has a room** that only the accounts playing
for it read and write. The server checks the flag on every call (the backend's
[Rooms](../../backend/docs/chat.md#rooms)); the client only picks the room.

- **One `ChatBackend` is one room.** `ChatServiceBackend.flagRoom(flag)` is the
  same client for that flag's room: it names the flag (`flag_room`) on
  `SendMessage`, `GetHistory`, `MarkSeen` and `ListenForEvents`. The World names
  none. `React` needs none: the server reads the message's room.
- **A flag room's stream carries the identity token** (`identity()`, never a
  mint), as its history does. The World's stream carries none.
- **`PlayScreen` makes the room from the flag held** (`useAllegiance`), not from the
  flag picked: a visitor who never pledged has no room. It hands
  `ChatPanel` the room (`flagRoom`: the country and its backend), memoized on the
  flag, so a new flag is a new room.
- **A guest's flag tab is locked, to sell the sign-in** (`onSignIn`, which
  `PlayScreen` sets for a guest it can show `SignInPitchModal` to). The room still
  loads, so its tab wears its count, even while it is shown. `LockedRoom` shows
  no line of it: grey balloon shapes under a dark veil, the count, and "Sign in
  to join". The room plays no sound, gives no peek, and stays out of the folded
  panel's badge and the phone's Chat tab: a guest cannot read it, so that badge
  would never clear. The server still lets a guest read and post there.
  **A guest with no flag held gets the tab too**, named after the flag it plays
  for (`country`), with no count: a first visit has no account before its first
  click, so nothing can read the room for it. That visitor is the one the tab
  is for: a private window showed it no country tab at all.
- **Each room is a `useChatRoom`**: `useRoomLog` and `useSeenMark` with the seen
  mark, the unread count, the flash, the peek and the sound of its own log.
  `ChatPanel` keeps two, always mounted, and shows one. The folded panel's badge
  and the phone's Chat tab count both rooms; the folded line, the phone's peek
  and the sound come from either. The composer posts to the room shown, and a
  reply being written is dropped when another tab is picked.
- **The seen mark is per room**: `MarkSeen` and `GetHistory` name the room, and
  `useSeenMark` starts again from zero for a new one.
- **A flag room shows the announcements told in it**: today a flag mission its
  flag finished and a rally one of its players called, which the World shows too. The bombs, rounds, mutes, fortifies
  and champions are the World's alone. Each room's `useRoomLog` takes what its
  own history and stream carry, so nothing on the client picks the room.
- **`FailedPrecondition` is `ChatNotInRoomError`**: the player does not play for
  that flag any more, most often after a pledge on another device. Its stream
  ends with it too. **The stream then stops for good** (`openStream`'s
  `stopsOn`): a reconnect would only be refused again, and a reconnect loop from
  old tabs once overloaded the server (Oct 31 2026). `useRoomLog` goes
  `unavailable`, which takes the tab away (the World is shown again), and tells
  `PlayScreen` (`onLeftRoom`), which reads the flag again
  (`AllegianceSource.refreshAllegiance`). A new flag brings a new room; the same
  flag leaves the room closed until the next load.
- In fake mode `FakeChatBackend.flagRoom(flag)` keeps a log per flag, with two
  opening lines and a slower chatter. `fakeChat.leave()` in the console makes
  every flag room refuse the player, as a pledge elsewhere would.

## Replies

A message can answer another one. **The reply is a message in the one thread**,
with the beginning of what it answers in a small bubble above its balloon
(`ChatMessage.replyTo`, a `ChatQuote`: the id, the author's account, the
text). The server sends the quote on the message, so a reply still shows it once
the log has dropped the message it answers; its author is named by the nameplates, as a message's.

- **A button beside each balloon starts one** (`.chat-reply-add`, next to the
  reaction button and shown like it). `ChatPanel` holds the message being
  answered (`replyingTo`), the composer shows it above the box (`.chat-replying`)
  and takes the focus, and `OutgoingMessage.replyTo` carries its id. The cross
  and Escape drop it (`useEscape`, so on a phone Escape drops the reply before it
  closes the sheet).
- **`QuoteLine` draws both**, the bubble in the log and the bar over the box. It
  cuts the text at `QUOTE_MAX_LENGTH` (100) with `truncate`, and the CSS cuts the
  line where it ends. The name is in its author's color: `.chat-quote` and
  `.chat-replying` carry `--author-hue` like a message.
- **One level**: a reply to a reply shows the reply it answers, never a chain.
- **A reply opens a group** (`startsGroup`), so its head says who answers even in
  the middle of its author's run. So does another account: a run is one `authorAccountId`.
- **A quote goes to its message** when the log holds it: a press scrolls the
  message to the middle and lights its balloon for `SPOTLIGHT_MS` (`jumpTo` in
  `ChatLog`, which finds the line by `data-message`). With the message gone from
  the log the quote is plain text.
- **The reply goes when the send starts and comes back with the text if the
  message is refused**, like the box. A reply to a message the server no longer
  shows is `ChatMessageGoneError`: the composer says so and the reply is dropped,
  so the text can go out as a plain message.
- In fake mode one opening line is a reply, and every third line after it
  answers a random earlier one.

## Removed messages

**An operator can remove a message** (the back office, on a report). It keeps its
place and its author, and reads "This message has been deleted" (`chat.removed`), in italics. So does the quote of every reply to it.

- **The server never sends the text again**: the history answers `removed` with
  no text and no reactions, on the message and on a quote.
- **The stream sends `message_removed`** with its id, and `useRoomLog` empties the
  message and every quote of it at once (`withRemoved` in `domain/chatLog.ts`).
- **Nothing more can be done with it**: no reaction, no reply, no report.
- A removal missed while the stream was down shows until the next page load: a
  catch-up only adds what the history holds.
- In fake mode `fakeChat.remove()` in the console removes the newest line, and
  `fakeChat.remove(id)` a given one.

## GIFs

**A message can show a GIF from KLIPY instead of a text.** The "GIF" button beside Send opens `GifPicker` above the
composer: what is trending, a search field, and a grid of results. A click sends the GIF at once, alone (the server
refuses a GIF with a text; see the backend's [Chat](../../backend/docs/chat.md#gifs)), as a reply when one is open,
and leaves what was typed in the box. Escape or the cross closes it.

- **The browser asks KLIPY itself** (`backends/klipyGifs.ts`, behind `GifSearch` in `gifs.ts`): KLIPY's terms forbid a
  server between the player and it, any cache, and any change to a media address. Trending with no words, a search
  350 ms after the typing pauses (`useGifSearch`), 24 a page, the next page once the grid's end comes near. It sends
  `content_filter=medium` (G and PG), the flag's country as `locale`, and the chat id (`chatIdentity.ts`) as
  `customer_id`. Once the message is sent, `markShared` tells KLIPY which GIF and which words (its share trigger).
- **Each result is KLIPY's small size**: the `sm` webp, else the `sm` GIF, about 220 px wide, the one the grid
  shows and the message keeps. An ad (`type: "ad"`) is never shown: ads are off for the key, and a result that is
  one anyway is left out.
- **The search field says "Search KLIPY"**: KLIPY's attribution asks for that placeholder.
- **A guest is asked to sign in** ("Sign in to send GIFs", `onSignIn`, as for the flag's room), and nothing is
  searched.
- **Off with no `VITE_KLIPY_KEY` at build**: no button.
- **In the log a GIF is an image** in the balloon's outline and corners, at its size fitted in 200×200
  (`fitted`, `@clickplanet/ui/chat/chatLog.ts`), so its line holds its place before it loads. Where only words fit (a quote, the
  peek, the toast, a report) it reads "GIF" (`wordsOf`, `app/chat/wordsOf.ts`). A removed GIF is a removed message:
  `withRemoved` drops it from the message and every quote.
- **In a short panel the grid gives way, never the log**: the log keeps its 120 px and the grid shrinks to one row.
  **In the phone's sheet it is the other way: the log gives way**, down to nothing. Held sideways the sheet is 390 px
  high, and a log held at 120 px pressed the picker down to its search field while the grid ran on under the composer
  and off the screen (a player's report, Nov 22 2026). **The picker never draws past its own box**
  (`overflow: hidden`), so a grid with no room is cut inside it, never under the field.
- In fake mode `FakeGifs` draws coloured SVGs; "nothing" finds nothing and "fail" fails.

## Reactions

A message carries reactions from a fixed set, `chat.v1.Reaction`: the proto enum
is the list, and the backend refuses any other.

- **Drawn from our own images, never the system's emoji font**, which looks
  different, or broken, on every platform (Windows most of all). They are
  Google's Noto Emoji (Apache 2.0), vendored by `npm run reactions`
  (`scripts/generateReactions.mjs`) from a pinned commit into
  `static/reactions/` under content-addressed names, with
  `app/chat/reactionsAsset.ts` generated beside them. **A new reaction** is a
  value at the end of the proto enum, a line in the script's `REACTIONS`, and a
  run of the script. A reaction this build has no image for is not shown.
- `ChatLog` shows the counts under each balloon (`ReactionBar`), and a button
  beside the balloon (`AddReactionButton`) that opens the picker. The button
  shows on hover; a touch screen has no hover, so there it stays, faint. The
  picker closes on a pick, on Escape and on a click elsewhere.
- **A chip says who reacted while the pointer rests on it**, or while it holds
  the focus: the reaction's name, then the players under it (`whoReacted`,
  `ReactionWho`). The accounts come from the server on the count itself
  (`ReactionCount.reactorAccountIds`), oldest first, cut at 20, and the popup names them from the nameplates, so a
  rename shows here too. `count` is what says how many gave it, so the popup ends on
  "and N more" whenever it has fewer names than that — a long list the server
  cut, somebody nobody can name, or one not read yet. It is drawn in a portal on the body, not beside the chip: the log
  both scrolls and clips. Anything that
  moves the chip — a scroll, a resize — closes it rather than making it follow.
- **`mine` is only known from a call.** `GetHistory` sends the reader's token
  (`SessionProvider.identity()`, never a mint) so the server can mark the
  player's own; `React` answers the counts with `mine` set. The stream is
  nobody's, so `mergedReactions` keeps what the log already knew. A player
  whose click token is not held yet when the history loads is named by its
  identity token instead (see [Sessions](sessions.md)); one with neither sees its own reactions
  unmarked; the server treats a second "on" as nothing, so a click still ends
  right.
- `React` goes out with the click token, minted when none is held, like a
  message: every caller reacts as its account, guests included.
- **Each message keeps its reactions' version** (`reactionsVersion`). The
  server publishes tallies with no lock, so two frames can arrive in the wrong
  order: `applyReactionsChange` (a frame) and `applyReactionsAnswer` (the answer
  to this player's own reaction) drop one older than what the log holds.
- `useRoomLog.react` shows the change at once (`toggledReactions`), then takes the
  server's answer, or undoes it when refused. A message the server no longer
  shows reads as `ChatMessageGoneError`. It puts this player's own account in and
  out of the popup's list too: the account id the page holds, or the account a guest posted as
  (`accountSentUnder`), read through a ref, so a guest learning its account builds no new callback.
  Without one the reaction is counted and nobody new is named, until the
  answer lands.
- A reaction is not a new message: `ChatLog` shows the "New messages" pill only
  when the last message changes, the unread count counts messages and
  announcements, and the sound only messages.

## Announcements

The chat also shows lines nobody sent: `ChatEvent.announcement` on the stream,
and `GetHistoryResponse.announcements` beside the messages. Ten kinds today:
`bomb`, every bomb that went off, `tsunami`, every wave a bomb at sea raised ("🌊 France's bomb raised a tsunami on
Spain and Morocco", `TsunamiLine`, after its bomb's line), `mute`, every mute an operator gave,
`round`, every round of a season that closed, `fortify`, every landmass of 50
tiles or more a flag fortified, `champion`, the country that won a season,
`flag_mission`, every flag that finished its mission of the day, in the World
and in that flag's room, `knock_out`, every flag an arena knocked out
("👑 Germany knocked out France", `KnockOutLine`), and `rally`, every rally a player called, in its flag's room
("📣 le professeur calls a rally in Tasmania", `RallyLine`, the landmass named as a fortify's; see [Rally](rally.md)),
and `board_switched`, the world's map moved onto a larger board ("🌍 The world grew: 4× more ground. Every country kept
its land.", `WorldGrewLine`, the times rounded from the two boards' tile counts; see [The board the page
draws](board-reload.md#the-world-grew)), and `move`, in the World, a player who moved every tile it held to the flag it
paid for (`{"name", "country", "tiles"}`: "🚚 Raph moved 1,240 tiles to Bavaria", `MoveLine`; see [The move
offer](move-offer.md)).

- **Decoded, not trusted**: `decodedAnnouncement` reads the `kind` and parses
  the JSON `payload` into a typed `ChatAnnouncement`. A kind this build does not
  know, or a payload that is not the kind's, is dropped, so the server can ship
  a new kind first.
- **The payload is values, the client writes the sentence**, one catalogue line per case (see
  [Translation](i18n.md)), with the names in slots. A bomb line says what `BombNews` says. Both name the landmass with
  `translator().landmass`, as a fortify line does, not the country it belongs to: a bomb on Tasmania says
  "Tasmania", not "Australia". A bomb told before the payload had a `landmass` names the country. A bomb at sea names
  who dropped it and the fish its blast fried, in words in the reader's language (`Intl.NumberFormat`, compact and long:
  "24 billion"): "le professeur bombed the ocean and fried 24 billion fish". A wave it raised is the next line, a
  `tsunami` of its own (`{country, grounds}`, a millisecond after the bomb's, so `addAnnouncements` keeps it second),
  with no fish: "France's bomb raised a tsunami on Spain and Morocco". A bomb line told before the fish (no `fish` in its
  payload) keeps the words above, and one told before the tsunami had a line of its own names its `grounds` itself (see
  the backend's [The fish a bomb at sea fries](../../backend/docs/bomb.md#the-fish-a-bomb-at-sea-fries)). A mute line is the
  name and the length of its seconds (`muteLengthOf`, `domain/mute.ts`: the largest whole unit) and its kind: "has
  been muted for one hour", "90 minutes", "2 days", and for a mute of the GIFs (the payload's `kind`, `muteKind`
  here) "may not post GIFs for one day". A line with no kind, kept before kinds, is the whole chat's.
- **Kept apart from the messages** (`useRoomLog`'s `announcements`,
  `addAnnouncements`) and put in one list only to draw (`interleave`, by time).
  So a burst of bombs never pushes a message out of the log, and the sound and
  the "New messages" pill count messages alone. The unread count counts
  announcements too: a bomb while away is something missed.
  **Once the message log is full, `interleave` leaves out every announcement
  older than its oldest message**: the two logs are capped apart, so in a long
  session the older bombs piled up on top of the chat. The server does the same
  for the history.
- **Not a balloon**: `ChatLog` draws a centred line (`.chat-announcement`) with
  the bomber's flag and the time. It ends the run above it, so the next message
  says again who is talking.
- **A round is a gold card** (`RoundLine`, `.chat-announcement-round`): "Day 5
  is over!" (the reveal's words, lines of its own), the time, then one place
  per podium country: its medal, its flag, its name and the points it won. **A
  battle's round of its own is told as the battle's, never as a day**: ⚔️ for 🏁,
  "The battle is over!" or "The Final Battle is over!", and its times in a war chip
  ("×3"), since a round of its own is numbered apart from the days. The payload is
  `{number, finale, own, times, podium}`, `own` and `times` absent for a day (read
  as a day, ×1); the podium is the places ranked 3rd or better, ties included (the
  backend's [Announcements](../../backend/docs/chat.md#announcements)). A place
  with no country, or with a rank or points under 1, is dropped. Its time is the
  round's end.
- **A champion is a gold line** (`ChampionLine`, `.chat-announcement-champion`):
  🏆, the flag of each champion and "Germany wins Season 0" (the
  reveal's words, a line of its own). The payload is `{season, countries}`; a champion with
  no country is dropped. Its time is the season's end. The server keeps one a
  season, so it shows once.
- **A flag mission is a plain line** (`FlagMissionLine`): 🎯, the flag, "France
  completed its flag mission: Take 3000 tiles in 🇧🇷 Brazil (+6 season
  points)". The order is `partsOf(order).line`, the words of the Missions tab
  and of the moment the flag's own players see (`FlagMissionDone`). The payload
  is `{country, points, mission, ground | rival, goal}`, decoded as a
  `FlagMissionOrder` whose progress is its goal; a `mission` this build does not
  know has no order, and the line only says it was done. A line with no country
  or no points is dropped.
- In fake mode `main.tsx` hands every `FakeBackend` bomb to
  `FakeChatBackend.announceBomb`, with a chatter of its flag as its dropper and a guess at the fish at sea (14 billion
  at the median), then a `tsunami` line with the grounds its wave reached, read off the board's borders.
  `closeDay()`, `closeBattle()` and `closeFinale()` announce their round through
  `FakeChatBackend.announceRound`, and `closeFinale()` its champion through
  `FakeChatBackend.announceChampion`, once a season as the server does.
  `FakeMissionsBackend.listenForFlagMissionsDone` hands the flag's mission, once
  done (`finishMissions()` then a take), to `FakeChatBackend.announceFlagMission`,
  which tells it once in the World and in the flag's room.
  `fakeChat.mute()` in the console announces a mute of the player for an hour
  and refuses its posts and reactions until it ends; `fakeChat.mute(600, "Ana")`
  only announces somebody else's. `fakeChat.mute(600, undefined, "gifs")` refuses
  the player's GIFs alone, and announces it as such.

## Saying that a message landed

The globe is what the player is looking at, so an arriving message has to catch
the eye without stealing it. Four things say it, each for a different glance:

- **A message lights up as it comes into view.** `ChatPanel` holds the ids in
  `flashing` for `FLASH_MS`, matched to the `chat-message-glow` animation,
  and `ChatLog` turns that into a class. What lights up is what `idsSince`
  reports as unseen, so the same rule covers one message arriving into an open
  panel and a whole backlog the moment a folded one is unfolded.
- **Your own message never flashes.** `useRoomLog` keeps the ids `sendMessage`
  returned in `mine` and `ChatPanel` filters them out — you know you sent it.
  This is the only reason `mine` exists.
- **A folded panel breathes.** `chat-waiting` puts the accent on the title, pops
  the unread badge (remounted on every count change, so it replays per message)
  and pulses the panel's own border and glow. It is a slow breath rather than a
  blink: this sits over a game. On a phone the badge is on the Chat tab.
- **The newest line is quoted under the folded header**, in its author's colour.
  It is `aria-hidden` — a screen reader gets the count from the badge and the
  text from the log, and the quote would only say it a third time. **On a phone
  it is a peek over the dock instead** (`.chat-toast`): the newest line, as a
  balloon, for `TOAST_MS` (4s) after it lands, and a press opens the chat. It sits
  12px above the dock, at the height the dock publishes (`--dock-drawn-height`), so it
  rises when the dock grows. It is
  a button named by the line it quotes, since it is the only thing on screen
  that opens the chat from it.

## What was missed since the last visit

**The server keeps until when each account saw the chat**, so the badge on
arrival counts what was said while the player was away: messages and
announcements, not the player's own messages. See the backend's
[Seen](../../backend/docs/chat.md#seen).

- **A time, not an id.** `GetHistory` answers `seenUntil`; `useRoomLog` hands
  `ChatPanel` the time to count from (`seenAtLoad`), and `unseenAfter` counts
  the lines after it, open or not. A history with no mark is a first visit:
  nothing counts, and the newest line of the history is sent as the mark, so
  the next visit has one even if the chat is never opened in this one.
- **Opening the chat marks nothing.** On a wide desktop it is open from the start,
  and a phone's sheet used to open on the newest line: either way the player
  was shown the bottom and nothing above it. So `ChatLog` opens on an **Unread
  line** (`.chat-unseen`) above the first line after the mark, with a little of
  what was read above it, and shows the "New messages" button while there is
  more below. The line is placed once, as the log opens, and stays while the
  player reads down from it; nothing missed, no line, and the log opens on the
  newest as before.
- **Seen is what was scrolled into view.** On every scroll, resize and new
  line, `ChatLog` finds the newest line whose whole height has been on screen
  (`data-at` on each line) and reports its time through `onSeen`. A line that
  lands while the log is pinned to the bottom is on screen at once, so it is
  seen at once. "New messages" goes to the newest line, and so marks
  everything. Nothing is reported while the page is hidden (`watching`, from
  `usePageVisible`): a tab left open overnight would mark everything seen.
- **The mark is the time of the newest line shown, never "now"**, which would
  count as seen a line that lands while the call is in flight.
- **`useSeenMark` sends it at most every `SEEN_DELAY_MS` (2s)**, so a fast
  scroll is one call, and at once on `pagehide`, over a keepalive client.
- **It is read and kept as the identity token** (`identity()` for the history,
  `heldIdentity()` for the mark; see [Sessions](sessions.md)): a click token lives
  an hour, so on the next day's visit the identity the cookie resumes, with no
  Turnstile check, is what says who is asking. The mark sends the token in hand
  and never resumes or mints one, since it also goes out as the page closes. A
  refusal for want of an account is silent: a page with no session has nobody
  to keep a mark for.
- In fake mode the mark starts 2.5 minutes back, so two of the opening lines
  count as missed.
- jsdom lays nothing out, so every line counts as on screen in a test. The
  tests of the Unread line stub the layout: lines 50px tall in a log 150px tall.

**The log is never yanked down under someone who scrolled up to read.** It
auto-scrolls only while it is pinned to the bottom (`PINNED_SLACK_PX`);
otherwise a "New messages" pill appears and scrolling back down, by the pill or
by hand, dismisses it.

Every one of these animations is dropped or reduced under
`prefers-reduced-motion: reduce`, keeping the colour and losing the movement.
