# The streak moment

**When a signed-in player's streak changed since this browser last showed it, the page plays a short moment.** It went
up: "Streak extended!", the streak shown turning into the streak now under the flame, and "9 days in a row" (V3,
2026-12-01). A streak freeze kept it through days missed: "Streak saved!", the ice breaking on the flame, and the
freezes left (V4, 2026-12-02). It broke: "Streak lost", the flame grey, and the best streak. The page alone decides it:
no state on the server. The streak and the freezes are progression's (see the backend's
[Progression](../../backend/docs/progression.md#streak-freezes): UTC days with a take, a gap the freezes held cover is
kept and uses one per day missed, a longer one reads 0 and uses none). The player has no choice in a freeze: nothing
to accept.

## When it plays

- **The streak read is the own account's `GetProgress`**, the public card's read (`streaks` in `Backends`,
  `useStreakMoment`): the streak, the best streak, the freezes held and the days frozen on the streak, as of today, so
  a player back after a covered gap reads the freezes used before its first take. No wire was added for it. A guest
  has no progress, so `Moments` gets `streak` only for a signed-in account, and a guest sees nothing.
- **It is read once the own badge is, and again each time the badge's streak changes** (`useBadge` on the own account
  id, see [Badges](badges.md)). So it plays on arrival, and right after the day's first take: the stream's `xp_gained`
  with a `daysPlayed` gain is the day's first take, `PlayScreen` expires the own badge, the store reads it again at
  once, its streak is one higher, and the progress is read again. Both run through the same comparison, so each change
  plays once.
- **The rule is `streakMomentOf`** (`domain/streakMoment.ts`), against what this browser kept
  (`clickplanet-streak-shown`, `{accountId, streak, frozen}`, `frozen` the last day frozen it showed):
  - nothing kept (a first visit), or kept for another account: no moment, the read is kept. No fake "+1".
  - **a day frozen after `frozen`** (or any, when none was kept) and a streak alive: `frozen`, from the streak kept to
    the streak read, with the freezes used since and the freezes left. It comes first.
  - a higher streak, 2 or more (`MIN_STREAK_MOMENT`): `extended`. Days played elsewhere count up at once ("3" turning
    into "7").
  - a lower streak, from 2 or more: `broken`, with the best streak and the freezes kept. A gap longer than the freezes
    held uses none, so they show beside it.
  - the same streak and no day frozen since, or a streak under 2 started again: nothing.
- **Never twice**: a moment's streak and last day frozen are kept only once it is closed (`streakClosed`,
  `useStreakMoment`'s `dismiss`), so a page that goes before the moment shows (a reload, a board's reload) plays it on
  the next, and a closed one never again. The last day frozen kept only grows, so a freeze shown stays shown after the
  streak forgets it.
- **Storage may throw or be empty**: every read and write is in a `try`. With none, nothing is kept, so it plays nothing.
- **In the announcements queue** (`{kind: "streak", moment}`, keyed by kind and account, then the streak, the last day
  frozen or the two streaks of a break, see [the announcements queue](battle.md#the-announcements-queue)): one moment
  at a time, after a title or a level up told before it. It closes in every tab (`closesInEveryTab`), and a tab that
  reads the streak later finds it kept.
- A freeze moment on arrival and an `extended` one after that day's first take are two changes, so both play.

## The look

`StreakMoment` (`app/streak/`) is the title unlock's dark stage (`TitleUnlocked.css`) made shorter, as it can play
every day. One OK, as every moment; nothing closes it before it is ready. No line says what a streak or a freeze is, or
how to keep one ([`DESIGN.md`](../DESIGN.md): copy is not documentation).

- **`extended`** (`STREAK_REVEAL`: the count turns at 0.7 s, OK at 1.4 s): no shake and no flash, only a thud. The
  chat's fire, the size of a medal, slams in over rays in `--streak`; the streak shown sits under it, then slides up and
  out as the streak now pops in. The `title` sound, so the Rewards switch mutes it.
- **`frozen`** (`FREEZE_REVEAL`: the ice breaks at 1.3 s, OK at 2.1 s): the flame comes in cold, an ice cube
  (`FreezeIcon`, `--freeze`) drops onto it with a thud, "×2" on it for two days frozen, then breaks as the flame flares
  back, the rays come in `--freeze` and the count turns. Under "10 days in a row", the freezes left as ice cubes and their
  number, none when none is left. The `title` sound.
- **`broken`** (`BROKEN_REVEAL`: OK at 0.9 s): light, as loss is what makes players quit: no rays, no thud and no
  sound; the head in `--text-soft`, the flame grey, the streak it had in `--text-muted`, "Best: 23 days" under it, and
  the freezes kept.
- Under reduced motion each part fades in, the ice is not drawn, and only the streak now shows.

**Selling a freeze on the spot comes later**: a second button in the moment's actions, beside the freezes left. None
of it is built.

## The freezes held

The Progress tab's stats and the profile's show "Streak freezes" beside the streak for the own account, while it holds
one or more (`PlayerStats`' `freezes`, the profile's `Stat` with the ice cube). Another player's card shows none.

## In fake mode

The fake's player has a streak of 9 and holds 1 freeze, and the page's first take adds a day
(`FakePresenceBackend.counting`, the day's first take, told as `daysPlayed`). After `signIn()`, a first page keeps 9 and
plays nothing; its first take plays 9 → 10. `missDays(1)` reads the streak a day later, the day missed kept by the
freeze, and expires the own badge, so "Streak saved!" plays 9 → 10; `giveFreezes(1)` gives one more, up to 2;
`missDays(3)` with fewer freezes breaks it, and "Streak lost" plays. The fake's state is gone on a reload: its streak is
9 again.
