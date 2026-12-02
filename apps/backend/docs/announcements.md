# The announcements (`internal/announcements/`)

**The game's lines in the chat**: a bomb that went off, a province fortified, a flag knocked out, the world's switch
of board, a rally, a player's move to a flag it paid for, a flag's mission done, a day's or a battle's podium and a
season's champion. The module hears the game's facts, builds each line, and asks the chat to show it. The chat keeps,
shows and prunes the lines: see [Announcements](chat.md#announcements).

## Why a module of its own

Until 2026-12-01 the lines were the chat's own. The chat heard planet's, missions' and the gamemaster's facts and asked
scoring the numbers, so it spoke `gamemaster`, `missions` and `scoring` for the lines alone, which put it at tier 7 of
the order of the modules (see [Bounded contexts](bounded-contexts.md#a-module-publishes-its-root-package-and-hides-the-rest)).
The chat itself (messages, mutes, raids, the judge of the reports) needs only `player`, `support`, `planet` (the flag an
account plays for) and the flags the game ships with. Now it is at tier 3, and it knows no game: a line is a kind and a
payload to it.

- **The chat's language, not the module's.** The module calls `chat.v1.InternalService/PostAnnouncement`, in the chat's
  words; the chat never names the module. No module speaks the module's language: it has no proto package.
  `TestTheChatSpeaksNoGameAndNoModuleSpeaksTheAnnouncements` pins both.
- **The name is the chat's word for a line**: `chat.announcements`, `announcement_kind`, `chat.v1.Announcement`. It
  names what the module does, not where the line goes, so the Discord pings of [alerts](alerts.md), the game told on
  another channel, may join it later with a poster of their own beside the chat's.
- **The mute line stays the chat's.** A mute is the chat's own fact (`chat.v1.AccountMuted`), and its line names a
  `mutes.MuteID`: `account_muted_subscriber` and `announce_mute_usecase` still keep it in the chat, under the group
  `chat-announcements-mutes`.

## How a line is posted

**The module keeps nothing.** Each subscriber hears a fact, builds a `lines.Line` (an id, a kind, a time, a payload, and
the flag's room for a line told there too) and posts it: `rpc_chat_poster` calls `PostAnnouncement` and the event is
acked once the call answers.

- **The line's id is the fact's**: a SHA-1 UUID of what it tells (`ledger/<position>/bomb`, `rallies/<rally id>`,
  `seasons/<n>/champion`, …), the one the chat drew before the move, so a line kept before it is the same line. It is the
  call's idempotency key: the chat keeps each id once (`AppendOnce`) and shows it the first time. A fact told twice,
  or a call answered and lost before the ack, is one line.
- **A refusal is `InvalidArgument`**: an id that is no UUID, a kind the chat does not know, a payload that is no JSON
  object, no time. It is a bug, never a player's doing, so it is tried again and buried as any failure, and logged by
  `log_subscriber`, as the chat did with a kind it did not know.
- **Any other failure is tried again in place**, the chat or scoring down included: the facts behind it wait, then it is
  buried in `events:dead` after `redis.maxDeliveries`, as before the move (see [How long a fact is
  tried](composite-layer.md#how-long-a-fact-is-tried)). A line lost is a line missed, never the fact.
- **The kinds**: `lines.Kind` names the ones the module posts, and `rpc_chat_poster` maps each to
  `chat.v1.AnnouncementKind`. A new kind is a value in that enum and in the chat's `announcement_kind` (see
  [Announcements](chat.md#announcements)), then a `lines.Kind`, its line and its subscriber here.

| fact | group | line |
|---|---|---|
| `planet.v1.BombLanded` | `chat-announcements-bombs` | `bomb`, then `tsunami` for a wave, the dropper named by player (`announce_bomb_usecase`) |
| `planet.v1.Fortified` | `chat-announcements-fortifies` | `fortify`, a province of 50 of `earth-1`'s tiles or more |
| `planet.v1.FlagKnockedOut` | `chat-announcements-knock-outs` | `knock_out` |
| `planet.v1.BoardSwitched` | `chat-announcements-board-switches` | `board_switched`, the world's map alone |
| `planet.v1.RallyCalled` | `chat-announcements-rallies` | `rally`, in the flag's room, the caller named by player (`announce_rally_usecase`) |
| `planet.v1.TilesMoved` | `chat-announcements-moves` | `move`, the player named by player (`announce_move_usecase`) |
| `flagmissions.v1.FlagMissionDone` (`missions.v1`'s stream read first) | `chat-announcements-flag-missions` | `flag_mission`, in the flag's room too |
| `gamemaster.v1.DayEnded`, `BattleEnded` | `chat-announcements-days`, `chat-announcements-battles` | `round`, its podium read from scoring's `GetRound` (`announce_round_usecase`) |
| `gamemaster.v1.SeasonEnded` | `chat-announcements-champions` | `champion`, read from scoring's closed `GetTable` (`announce_champion_usecase`) |

A name is player's `IntroducePlayer` (`rpc_player_names`), as the chat asked it: a guest's code is drawn the first
time.

## The shape

```
internal/announcements/
  module.go                             Config (redis), NewModule: the subscriptions and the three clients
  internal/
    lines/                              Line (ID, Kind, At, FlagRoom, Payload), LineID, Kind, AccountID; Bomb, Tsunami,
                                        Fortify, KnockOut, Switch, Rally, Move, Round (DayOf, BattleOf, Placed), Place,
                                        Champion, FlagMission: each builds its Line, named after the fact it tells;
                                        RoundID and BookID, scoring's ids; FlagMissionID, missions'; RallyID, planet's;
                                        FakeResults and RecordedPoster (Posted, Shown) behind the testing tag
      rpc_chat_poster/                  Poster: chat.v1.InternalService/PostAnnouncement, one second
      rpc_player_names/                 Names: player.v1.InternalService/IntroducePlayer, one second
      rpc_scoring_results/              Results: scoring.v1.InternalService/GetRound and GetTable, one second
      usecases/announce_bomb_usecase/   names the dropper, posts the blast and the wave — Names, Poster
      usecases/announce_rally_usecase/  names the caller, posts the rally in its flag's room — Names, Poster
      usecases/announce_move_usecase/   names the player, posts the move — Names, Poster
      usecases/announce_round_usecase/  reads a round's results by id, posts its podium — Results, Poster
      usecases/announce_champion_usecase/ reads a closed book's table by id, posts its champion — Results, Poster
    subscribers/                        Timeout; one per fact above, and log_subscriber (the chat's, copied)
```

## The deploy that moved them (2026-12-01)

**Nothing lost, nothing told twice.** The module's groups kept the chat's names (`chat-announcements-bombs` and the
rest): a group is made from the start of a stream only when it does not exist, so each one reads on from the last fact
the chat's handled, and nothing is read again from the stream's start (see [Telling other modules what
happened](composite-layer.md#telling-other-modules-what-happened)).

- **A fact the chat read and did not ack** before the stop is pending in its group: the module's subscriber takes it
  back first at the boot (`XAUTOCLAIM` from `0-0`, whatever consumer held it). If the chat had kept its line, the
  line's id is the same, and the chat shows it once.
- **Two processes at once share each group**: every process reads as the one consumer `backend`, so a fact goes to one
  of them, and the id keeps a line posted by both once.
- **A call made before the chat's internal service is mounted fails** and is tried again: the boot's order of the
  modules does not matter.
- **Nothing to clean up by hand**: no group was renamed and no stream left.
- **No page changes**: `chat.v1.Announcement` and its kinds and payloads are the same on the wire. `chat.v1`'s
  `internal.proto` is new, generated by the frontend and the backoffice without using it.

**Config**: `announcements.redis`, the same Redis as every module's (see [Configuration](configuration.md)).
