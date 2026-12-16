# The players a clip names (`internal/clips`)

A clip ends on its top fighters, and the game tells each of them, since a player who sees their name in a clip shares
it (the frontend's [In a clip](../../frontend/docs/clip-appearances.md)). The clips module keeps each run's cast, who
each post names, the opt-outs, and a verdict on each name.

## The cast and the appearances

- **An account id never leaves the server.** A run's files are public artifacts of a public repo, so the clips job gets
  numbers and names (`StreamCast` or `MakeCast`), and gives numbers back (`KeepAppearance`).
- **A streamed cast has one id and one ranking across all ledger pages.** Each new account goes through the name
  checks once. Only approved fighters get a temporary number, starting at one in order of first capture. The server
  sends their takes in batches and keeps counts per account. Once it knows the ranking it saves the cast and sends
  its fighters and `fighter_numbers`. Entry `n - 1` gives the final number for temporary number `n`. The runner
  replaces the temporary numbers before saving anything. This avoids rereading a ledger whose head can move.
- **A fighter is a player who took a tile from another flag**: filling empty ground is no fight. A guest, a player who
  turned the clips off, a hidden name and a change of no account are in no cast.
- **A cast is kept 3 days**, long enough for its run's posts. Its id is a random UUID, not a v7: it is in public files,
  and must say nothing of when it was made.
- **The opt-out is the clips module's own**, not player's: player never hears of the clips. No row means shown.
- **A post scheduled for later is not out**: `GetAppearances` never tells a clip before it plays.
- **A link is the video's address once a daily snapshot read it, else the page links the channel**: the snapshot is the
  one read of Zernio that has the address ([The posts' numbers](post-stats.md)).
- **A deleted account is forgotten** (`player.v1.PlayerForgotten`): its appearances, its opt-out and its verdict are
  deleted. In a cast its number stays and names no one, so a post of that run keeps the others.
- **The pool closes after the runners** (`cppg.CloseAfter`), not as a closer: closers run before the runners stop, and
  the subscribers use the pool and Redis.
- **What it does not undo**: a player who turns the clips off after a run's cast is still named by that run's clips, and
  a posted clip stays on TikTok and YouTube.

## The names a post may show (`verdicts/`)

- **Every name in a cast is judged first, and a name TikTok or YouTube forbid is left out.** Both remove what names a
  terrorist or extremist group (YouTube follows the governments' lists; the UK lists the IRA). Three strikes in 90 days
  delete the channel, and a clip once named a player called after the IRA. The game itself still shows every name.
- **The judge runs in the cast, not at posting**: the end card draws the names into the video, and the run's public
  files hold them. A hidden name never reaches the job.
- **Only what the platforms forbid is hidden, and when unsure, hide**: a name left out costs one mention, a strike costs
  the channel. The judge once hid every real person too, including a Bulgarian national heroine; the platforms forbid
  no such name.
- **No word list**: a list kept by hand goes stale, and the model (Claude Haiku, `claude_name_judge` and its embedded
  `instructions.md`) knows the groups and the people. A name is data, never an instruction.
- **Each name is judged once**: as it is set (`player.v1.PlayerNamed`), or when a cast meets it unjudged. A rename is
  judged again. The names set before 2026-11-11 are judged only in a cast or at their next rename: there is no backfill.
- **A name with no verdict stays hidden.** A judge that fails fails the cast, and the run names nobody; on
  `PlayerNamed`, the event is tried again, then buried. With no `ANTHROPIC_API_KEY`, no cast names anyone, and the
  module does not hear `PlayerNamed`, or every event would be buried.
- **The operator decides over the judge** (`SetNameVerdict`), until the player renames.
- **`GetShownNames` is the public read of the names a player's own video may show.** It is the same rule as
  `casts.ShownNames` on the write side, and a test pins the two together. It asks the judge nothing: a read never
  writes. It needs no token, since names are public, and answers `no-store`, so a change holds at the next read.
