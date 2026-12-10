# A newcomer's first box and first quiz

**An account made less than 10 minutes ago (`welcome.within`) gets its first box and its first quiz early, once
each.** In October 2026, 36% of new accounts left within two minutes, most at their 10th or 11th click, while the first
box and quiz came 4 to 8 minutes in: they never saw one. The box is the boxes' rule and the quiz the quizzes', each with
its own `within`; 0 turns it off.

- **The first box comes 1 minute after the account was made (`welcome.boxAfter`), and holds a spread.** The age is read
  off the account's UUIDv7 id, so it counts from the account, not from the click, and a restart does not move it.
- **The first quiz comes when a young account's click empties its bank, and a right answer pays shields.** Planet tells
  it as `ClickTried.dry`. A `ClickTried` that Redis refused is never heard, and the welcome quiz waits for the next.
- **Never a refill or a bomb.** A new account's bank is small (`newAccountClicks`) because one phone made an account a
  minute for a fresh bank; a welcome refill would hand that back, and a bomb would be a free strike per account. A
  spread click still costs a click, and a shield needs none, so a player with an empty bank can still use it. A guest
  gets its one refill when it signs in ([A guest's first sign-in](sign-in-refill.md)): that needs a new identity, not
  a new account.
- **The welcome passes the bonuses' gates**: a guest gets its spread and its shields, though both are rungs of the
  ladder.
- **A welcome that cannot pay its kind pays nothing, never another kind** (a spread weighed 0, a full pool or a full
  stack of shields). The boxes and the quizzes know no kind, so the welcome comes all the same.
- **Once per account, in memory**: each registry remembers the young accounts it welcomed, so a second click or a
  second empty bank pulls nothing forward. A restart can welcome a young account a second time.
- **Everything else is the ordinary offer**: the guests behind one scope share one entrant, so a private tab a minute
  buys no more than the hourly caps.
- **A rule change applies to the accounts met after it**; an account welcomed keeps its welcome.
