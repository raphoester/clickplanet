# The posts' numbers (`internal/publishing/internal/stats/`)

A snapshot a day of every post the game made, on each platform: its numbers as Zernio answers them, beside what the
post was (its metadata). The video lab and the operator read it on the backoffice ([Clip stats and the
Lab](../../backoffice/docs/lab.md)).

- **The publishing module takes it, in the server, not a workflow**: the server has the key, the posts and a clock,
  and a day missed is lost for good.
- **Daily, because a number read once tells nothing of a post's first day.** Zernio's TikTok business metrics
  (completion, retention, audience, follows) come 24 to 48 hours after a post, and only for posts active in the last 7
  days. Each row has the post's age in hours, so its first week can be drawn.
- **From 08:17 UTC** (`stats.DueSince`), when YouTube's Analytics quota starts again: a run at 05:41 UTC found it spent,
  and lost every retention curve. The runner asks every 10 minutes whether the day's snapshot is due, so a restart
  catches up the same day; a failure is tried again an hour later.
- **Every post of the last 4 weeks, whoever made it**: what each is about is in its metadata. TikTok's business
  metrics stop at 7 days, and a Short's views have about settled by 4 weeks.
- **Each answer is kept as it came**: the platform's entry with every metric, the ones no code knows too, and the
  metadata. A metric Zernio adds needs no change here. `version` names a row's shape; a change that is not additive is a
  new version.
- **A retention curve refused as busy past the backoff stops the curves of the run**: the quota is spent. The rows are
  still kept.
- **No analytics access fails the snapshot before any post is read**, and nothing is written: the numbers need Zernio's
  Analytics add-on.
- **TikTok's business lane is live when the commercial music library answers or a row holds a business metric, whatever
  the account's type says**: the type is what TikTok said when the account was connected, and it goes stale.
- **Nothing of it is public**: completion rates, audience countries and profile views live in postgres, behind the
  console listener and the admin gate. No workflow, artifact or log of the repository holds them.
- **A snapshot kept again replaces the one kept**, in one transaction. Nothing prunes them: a day is about 2 MB.
- **`GetPostLinks` answers each post's newest address**: the snapshot is the one read of Zernio that has it. The clips
  module links the posts that name a player with it ([The players a clip names](clip-appearances.md)).
- **No database, no snapshot**: the two lists are `FailedPrecondition`, `GetPostLinks` answers none, and posting still
  works.

**Not done yet**: the clips module's old `snapshots` tables, copied once by migration `20261110090000_snapshots`, are
still there. A later change drops them, once the copy is checked by hand.
