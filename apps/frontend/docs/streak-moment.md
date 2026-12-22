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

## Restoring a streak

The announcement and the right to restore the streak have separate lifetimes. Closing the announcement records
the usual guide marks. The buyer's private `GetMyStreakRepair` read supplies the actual length, lost UTC day and
expiry. The public badge, personal best, guide marks and browser storage cannot establish eligibility.

While a repair is available, the one-time loss screen reads **Save your streak!** The main button
names the lost run and its Shekel price. **Continue without restoring** closes the announcement. The player can
still open a review from Bonuses or the Shekel balance while eligible. None of these screens counts down.

The server deadline still retires the offer on an open page. A verified [top-up](storefront.md#testing-shekels)
can extend it, so the receipt shows the freshly read deadline in local time alongside the repair action.
The buyer still has to confirm the spend.

A delivered repair removes any queued loss for this account, refreshes the badge and bypasses the cached
progress card. A pending spend or an approved top-up alone never advances the displayed streak.

## In fake mode

After `signIn()`, the first take plays 9 → 10. `missDays(1)` plays "Streak saved!", `giveFreezes(1)` gives one more
(2 at most), and `missDays(3)` with too few freezes plays "Streak lost". To test a fresh loss from the starting
one freeze, use `missDays(2)`. Choose **Continue without restoring**, open the Shekel balance and restore the streak from there.
A reload sets the fake's streak back to 9.
