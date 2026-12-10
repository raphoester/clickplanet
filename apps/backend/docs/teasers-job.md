# Battle teasers on TikTok and YouTube

Each battle is posted on the game's TikTok and YouTube about a day before it starts: its rule set's cards in a frame
that says when it starts, as a photo carousel on TikTok and a slideshow on YouTube.

- **The server decides; the job only renders.** The stills need a browser, which the server does not have, so a GitHub
  Actions job draws them (`npm run teaser`, the frontend's [Battle teasers, as posts](../../frontend/docs/teasers.md)).
  Promo says what is due (`ListDueTeasers`) and posts it (`PostTeaser`) through the
  [publishing module](publishing.md).
- **The job is in the promo package, as a second root** (`job.go`, `internal/teaser_job/`), with its own binary,
  `cmd/teasers`. The server never builds it.

## What promo decides

- **Due: a battle that starts within 36 hours and that no post of the last 60 hours names, whatever became of the
  post.** A teaser cancelled in the dashboard was cancelled on purpose. A battle moved after its teaser went out keeps
  it: a second post would be the spam the calendar is there to stop.
- **`PostTeaser` reads the battles and the posts again**: either may have changed while the job rendered. A battle
  teased or dropped since is skipped.
- **It goes out from 30 hours to 1 hour before the battle**, at the first slot publishing's calendar gives. TikTok and
  YouTube both if they can, else TikTok's carousel alone, else YouTube's slideshow alone. None by an hour before the
  battle: held.
- **A teaser takes one of TikTok's 3 posts a day**, counted with the clips.
- **The server never waits.** A busy posting service is answered `busy` with its `Retry-After`, and the job calls again.
- **The post's idempotency key is the battle and its start**, so a teaser sent twice is one post on Zernio.
- **The words are in English, the time in UTC.** TikTok's title over the photos holds no hashtag: TikTok strips them
  there.
- **The connector hides `PostTeaser`** (a public post). `ListDueTeasers` is a tool.

## A run

Every 6 hours (`.github/workflows/teasers.yml`), or by hand:

1. **due**: `go run ./cmd/teasers due -out teasers` writes each due teaser's `teaser.json` in a folder of its own and
   prints the folders as the render's matrix.
2. **render**: one job per teaser, side by side, `npm run teaser`.
3. **post**: `go run ./cmd/teasers post` uploads each render's files to the posting service's storage (no byte goes
   through the server), then calls `PostTeaser`.

- **No job that holds the VPS key installs the frontend's dependencies** (no npm in `due` and `post`).
- **Busy is waited for** (1, 5, then 15 minutes, or the `Retry-After`). **A refusal is not**: that teaser fails at once.
- **A render that failed is not posted.** The next run, 6 hours later, lists the battle again.
- **A run fails when a teaser failed**, or when every platform refused its post. Held and skipped do not fail it.

The job needs no new secret: the clips' `VPS_HOST`, `VPS_USER` and `VPS_SSH_KEY`. The server holds the Zernio key; the
job holds none.
