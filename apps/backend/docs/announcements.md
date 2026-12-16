# The announcements (`internal/announcements/`)

The game's lines in the chat: a bomb, a fortify, a knock-out, a switch of board, a rally, a move, a flag's mission
done, a podium, a champion, a clash opened and a clash ended. The module hears the game's facts, builds each
line, and asks the chat to show it. The chat keeps, shows and prunes the lines ([Announcements](chat.md#announcements)).

- **A module of its own, so the chat knows no game.** When the lines were the chat's own, the chat spoke `gamemaster`,
  `missions` and `scoring` for them alone, which put it at tier 7 of the modules' order
  ([Bounded contexts](bounded-contexts.md#a-module-publishes-its-root-package-and-hides-the-rest)). Now a line is a kind
  and a payload to the chat, and the chat sits at tier 3.
- **The module speaks the chat's language** (`chat.v1.InternalService/PostAnnouncement`), and the chat never names the
  module. No module speaks the announcements' language: it has no proto package.
  `TestTheChatSpeaksNoGameAndNoModuleSpeaksTheAnnouncements` pins both.
- **The mute line stays the chat's**: a mute is the chat's own fact (`chat.v1.AccountMuted`).
- **The module keeps nothing.** Each subscriber hears a fact, builds a line and posts it; the event is acked once the
  call answers.
- **A line's id is the fact's**: a SHA-1 UUID of what it tells (`ledger/<position>/bomb`, `rallies/<rally id>`, …). It
  is the call's idempotency key, and the chat keeps each id once, so a fact told twice, or a call answered and lost
  before the ack, is one line.
- **A refusal (`InvalidArgument`) is a bug, never a player's doing**: it is tried again and buried as any failure. A
  line lost is a line missed, never the fact.
- **The subscription groups keep the chat's old names** (`chat-announcements-bombs` and the rest): a group is made from
  the start of a stream only when it does not exist, so a new name would read every fact again from the stream's start.
- **A new kind of line** is a value in `chat.v1.AnnouncementKind` and in the chat's `announcement_kind` enum, then a
  `lines.Kind`, its line and its subscriber here.
- **A clash's room tells its facts as one kind, `clash_fact`** (`lines.ClashFact`), each fact a value of its payload's
  `fact` and a subscriber in `clash_room_subscriber`: a new fact needs no new kind. Its line is told in the clash's room
  alone (`InClashRoom`), and its id is the clash, its version, the fact and the account it names, so two players leaving
  in one version are two lines. Each fact has its own group (`chat-announcements-clash-rooms-<fact>`).
- **The announcements also drive a clash's room** in the chat's words: `ClashOpened` opens it with the organiser as
  a writer at version 1, `ClashPlayerJoined` allows the player, `ClashPlayerLeft` stops it, `ClashPlayerKicked` stops it
  for good, `ClashEnded` closes the room. They already heard the clashes and called the chat, so this adds no arrow
  between modules. The facts may come out of order: the chat keeps each writer's version (see [Chat](chat.md)).
- **A test clash (`test` on `ClashOpened` and `ClashEnded`) is told in its own room alone**: its room opens, takes
  its writers and closes as a real one's, but no `clash_opened` or `clash_ended` line reaches the world or a flag's
  room. The room's end line names the winner, never tiles: a dry run moves none.
