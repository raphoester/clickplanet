# Flag missions (`internal/flagmissions/`)

Every flag has one mission a day, which all its players do together, and which gives the flag season points. The
module hears the gamemaster's days and planet's takes and strikes, reads scoring's season table, and calls scoring to
grant the points. Neither scoring nor planet knows it. It tells each mission done (`FlagMissionDone`) to whoever
listens: the announcements show it in the chat.

## The days

- **A day is the gamemaster's, never a clock of the module's own.** Two cutoffs that happen to match are brittle (the
  owner). The module keeps each `DayStarted` it hears, and a fact counts in the day that runs at its time.
- **No day, no flag mission**: between two seasons, from a season's last cutoff to its end, and while any battle runs.
- **After an arena battle, the day is told only once the map from before it is back**, so the draw reads the world's
  map.
- **Accepted gap: a fact can come before its day.** The day and the facts come on separate streams, so a take in the
  first second of a day may find no day yet and count nothing.
- **The day before is the one numbered one less in its season**, not the day that ended as this one started. So a battle
  between two days does not break the chain. Before this rule, the day after a battle had no day before, and every flag
  got the least goal.

## The mission

**One mission a day for the whole flag. Done once, it gives the flag 3 to 10 season points.** It is drawn once, at the
flag's first take, strike or read of the day, from the map, the season's table and the day before then, and kept.

- **The fewer points the flag has won in the season, the more the mission gives**: the most minus (most − fewest) × the
  flag's season points ÷ the leader's. The flag missions are there to give the underdogs a chance (the owner). The size
  on the map no longer counts: it gave the biggest flag the least every day while a much busier flag got more.
- **The draw waits for the rounds before its day to be scored**, up to two minutes into the day. A flag draws at its
  first take, often in the first second, when the gamemaster may not have closed the day or battle before; the table
  would lack those points. The fact is told again until then. After two minutes the day is drawn from the table as it
  is: a fact retried 8 times (about four minutes) is dropped, and a stuck scoring must not cost the flags their takes.
- **The kind is drawn evenly between the ones the map allows**: tiles taken on a big ground, or shields of a rival broken.
- **A rival must have the shields for the goal**, else the day is a conquest. A goal cut to the few shields a rival has
  would ask next to nothing, and a goal past them could never be done.
- **A ground must have room for the goal** (tiles the flag does not hold), else the ground with the most room, and the
  goal cut to it. Before this rule a flag was told to take 8,000 tiles in a country of 3,536.
- **The goal is a part (30%) of what the team did to other flags the day before**: tiles another flag held and shields
  broken. A busy flag gets a big goal and a small one a small one. The goal follows the team, not one player.
- **A blank tile taken sizes nothing.** After a season's first day, a land rush on a blank map, every flag got a goal no
  team could finish.
- **The most goal cuts a goal no team finishes**, before the draw looks for a ground or a rival, so a cut goal finds more
  of both. **The least goal** (about ten minutes of one player's clicks) is for a quiet flag and a season's first day.
- **A fact told twice counts once.** Each flag's day keeps a ledger mark per kind, by position and index, since a
  spread's takes and a bomb's strikes share one position.
- **A bomb's strike of its own flag's shields is no shield broken.**
- **The fact that finishes the mission tells `FlagMissionDone`, once**, through the outbox in the transaction that
  counts it. A lost publish would never be told again.
- **The tables name no account**, so `PlayerForgotten` leaves them.

## The points

**The points are scoring's: the module asks for them from its own `FlagMissionDone`** (group `flagmissions-points`),
with scoring's `GrantPoints` under the mission's id. The outbox holds no message of scoring's.

- **The fact is the call's to-do.** It is acked only once scoring answers, so a crash before the answer loses no
  points. A call that fails for about four minutes buries the fact in `events:dead`, and the flag misses those points.
- **The grant's time is the fact's**, so scoring counts it in the books open when the mission was done, however late
  the call.
- **Scoring keeps each grant id for good**, so a fact told twice, or read again by a new group, grants nothing more.
- **A refusal for good is logged and acked.** The module keeps nothing of the answer, and the same call would be
  refused again.

### Redraw a day

A day kept with no mission is drawn again at its next take, strike or read, with the counts it kept. To redraw a
flag's mission by hand, delete its `flag_missions` row.

## The rules

**The numbers a mission is drawn with are one document in postgres**, edited from the backoffice or by the connector,
not constants in code (the owner). The formulas stay in code.

- **One document, no sets and no schedule**: nothing needs to switch it, since a battle runs between two days and no
  mission runs then.
- **A save plays at the next draw.** A day drawn already keeps its mission, so most flags use new numbers the next day.
- **A document that cannot play fails the draw**, and the fact is told again. A migration that adds a number must write
  a value for it in the document kept.

## The operator's reads

- **`ListFlagDays` answers each flag's day and mission, and what its players did**, so the goals and the points are
  tuned from numbers, not guesses (the owner). A window is 7 days at most: a day of every flag is about 15 KB of JSON,
  and a tool's answer must stay readable.
- **The module does not keep when a flag mission was done.** The chat's announcement has it.

## Why it left the missions module

- **The flag's missions need the gamemaster's days; a player's missions do not.** Kept in one module, they made a cycle:
  gamemaster → coins → missions → gamemaster. They also changed for different reasons.
- **The players' missions kept the name, the proto package (`missions.v1`) and the tables**, so no listener changed. The
  flag missions' consumer groups kept their old names (`missions-flag-takes`, `missions-flag-strikes`), so they read on
  from where they were.
- **Still to clean up**: the announcements read the old stream too (`cpredis.SubscribeMoved` from
  `events:missions.v1.FlagMissionDone`). Once that group has read all it left there:
  1. `XGROUP DESTROY events:missions.v1.FlagMissionDone chat-announcements-flag-missions`
  2. `DEL events:missions.v1.FlagMissionDone`

  With the old stream gone, `SubscribeMoved` starts on the new one.
