# The streak moment

**When a signed-in player's streak went up since this browser last showed it, the page plays a short moment: "Streak
extended!", the streak shown before turning into the streak now under the flame, and "9 days in a row".** It is the
first step of the retention plan (V3, 2026-12-01). The page alone decides it: no new call, no state on the server. The
streak is progression's (see the backend's [Progression](../../backend/docs/progression.md#the-stats): UTC days with a
take, a streak whose last day is before yesterday reads 0).

## When it plays

- **The streak read is the page's own badge** (`useBadge` on the own account id, see [Badges](badges.md)): `GetBadges`,
  public and `no-store`, read at load like every name's. A guest has no streak on the wire, so `Moments` gets
  `streakAccount` only for a signed-in account, and a guest sees nothing.
- **It plays on arrival, and right after the day's first take.** On arrival when the streak was extended since the page
  showed it (a take on another device, or in a tab closed since). After the take that extends it, because the stream's
  `xp_gained` with a `daysPlayed` gain is the day's first take: `PlayScreen` expires the own badge, the store reads it
  again at once, and the streak read is one higher. The take is the moment the player earned it, so the moment comes
  then, not on the next visit. Both run through the same comparison, so each rise plays once.
- **The rule is `streakMomentOf`** (`domain/streakMoment.ts`), against the streak this browser kept
  (`clickplanet-streak-shown`, `{accountId, streak}`):
  - nothing kept (a first visit), or kept for another account: no moment, the streak read is kept. No fake "+1".
  - the same streak: nothing.
  - a higher streak, 2 or more (`MIN_STREAK_MOMENT`): the moment, from the streak kept to the streak read. Days played
    elsewhere count up at once ("3" turning into "7").
  - a lower streak, or 1 (a broken streak, started again): no moment for now, the streak read is kept.
- **A moment's streak is kept only once it is closed** (`streakKept`, `useStreakMoment`'s `dismiss`), so a page that
  goes before the moment shows (a reload, a board's reload) plays it on the next.
- **Storage may throw or be empty**: every read and write is in a `try`. With none, nothing is kept, so it plays nothing.
- **In the announcements queue** (`{kind: "streak", moment}`, keyed by account and streak, see [the announcements
  queue](battle.md#the-announcements-queue)): one moment at a time, after a title or a level up told before it. It
  closes in every tab (`closesInEveryTab`), and a tab that reads the streak later finds it kept.

## The look

`StreakMoment` (`app/streak/`) is the title unlock's dark stage (`TitleUnlocked.css`) made shorter, as it can play
every day (`STREAK_REVEAL`: the count turns at 0.7 s, OK at 1.4 s): no shake and no flash, only a thud. The chat's
fire, the size of a medal, slams in over rays in `--streak`; the streak shown sits under it in `--streak`, then slides
up and out as the streak now pops in. The `title` sound, so the Rewards switch mutes it. Under reduced motion the fire,
the count and the line fade in, and only the streak now shows. One OK, as every moment; nothing closes it before it is
ready. No line says what a streak is or how to keep it ([`DESIGN.md`](../DESIGN.md): copy is not documentation).

## The freeze, next (V4)

The moment is built for more than one kind: `StreakMoment` in `domain/streakMoment.ts` is a union with one kind,
`extended`, and the component draws each kind's head from `HEAD`, typed by the kind. V4 adds a missed day saved by a
streak freeze: a kind such as `{kind: "frozen", …}`, decided from what the server says of the freeze, with its own head
("Streak saved!") and its own turn of the count, in the same queue and the same stage; the player has no choice in it.
Later the moment may also sell a freeze on the spot, as a second button. None of it is built.

## In fake mode

The fake's player has a streak of 9, and the page's first take adds a day (`FakePresenceBackend.counting`, the day's
first take, told as `daysPlayed`). After `signIn()`, a first page keeps 9 and plays nothing; its first take plays 9 → 10.
`localStorage.setItem("clickplanet-streak-shown", JSON.stringify({accountId: "account-you", streak: 8}))` then a reload
and `signIn()` plays 8 → 9 on arrival.
