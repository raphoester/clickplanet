# Clip stats and the Lab

Two pages under Clips read the daily snapshots of the posts' numbers (the backend's [The posts'
numbers](../../backend/docs/post-stats.md)). **The backend keeps the rows as Zernio answered them, and the page counts**,
as the home page counts from the ledger.

## Clip stats (`src/clips/`)

- **A metric Zernio adds is a column at once**: `tableOf` makes the columns from the rows, and nothing on the way names
  a metric. A list or a map is one cell of JSON.
- **The numbers are not public**: they live behind the admin gate, never in the repository or its workflows.

## The Lab (`src/lab/`, `#/lab`)

The numbers of the [video lab](../../../docs/video-lab.md), for the owner's verdicts: each experiment on each platform
against the control of the same days, and each day's arrivals by platform.

- **A post's arm is its `record.post.experiment`**. A post with none (a clip from before the lab, a battle teaser, a
  post made by hand) is left out.
- **Each post is read at its last row at 7 days old or younger**: its views by day 7, or now if it is younger.
- **A row with no numbers yet is not read**: while Zernio syncs a post its analytics are `null`, and counting them as 0
  views would be wrong. Any field of Zernio's answer can be `null`.
- **Each experiment has its own control**: the control's posts on that platform on the UTC days from the experiment's
  first post to its last.
- **No day before 2026-11-20**: the lab's start, and the first day TikTok's and YouTube's arrivals were told apart.
- **A share is the median of the posts'; a rate per 1,000 is the sum of the acts over the sum of the views**, so a rare
  act, a follow, still shows.
- **TikTok's signs are read only on the posts whose business numbers came** (24 to 48 hours); "too young" counts the
  others.
- **A young post is one out under 7 days ago**, not one with `ageHours` under 168: with one snapshot a day, a post's
  last row at 7 days or younger is at 6 days and some hours, so every post would stay young.
- **Each read is apart**: arrivals, push asks or alerts that fail leave the posts shown.
- **One colour per experiment, the same in every chart**, given by the sorted names; past the sixth, ink, as no seventh
  hue reads apart. The charts are hand-made SVG as wide as the panel, so a phone scrolls none of them.

## The push ask

The numbers of [Web push](../../../docs/web-push.md) and of its ask, by device.

- **The first ask and the re-ask are counted apart.**
- **A day picked before 2026-12-09 (`PUSH_START`) reads two windows**: the fake door's yes showed no browser prompt, so
  it must never weigh on granted / yes.
- **An alert is counted by the time it was sent.**
