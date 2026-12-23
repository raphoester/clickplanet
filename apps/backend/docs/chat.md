# Chat (`internal/chat/`)

**Chat is a bounded context of its own, not a feature of the tile game.** It shares the process, the transport and
the flags the game ships with (`shared/cpflags`), and nothing else: it never imports `internal/planet/`, and planet
never imports it. The policy it applies is [Chat moderation](../../../docs/moderation.md).

## The shape of the module

- **The same shape as planet: no `domain` or `adapters` layer, one directory per concept** (`messages`, `reactions`,
  `announcements`, `seen`, `mutes`, `removals`, `moderation`, `raids`, `judgements`, `feed`). `subscribers/` is the
  edge for events, `chatv1controller/` the edge for the wire. A read is a query under its handler
  ([Reads are queries](queries.md)).
- **A rule that needs no port lives in the `messages` root** (`Limits`, `Banned`, `AccountIDOf`, `NewRecord`), and is
  tested there, not through a use case.
- **Ids are injected, like the clock** (`IDProvider`), so tests assert exact ids. **A message id is text with no
  unique constraint**: it is not trusted to be unique, so `seq` orders messages.
- **Each store has a contract suite that runs on postgres and on an in-memory copy.** The in-memory copies carry the
  `testing` tag and never reach the binary. Use case tests use them, not hand-written fakes.
- **`send_message_usecase.Config` stays under `chat.Config.Service`**, so the `chat.service.*` keys do not change.

## Who posts

- **Every sender has an account, and a message keeps the account, never a name.** `SendMessage` needs the click
  token: no token, or a token with no account, is `Unauthenticated`. A guest has an account too. The page names each
  account from player's nameplates. So a rename shows on everything its player said, and a deleted account is no
  longer named (`[deleted]`). A stored copy of the name could do neither, and it outlived the account it named.
- **The wire carries account ids, never names**: the author, a quote's author, the reactors. A client that names a
  player (`ReportPlayer`) sends the id.
- **Every post introduces its sender to player** (`IntroducePlayer`): it gives a guest its code and says whether the
  sender is a guest. Nobody types a guest's name, so no guest can pass for a player or another guest. **Player not
  answering within a second refuses the post** (`Unavailable`).
- **Nothing the chat shows asks player** but that introduction: the history, replies and reactions read accounts from
  the chat's own tables.
- **The sender's address is kept for moderation and is never public.** A salted hash of it beside each name was
  removed: it changed with the network, and it told anybody which names shared one.

## What a message may say

- **Abuse controls run at the edge, before the message is decoded**, so a flood of malformed messages costs a sender
  what a flood of good ones does. They are `shared/cpconnect`'s, the click chain's too
  ([The shared interceptors](error-net.md#the-shared-interceptors)). `GetHistory` is not throttled: that would punish a page load.
- **A text is bounded in runes (280), must be valid UTF-8, and loses its control characters.** A newline once let a
  sender forge a line in the old log file, and postgres `text` refuses a NUL.
- **A character of a historic script is refused** (`cpscripts.Historic`): lines of wide cuneiform were spammed in Nov
  2026. Every living script, emojis and symbols pass.
- **A banned phrase is refused at send**, before player is asked: the first layer of moderation, and the only free one,
  built after a raid of Nazi slogans. The list (`messages.DefaultBannedPhrases`, plus `chat.service.bannedPhrases`)
  holds slogans, the worst slurs and symbols, never a name alone, so political talk stays. The folding (case, accents,
  look-alikes, leetspeak, separators, repeats) is `cpphrases`' ([Shared](shared.md)).
  - **In a message a phrase of letters matches only from the start of a word** (`cpphrases.InWords`), so "snigger"
    passes. **A one-word slur takes its endings** ("niggers"), so a word that begins with one is refused too
    ("niggardly"): the accepted price. A phrase of several words, or with a digit, must end where a word ends, so
    "white powerful" and "14880 tiles" pass. A digit listed in a phrase is that digit; a digit typed in a message reads
    as a letter ("n1gg3r").
  - **The refusal is the plain `ErrInvalidMessage`**, so nobody learns which phrase tripped and tunes a spelling
    against the list. The log names the phrase as listed, never the text or the address.
- **Refusal reasons are logged, never returned.**
- **The stored text is raw: the frontend must escape it.**
- **Chat's blocklist is config CIDRs** (`chat.blockedIPs`), not the vendored VPN lists, which cover `Click` alone.
  Extending them to chat is a wiring change: build the list in `describeModules` and hand it to both modules.

## Storage and the stream

- **Postgres is the chat's only copy**: no cache, nothing loaded at boot. Chat is low volume (one message per 3 s per
  address), so a write is one statement and a read one query. A message is inserted before it is broadcast.
- **The fanout keeps nothing.** It closes a stream too slow to keep up, and never skips an update on it. A client reads
  the history again each time its stream reopens.
- **`GetHistory` and `React` read the same window** (`messages.Window`): the newest `historySize` within the
  retention. A parity test pins it. Two messages of the same instant can reach a stream out of `seq` order; the client
  sorts by time.
- **No message is deleted by age, nor a removal, a judgement or a moderation action**: they are what the judge saw and
  did. **At 30 days (`chat.storage.retention`, 720h) a message loses its sender's address and
  user agent**, and players no longer see it: the row and its text stay. A reader of the address then finds none: a mute
  holds the account alone.
- **Reactions, announcements and ended mutes are still pruned at 30 days**: no judge reads them, and a kept message does
  not need them. A seen mark lives as long as its account.
- **A room closed 30 days ago goes, with its writers** (`rooms`, `room_writers`, by `closed_at`): its messages stay as
  every message does, and nobody sees them any more. An open room is never pruned.
- **A deleted account is taken off its messages** (`PlayerForgotten`): the account, the address and the user agent go,
  the text stays. Removals and judgements name no account. Its rows in `room_writers` are deleted. The moderation history deletes the actions on the account
  (see below).
- **`GetHistory` is a GET (`NO_SIDE_EFFECTS`) that answers `no-store`**: it seeds what the stream then keeps current,
  so a cached answer would miss the last minutes.
- **Chat has its own stream** (`ListenForEvents`, see [The live streams](live-streams.md)), and **sending is an RPC**,
  not a read on the stream: the RPC path has the interceptors.

## Announcements

**Lines with no sender**: the game's, which the [announcements module](announcements.md) builds and posts with
`chat.v1.InternalService/PostAnnouncement`, and the chat's own mute line.

- **A separate type and table, not a message with no author**: sharing a base would make every column of one optional
  in the other.
- **The chat knows no game**: it checks the id, the kind, a JSON object payload and the time, and never reads the
  payload.
- **The id is the fact's** (a SHA-1 UUID of what the line tells). `AppendOnce` keeps it once and publishes it the first
  time, so an event the bus delivers again adds nothing.
- **The payload is the template's values; the client writes the sentence.** A new wording or a translation needs no
  migration.
- **A client shows nothing for a kind it does not know, so a new kind ships server first.** On the server a kind is: a
  value of `announcement_kind` in a migration, a constant in `announcements.Kinds`, a name in `history_query`'s `kinds`,
  a value of `chat.v1.AnnouncementKind` with its case in `post_announcement_handler`, and the announcements module's
  `lines.Kind`. The parity test writes every kind through the store.
- **Announcements are capped apart from the messages, and once the messages fill the window none is older than the
  oldest message** (the `beginning` CTE in `history_query`). With two caps alone, 200 bombs reached days past 200
  messages and piled on top of the chat.

## Mutes

**An operator takes a player's chat away and leaves it the map** (`AdminService/Mute`). Its steps and lengths are the
policy's.

- **A mute has a kind: the whole chat (`Chat`, the zero value) or the GIFs alone (`Gifs`).** One concept, not two: the
  same table, rule, refusal and calls. A kind the proto does not name is `InvalidArgument`, never the whole chat by
  default.
- **By default a mute holds the account and its network**: the /64 over IPv6 or the address over IPv4, of the account's latest
  message. So a new guest in a private tab on the same line is muted from its first post. Never wider: Free Mobile's
  subscribers share a /32. **An IPv4 address can be a carrier's NAT**: the mute then holds the strangers behind it.
- **`account_only` mutes the account alone**, for a line shared by people who did nothing: a raid account's mute once
  held a home /64 with three accounts of another player. The cost: another account on the line, a fresh guest too,
  still posts.
- **Two decorators refuse before anything else** (`muting_send_message`, `muting_react`): a refused post is never named,
  kept or published. The whole chat's mute is asked first, so a player muted both ways is told the one that stops it
  writing.
- **The refusal is `PermissionDenied` with a `MuteRefusal` detail** (its end and kind). The blocklist's carries no
  detail: that is how the client tells the two apart.
- **A second mute is a second row**, so it never shortens one that ends later. **An unmute moves `muted_until` to
  now** and keeps the row, so the prune still takes it.
- **Every mute is announced through its own event** (`AccountMuted`, which the chat hears itself): the operator's call
  never fails on the announcement, and a mute that was not kept is never announced.
- **`GetMute` reads the network of the latest message**, not the request's, so a player that moved network may read
  otherwise than its next post is judged.

## Removals

- **A removal is a row of its own** (`chat.removals`), never a delete or a flag on the message: the message stays as
  evidence.
- **A removed message keeps its place and author, and loses its text and reactions**, in the history and in every
  quote of it. The text never leaves the server again but to the operator (`GetMessage`, `ListMessages`).
- **Nobody acts on a removed message**: a reaction or a reply to it is `NotFound`.
- **Every open stream is told** (`message_removed`). A client that missed it shows the message until its next load.
- **The operator's reads (`GetMessage`, `ListMessages`) read every message, however old**; only the players' are held
  to the last 30 days. `RemoveMessage` still refuses a message past the 30 days: no player is shown it.
- **`ListMessages` names authors on the server** (`author_name`): the backoffice and the connector cannot compose
  names. With an `account_id` it lists that account's messages alone; an id that is not a UUID is `InvalidArgument`,
  since read as everyone it would show other people's messages as the account's.

## The moderation history

**Every mute, unmute and removal is kept per account, with its reason and who made it, and never deleted by age**
(`chat.moderation`). The judge counts the steps from the last 7 days. A wrong decision stays in the audit history.
Its actions leave the sanction ladder. The decision id ties removals to the exact judgement and the mute id
lets chat lift just that mute. A later manual removal still stands. The restored text and reactions appear
on the next history read. A dismissal leaves any further action to a person.

- **It is written in the action's transaction**: never an action without its record, nor a record without its action.
- **A removal keeps a copy of what the message said** (its text or GIF address, never the sender's address), on purpose
  (the owner, 2026-11-06): Claude removes on its own, and the history reads alone. The copy is personal data, so the
  privacy page lists it.
- **Who acted is what the admin gate admitted**: the operator's account and the connected app (`Claude`). **The judge
  is no operator and a client of its own, `Claude judge`**, so the history tells it from the operator's calls. A call on
  the console listener is kept with nobody.
- **A forgotten account's actions are deleted**, and it is taken off the actions it took as an operator.
- **Raid mode is not in it**: the history is per account, and raid mode is nobody's.

### Who owns which history

**Each context keeps the history of what it does**: the chat its mutes and removals, player its renames.

- **Not one context hearing the other's events**: a record written in its action's transaction exists the moment the
  call answers. Through an event, player would need an outbox and the chat a subscriber, for a log only the operator
  reads, and a run would read its history before the record arrived.
- **Not a module of its own**: it would own no rule.

## Raid mode

**An operator closes the chat to guests for a while** (`SetRaidMode`): the second layer, against a raid of guest
accounts, which a mute holds only until the next private tab.

- **While it runs a guest's post is `PermissionDenied`, with no detail.** Signed-in players post; everyone reads and
  reacts.
- **Player is asked who posts only while raid mode runs** (`raiding_send_message`, inside the mute's decorator, so a
  muted caller is told its mute first).
- **One row at most, and it ends by itself at `ends_at`**: nothing runs to end it. **24 hours at most**; longer is the
  operator setting it again. A duration of 0 ends it now, and ending when none runs is no error, so a retry is harmless.

## The judge

**Claude Haiku reads every chat report support keeps, and the chat acts on it by the policy's steps**: the third layer,
and the only one that costs money, so only a report reaches the model.

- **Support tells each report (`PlayerReported`); the chat closes it with a call, support's
  `InternalService/DecideReport`.** Support is upstream and never names the chat.
- **The model is called through [arbitration](arbitration.md)** (task `chat.report`), which keeps the settings, the
  cap and a record of each decision. The chat keeps the case, the policy and the effect: `claude_judge` renders the report
  and the conversation, and the code below acts on the answer.
- **The cheap reads come before the model**, each a way out: a report judged already; a cheating report or a
  name's, left open for the antibot and the operator; a message judged in the last 30 days (many reports of one message
  are one judgement; an older one is past what players see, and is dismissed); the conversation; the operator's own
  account, never acted on. The judge reads the last seven days of history after the model answers.
  It locks those actions until commit so a reversal during the request affects the next step.
- **A report that names no message is read with the room around the player's latest message still shown.** Its own
  lines alone read as answers to nobody, to the model and to whoever reviews the case.
- **The model says what was said; the code says what it costs** (`judgements.Decide`, `Slate`). The model answers a
  category, whether it is severe, the message ids and a few words, held to a schema by structured outputs. The code
  counts the offence from the history's reasons (`offence N (chat|gifs)`) and picks the step.
  Repeat offences progress from 24 hours to 3 days to 7 days. The two longer mutes hold only the account,
  so other players on a shared network keep the chat. An earlier removal can carry a high offence number
  without a mute. A week therefore requires a prior mute of the same kind of at least 3 days in the window,
  taking any corrected step into account. Each sanction closes the report. Severity stays available for
  audit and recount. Only flagged reports left open raise a warning.
  When a previous judgement left the report open, the judge checks the message again before copying the verdict.
  If the message was removed, the new report closes on that removal alone. The original judgement stays intact.
  When a mistake predates other offences, chat recalculates those steps for future sanctions. The original
  reasons stay in the audit history and later mutes keep their original end times. Child safety, self-harm,
  cheating and doubt are never acted on: left open, flagged.
- **Only the reported player's messages, shown and not removed yet, are removed**, whatever ids the model names.
- **Every author is a label (`REPORTED`, `REPORTER`, `P1`…), never a name, account or address**, and every line is data
  the instructions say never to obey.
- **All of it or none**: the removals, the mute, its `AccountMuted` and the chat's own fact that it closed the report,
  `ReportJudged`, go in one transaction, through the chat's outbox.
- **The chat's subscriber to its own `ReportJudged` (`chat-reports-judged`) makes the call**, under the report's id,
  and acks once support answers ([the call rule](composite-layer.md#asking-another-module-to-change-something-a-call)).
  The pending fact is the call's to-do: a crash before the answer loses nothing, and support keeps the first decision
  of a report, so a call made again changes nothing. **A refusal for good is logged and acked** (`FailedPrecondition`,
  the report no longer kept; `InvalidArgument`): the chat keeps nothing of the answer. Any other error is no answer,
  tried again.
- **What may pass is tried again by the bus** (no answer, 5xx, 429, an answer off the schema). **What would fail again
  is left open and flagged**: a refusal (Haiku has no fallback model) or a 4xx, such as a GIF the API could not fetch.
- **With no `ANTHROPIC_API_KEY` nothing is sent** and every report is left open. The subscription keeps up all the same,
  so a key added later judges what comes after it, not a backlog.
- **The hourly cap (`arbitration.tasks.chat.report.callsPerHour`, 6) bounds the bill**: a flood held at the cap all
  month is about 4,320 calls, about $5.60, under the owner's $10 a month for every AI call. A spent cap leaves reports
  open, flagged.

## Replies

- **A reply keeps only the id of the message it answers**; the quote's text and author are read when it is shown, so a
  rename or a deletion shows on quotes too.
- **One level**: a reply to a reply quotes the reply alone.
- **Only a message in the window can be answered** (the rule `React` has), and **a reply stays in its room**.
- **The history quotes a message newer ones pushed out of the window**: the quote is bounded by the 30 days, not the
  window. Past them, the reply reads as a plain message.
- **The server sends the whole text; the client cuts it.**

## Reactions

- **A fixed set, the proto enum `chat.v1.Reaction`, and the number is what is stored**, so a value is never renumbered
  or reused.
- **A reactor is an account**: two accounts behind one address are two reactors.
- **`React` is on or off, not a toggle**: asking for what is there changes nothing, so a retry cannot flip it twice.
- **Each tally carries a version, bumped in the same statement as the change** (`chat.reaction_versions`). Tallies are
  published with no lock and can arrive out of order; the client keeps the highest version. This holds across
  processes, which an in-memory lock would not.
- **The stream sends all of a message's counts, not the difference**, so a client that missed a frame is right on the
  next. `mine` is always false there: the stream does not know who reads it.
- **A count names its first 20 reactors and `count` says the rest**, so a message everyone piles onto does not carry an
  id per reader.

## Seen

**The chat keeps, per account and room, until when it was seen**, so a player who comes back is shown what was said
while it was away.

- **A time, not a message id**: messages and announcements are two tables with two kinds of id, a message id is not
  unique, and a time still means something once the prune deleted its line.
- **The client sends the time of the newest line it showed, never "now"**: a message landing during the call would
  count as seen. The server cuts a time ahead of its clock to now.
- **It only moves forward** (`GREATEST`), so two tabs or a late request never move it back.
- **The mark and the history take the identity token, not only the click token**: a click token lives an hour, so a
  player back the next day holds none at load, the very visit the mark is for. A mark writes only the caller's own
  state, so it needs no proof of a Turnstile check.
- **No prune**: a row lives as long as its account and goes with it (`PlayerForgotten`).

## GIFs

- **A message shows a text or a GIF, never both** (`oneof body`). `text` kept its field number, so an older client
  reads and sends a text as before.
- **The client finds the GIF on KLIPY; the server keeps KLIPY's address and size as given**: KLIPY's terms forbid
  rewriting or caching the address. Any address that is not `https` on `static.klipy.com`, `static1.klipy.com` or
  `static2.klipy.com`, with no user name and no port, is refused, so no player makes a reader's browser load an address
  it chose.
- **A guest sends no GIF**: a guest account is free and a private tab is a new one, so a mute does not stop a guest.
- **One row in `chat.gifs` per message that shows one**, so a text has no empty columns. It goes with its message
  (`ON DELETE CASCADE`).

## Rooms

**Each flag has a room beside the world chat, and only the accounts that play for that flag read and write there.**

- **Who plays for which flag is planet's, asked on each call to a room** (`GetAllegianceOf`, one second). The chat keeps
  no copy, so a new flag counts at once. A temporary allegiance has its own room.
  World and clash posts check the current temporary flag in memory. An old tab cannot keep
  sending under the original flag or claim an event badge after leaving.
- **Every call to a room checks it**, the stream too once it has subscribed, so a pledge in between is caught. Not in
  the room is `FailedPrecondition`, and the client reads its flag again.
- **A closed flag's room is read-only** until its players pick another flag (see [The flags module](flags.md)).
- **Each room has its own window**, so a busy world never pushes a room's messages out.
- **A pledge to another flag ends the stream of the room left** (`RoomLeft`). The client must not open it again (see
  the frontend's [Live chat](../../frontend/docs/chat.md#rooms)).
- **The world shows every announcement; a flag's room shows only what was told in it.**
- **Mutes, the throttle, removals, reports and the retention are the same in every room.**
- **A room is not secret**: a new guest in a private tab can pick a flag and read its room.

### A clash's room

**Each clash has a room for its players to agree on the bets**, so they never haggle in the world. It is a room as a
flag's is, the same tables and the same code: replies, reactions, reports, GIFs, mutes, the throttle, removals, the
judge, raid mode and seen marks hold there as in the world. No second chat was written.

- **The room's key is `clash:` and the clash's id**, in the `room` column every room uses. No flag id holds a colon, so
  a clash's room is never a flag's. On the wire it is its own field (`clash_room`), never `flag_room`: a call names one
  room, and both is `InvalidArgument`.
- **The chat knows no clash: a clash's room is a room another module opens, with writers.** The chat keeps it in its
  own tables (`rooms`, `room_writers`), in its own words: `InternalService`'s `OpenRoom`, `AllowWriter`, `StopWriter`
  and `CloseRoom`, and a `RoomKind` that only says how the room is keyed. The chat calls no other module for it:
  the clashes speak only to the [announcements](announcements.md), which drive the room from the clashes' facts. A
  call from the chat to the clashes was refused: the chat speaks no game, and it made a cycle of modules.
- **Anyone signed in reads it; only its writers write**, and each write reads the chat's own table. A closed room is
  read-only for good, as a closed flag's. Its messages stay as every room's do, for reports. A room nobody opened has
  no writer and is not closed.
- **The writer facts come late, twice and out of order**: each clash fact has its own stream and group. So each change
  carries the clash's version, and only a newer one changes a writer, checked again in the statement that writes it, since a row nobody wrote yet locks nothing; a kick is a final stop, never undone, whatever
  version comes after it; a closed room never opens again; a writer's fact for a room nobody opened opens it.
- **The trade-off: a writer is stopped only once its fact arrives.** A kicked player may still write for the moment
  the event takes to reach the chat, usually under a second. The chat no longer waits on the clashes for every
  message, and a clashes outage no longer stops a room's chat.
- **A writer's change reaches that player's stream of the room at once, and a close reaches every stream of it**
  (`ChatEvent.access`, a `RoomAccess`): the page shows or hides the input without a reload. Only a fact that changed
  the row is told; a stale or repeated one says nothing.
- **`GetHistory` says whether the caller may write and whether the room closed** (`may_write`, `closed`): the page
  shows the input and the closed line from them. A server that knows no clash room leaves both false, so a new page
  on an old server only reads, and never posts a clash's message in the world.
- **The world shows nothing of a clash's room**, not even its lines: `Announcement.In` and `history_query` leave out a
  room whose key is a clash's. A flag's room's lines still show in the world.
- **The room's own lines are one announcement kind, `clash_fact`**, whose payload's `fact` names what happened: joined,
  left, kicked, bet (from → to), locked, won, cancelled. A new fact needs no migration and no new kind: the page shows
  nothing for a fact it does not know, so a fact ships server first (see [Announcements](announcements.md)).
- **The operator's reads name the room**: `GetMessage` and `ListMessages` carry `clash_room` beside `flag_room`.
