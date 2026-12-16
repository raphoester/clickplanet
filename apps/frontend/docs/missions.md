# Missions

The Missions place, the missions drawn on the map, the progress line and the cards. The rules are the backend's
[Missions](../../backend/docs/missions.md); the page only shows them.

- **The page never decides that a mission is done**: `done` is the server's. A mission done pays itself; nothing is
  pressed.
- **A guest sees its missions, and "Sign in to get it" on one done**: its pay waits for a sign-in within two days. An
  empty place says why ("Sign in to get missions.", "No missions right now."): an empty place looked broken.
- **One red for a mission's place**, the outline of a ground and the ring on a rival's tiles alike: one color for one
  concept (the owner). The ring is still, never beating, so it is neither the gold fortify ring nor the white front. It
  shows only zoomed in, since from orbit the painted flag already says whose the ground is. A cyan dot in a tile's
  corner was judged horrible.
- **The tile's and the territory's cards say which missions the red is for**: the red alone did not say why.
- **A first visit draws no mission targets**: its front is lit already ([The front](front-guide.md)).
- **`useMissionTargets` keeps its identity while the targets are the same**: each new list costs a scan of every tile.
- **The progress line shows one mission at a time**, kept while it moves and 3 s after; never the bank for the flag,
  which every take moves, so the line would never go. It gives way to every other Moments line and to the "Mission
  done" card.
- **The flag's mission wears its name as a sticker over the line's top edge**: beside the order, it took two lines in
  French and kept the width of one, half of it empty, and the order broke too.
- **A row's parts wrap, they never shrink under each other**: the chips wrap one by one, and the bar with its count
  is one group that goes under the chips when the line is short. A width threshold broke in English with long counts
  and two chips; wrapping holds for any count, language and width.
- **Rewards match their balances.** The list and the completion card show lime XP like the level bar and gold
  coins like the balance. Flag points remain a separate reward.
- **Done uses a gold chip with a check mark.** Keep the row at full strength so it still reads as a completed
  mission. The check mark distinguishes the reward from the Go button.
- **The missions are a store fed in `PlayScreen`, not by the place**, so the badge is right with the tab closed.
- **A read that started before a streamed slate is dropped**: it could put a paid mission back to unpaid and show its
  card twice.
- **The badge counts what is news**: a mission is news at each stage (drawn, done, paid) past the one last seen, kept
  on the account as `mission` [guide](guides.md) marks. No badge counts before they are known.
- **One "Mission done" card for all the missions a read paid**, never a card each.
- **The XP and the coins are the page's sum in the server's integer math**: goal × rate ÷ per, floored, from
  progression's `GetLevel.mission_rates` and the coins' `GetBalance`. A kind with no rate shows nothing.
- **A flag's mission done is cheered full screen to every player of the flag**, at the first read that says it is
  done; the page's first read tells nothing. When nothing said it, a player who finished one could not tell whether the
  points were granted.
- **`ConnectMissionsBackend` skips a mission whose kind it does not know, or whose reward is not `xp`.**

## In fake mode

The fake has no missions before the tab's first take: take a tile, then call `finishMissions()`, which puts every
mission one tile from done, so the next take finishes and pays them all.
