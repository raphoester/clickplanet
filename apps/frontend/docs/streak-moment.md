# The streak moment

**When a signed-in player's streak changed since the account last saw it, the page plays a short moment**:
"Streak extended!", "Streak saved!" (a freeze kept it through a missed day) or "Streak lost". The page alone decides
it: the server keeps no state for it. The streak and the freezes are progression's ([Streak
freezes](../../backend/docs/progression.md#streak-freezes)).

- **The streak is read from the own account's `GetProgress`**, the public card's read: no wire was added for it. It
  is read once the own badge is, and again each time the badge's streak changes. After the day's first take
  (`xp_gained` with a `daysPlayed` gain) `PlayScreen` expires the own badge, so the moment plays right after that take.
- **The rule (`streakMomentOf`) compares the read with what the account was shown**: the newest `streak`
  [guide](guides.md) mark, keyed by the streak, and the latest `streakFreeze` mark, keyed by the day frozen:
  - nothing marked: no moment (no fake "+1"), and the read is marked;
  - a day frozen after the one kept, and the streak alive: "saved", before any other;
  - a higher streak, 2 or more: "extended";
  - a lower streak, from 2 or more: "lost", with the best streak and the freezes kept.
- **Never twice**: what a moment showed is kept only once it is closed, so a page that goes before the moment shows
  plays it on the next load. The last day frozen kept only grows.
- **Nothing plays before the marks are known.** The old `clickplanet-streak-shown` key is not moved: it may name
  another account.
- **"Streak lost" is light: no rays, no thud, no sound, a grey flame.** Loss is what makes players quit.
- **No line says what a streak or a freeze is**: UI copy is not documentation ([`DESIGN.md`](../DESIGN.md)).
- **It plays in the announcements queue** ([Battles](battle.md#the-announcements-queue)), and closes in every tab.

**Not built yet**: selling a freeze in the moment, a second button beside the freezes left.

## In fake mode

After `signIn()`, the first take plays 9 → 10. `missDays(1)` plays "Streak saved!", `giveFreezes(1)` gives one more
(2 at most), and `missDays(3)` with too few freezes plays "Streak lost". A reload sets the fake's streak back to 9.
