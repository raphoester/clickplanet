# Live chat

The page's side of the backend's [Chat](../../backend/docs/chat.md). The log and the composer are shared with Country
Clicker (`packages/ui/src/chat/`, see [Shared packages](../../../docs/packages.md)) and take everything as props;
`app/chat/` holds this game's wrappers. The Discord bar over the log is in [Discord pings](discord-alerts.md).

- **The panel is always mounted, open or not, on a desktop and a phone**: it owns each room's history, stream, unread
  count and sound.
- **The player's last fold is kept and wins at every later visit**; with none, it starts folded under 1600px wide (see
  [The screen](screen.md)).
- **The log gives way, never the composer**: its minimum height is 0. A log held at 96px or 120px ran under the field
  with the keyboard up, and in the shortest panel. With the GIFs open on a desktop the log keeps 120px and the grid
  shrinks; in the phone's sheet the log gives way, since a phone held sideways is 390px high. The picker never draws
  past its own box.
- **The phone hides the Discord bar while typing or browsing GIFs** to leave some lines over the keyboard.
  The emote picker hides it on both layouts and scrolls inside the space above the draft.
- **The resized panel stays 16px clear of the dock**; under 1100px wide it sits above the dock.
- **A resumed stream reads the history again**: it adds what it missed and the reactions that moved meanwhile. A
  removal missed while the stream was down shows until the next load: a catch-up only adds.

## Drawing the log

Players on 2021 Android phones found the chat laggy. Measured on a phone's screen at a quarter of the CPU, the open
chat drew its whole log 5 times a second, about 960 lines a second, and the globe drew 40 frames a second under the
sheet; a key took up to 200 ms to show.

- **A line draws again only when it changes.** The shared log's lines are memoized: a line takes its message, its
  author's object and its own marks (flashing, picked, reported), and one object of the words and render props every
  line draws with. The page around the chat draws many times a second, and each of those drew every line.
- **So the game passes stable props**: words made once, render props that are module functions or `useCallback`s, and
  an `author` that returns the same object while the nameplate is the same (`authorOf` keeps one per nameplate). A new
  render prop draws every line again, which Country Clicker's inline ones still do: its room holds a few lines.
- **What a line shows of its author's nameplate it reads itself**: the guest's plain name, the crown, the emote are
  small components on the nameplate store. A render prop that read the nameplates would change with each of them.
- **The log reads only its authors' nameplates** (`useShallow`): a name read for a tag on the globe draws nothing in
  it.
- **The log asks for its authors' names, badges and looks as it opens and as each message lands.** A line asked for
  them each time it drew, and it no longer draws. Not on a timer, which reads on its own beside the page's other asks
  and splits their batches: in a quiet chat, a stale one waits for the next message, or for a tag that reads it.
- **A line names what may come after it draws**, the board's places and a flag opened or renamed since the build: an
  announcement and a line's flag read them through `useNamed` and the flags store, so they draw again as they come.
- **A new line restyles and repaints only itself.** The balloon that the next line goes on from has no tail, and the
  log marks it with a class (`chat-message-runs-on`), not `:has(+ .chat-message-cont)`: a rule on the next sibling made
  each new line restyle the whole log, 35–60 ms on that phone. The light on a new or spotlit line is a layer under the
  balloon that fades by its opacity, which the compositor plays: an animated `box-shadow` repainted the log in each
  frame of its 1.6 s.
- **On a phone held upright the globe draws nothing under the chat's sheet**, which hides it (see
  [Render on demand](render-on-demand.md#under-the-chats-sheet)).

## Sending

- **`MAX_TEXT_LENGTH` mirrors `chat.service.maxTextLength`**, counted in code points as the server counts runes. It
  bounds the composer; it is no defence.
- **Text is rendered as text, never as HTML.** The server keeps it raw, and React's escaping is what makes it safe:
  never use `dangerouslySetInnerHTML` here.
- **An address is a link only when written in full with `http://` or `https://`**: a bare domain stays text (telling it
  from two words needs a list of TLDs). **Never a guest's**: a guest account is free, so a mute does not stop a guest
  who posts links. **Never one with a user name**: `https://clickplanet.lol@evil.example` reads as this site and opens
  the other. Only the balloon links; a quote, the folded line and the peek are buttons.
- **`SendMessage` and `React` always carry the click token, guests included**, minted when none is held: chatting
  before the first click costs a Turnstile check. A refused token is dropped and the call made once more; a refused
  call posted nothing, so this cannot post twice.
- **`sendMessage` is the one call not wrapped in `retrying`**: a retry after a dropped connection would post the message
  twice, to everyone. A message the player retypes is the cheaper failure.
- **A refusal shows inline in the composer, not as a modal**: the text is still in the box. A mute says until when, and
  whether it is the whole chat or the GIFs.
- **The composer clears the box when the send starts**, and puts the text back only when the box is still empty at a
  refusal. Clearing on success wiped what a fast typer typed meanwhile.
- **A history that cannot load hides its room.** The first successful catch-up restores it and initializes the
  seen mark. Leaving a room cancels pending reads, and a late send or reaction from it cannot hide the next room.

## Names

- **The page sends no name; it names account ids from the nameplates** (see [Nameplates](nameplates.md)), so a rename
  shows everywhere at once. An account nobody can name reads `[deleted]`, with no card and no report.
- **A message waits for its names**, so no line shows a blank one.
- **The frame can arrive later.** The world and flag rooms use the same
  [name button contents](../src/app/cosmetics/social/SocialName.tsx) as the [online roster](who-is-playing.md).
  They read the current frame by account from the [batched appearance store](cosmetics.md#in-the-game).
  The static map artwork fits around one line of text. Reserve its vertical space before the read so a change
  keeps the reader's place. Only the name shortens beside the badges and time. The button opens the player card
  for a closer look. Quotes, previews and reports keep the text name.
- **A name is one account at one moment only**: a rename frees it. So a message is yours when its id is in `mine` or
  its account is yours, never by its name. A guest learns its account from its first message's answer
  (`accountSentUnder`); its very first message can ping if the broadcast beats the answer.
- **`clickplanet-chat-identity` is only the customer id the GIF search sends KLIPY.**

## Rooms

- **One `ChatBackend` is one room**: `flagRoom(flag)` names the flag on each call. `React` needs none: the server reads
  the message's room.
- **The room comes from the flag held, not the flag picked**: a visitor who never pledged has no room.
- **A guest's flag tab is locked, to sell the sign-in**, though the server lets a guest read and post there. It plays
  no sound, gives no peek, and stays out of the badges: a guest cannot read it, so the badge would never clear. **A
  guest with no flag held gets the tab too**, with no count: that first visitor is who the tab is for.
- **World and the player's flag room stay mounted**, so the folded badge and the phone's Chat tab count both.
- **`ChatNotInRoomError` stops the room's stream for good** (`openStream`'s `stopsOn`): a reconnect would be refused
  again, and a reconnect loop from old tabs once overloaded the server (2026-10-31). The tab goes, and the page reads
  its flag again.
- **Lobby is the first tab while the player has a seat in a [clash lobby](clashes.md#the-clashs-chat).** Joining a lobby
  selects it if Chat is open. Players can switch rooms, and each return to Chat selects Lobby again, including after
  switching menus on a phone. Lobby messages count toward the badge and play the usual chat sound.
- **The input shows only when the history says `mayWrite`.** An old server ignores the clash's field and would answer
  with the world's history and take a message into the world; it never sets `mayWrite`, so the page shows no input.
  A guest, a reader and a clash that ended get no input either; the server refuses their message anyway.
- **Then the stream keeps it current** (`ChatEvent.access`): a player's input shows once the chat counts them a
  writer and goes when they leave or are kicked, with no reload. So an organiser who just opened a clash sees the input
  only once their writer fact reached the chat; nothing is sent again. A live access wins over a history read that
  resolves after it.

## GIFs

- **The browser asks KLIPY itself**: KLIPY's terms forbid a server between the player and it, any cache, and any change
  to a media address. `markShared` tells KLIPY once the message is sent (its share trigger).
- **The search field says "Search KLIPY"**: KLIPY's attribution asks for it. A result that is an ad is never shown.
- **A guest is asked to sign in, and nothing is searched**: the server refuses a guest's GIF.
- **A GIF is drawn at its size fitted in 200×200**, so its line holds its place before it loads.

## Collection emotes

- **An emote is one ordinary text message.** [emotes.ts](../src/app/chat/emotes.ts) indexes the lines for Rivals
  and the [cosmetic sets](../src/app/cosmetics/cosmeticSets.ts). Each line must be unique across packs and stable
  across languages. It describes the picture so quotes, folded previews, reports and older clients remain readable.
  The picker sends through the same composer with the current reply, leaving a separate draft intact. Filtering,
  mutes, rate limits, delivery, removal and reporting all apply to the original message.
- **Art follows what the author wears now.** Only an exact whole line from a known player can become an emote.
  Until the same appearance read confirms the matching pack the balloon shows the words.
  Unequipping or switching packs restores the words even in history. Chat has no record of what was worn at send
  time, so equipping can also illustrate a matching line typed earlier.
- **A live emote can prompt an early appearance check.** Another player may have equipped the pack since the
  viewer cached a different pack or none. Chat shortens that entry's five-minute lifetime only for a live message.
  The next reader uses the usual batch, so reopening history never triggers an extra check on its own. If a
  read is already underway, keep the latest live pack hint for that author. A successful read that still differs
  queues one batched follow-up. A newer equipment change on this device or a change of reader clears the hint.
  Anyone can type the words, so both rooms and all packs share one early check per author every 30 seconds,
  including follow-ups. A failed read keeps the last confirmed appearance and the usual one-minute wait.
  A matching line gives no signal of a refund or removal. Those changes show on the next ordinary refresh.
- **Only the signed-in account's worn pack gets send buttons.** A guest can browse. An unworn pack appears only
  when the collection can preview it. The same check makes a verified picture in the log open its pack, so missing
  offers leave worn art usable without advertising a sale. The ordinary reaction chips below a message are separate.
- **Local verification.** In [fake mode](commands.md), chat and cosmetics read the same linked account at send time.
  Messages and reactions keep the author they had when sent. Signing in leaves earlier guest lines as text.

## Reactions

- **Drawn from our own images, never the system's emoji font**, which looks different, or broken, on every platform.
  They are Noto Emoji, vendored by `npm run reactions`. **A new reaction** is a value at the end of the proto enum, a
  line in the script's `REACTIONS`, and a run of the script. A reaction with no image in this build is not shown.
- **`mine` is known only from a call**: the stream is nobody's, so the log keeps what it knew.
- **Each message keeps its reactions' version** and drops a frame or an answer older than what it holds.
- **The "who reacted" popup is drawn in a portal on the body**, since the log scrolls and clips. Anything that moves
  the chip closes it.
- **A reaction is not a new message**: no pill, no sound.

## Announcements

- **Decoded, not trusted**: a kind or a payload this build does not know is dropped, so the server can ship a new kind
  first.
- **The payload is values; the page writes the sentence** from the catalogue (see [Translation](i18n.md)). A line kept
  before a payload field existed keeps its old words, so each line must read the older payloads too.
- **A plain line is one centred run of text** (icon, flag, sentence, time), in the world and every room: a line that
  wraps keeps its time after its last word, never pushed to the edge.
- **Kept apart from the messages and merged only to draw** (`interleave`): a burst of bombs never pushes a message out,
  and the sound and the pill count messages alone. Once the message log is full, an announcement older than its oldest
  message is left out, as the server does.
- **A flag's room and a clash's room show what was told in them alone**: each room's log takes what its own history
  and stream carry.

## Saying that a message landed

- **Four signals, one per kind of glance**, since the player is looking at the globe: a line lights up as it comes into
  view; a folded panel breathes (a slow pulse, not a blink, over a game); the newest line is quoted under the folded
  header, or as a peek over the dock on a phone. **Your own message never flashes**: that is the only reason `mine`
  exists.
- **The log is never yanked down under someone reading**: it scrolls itself only while pinned to the bottom, and shows
  a "New messages" pill otherwise.
- **Under `prefers-reduced-motion` each animation keeps its colour and loses its movement.**

## What was missed

- **Opening the chat marks nothing; seen is what was scrolled into view**: a line whose whole height was on screen, and
  never while the page is hidden (a tab left open overnight would mark everything). The log opens on an Unread line.
- **The mark is the time of the newest line shown, never "now".**
- **It is sent at most every 2 s, and at once on `pagehide`** with the token in hand: it never mints or resumes one,
  since it also goes out as the page closes.
- **A first visit counts nothing** and sends the newest line as its mark, so the next visit has one.

## Look

- **A balloon's tail and its flat corner are on the author's side, in logical sides**: the right in Arabic. The shared
  balloon (`packages/ui/src/chat/chat.css`) still draws them on the physical left; `ChatPanel.css` lays logical sides
  over it until the package does the same.
- **The composer's row is one height**: the field, Emotes, GIF and Send are all as tall as a one-line field, so their
  centres meet; a longer draft grows the field and the buttons stay on its last line.
- **The desktop resize grip shows only under the pointer**: at rest its light arc read as the panel's top edge cut short.
