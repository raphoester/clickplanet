# The publishing module (`internal/publishing/`)

The game's posts on its own TikTok and YouTube, through the one posting service, Zernio: when each goes out, within
what each platform takes in a day. It also takes a snapshot a day of every post's numbers ([The posts'
numbers](post-stats.md)).

- **One module in the server owns the calendar every poster keeps.** The clips job (over ssh, [The clips
  job](clips-job.md)) and promo's battle teasers (on the internal listener, [Battle teasers](teasers-job.md)) share
  TikTok's 3 posts a day, so they need one arbiter. The server holds the Zernio key; no workflow does.
- **It keeps no table of posts: Zernio's post list is the record** of what went out and what is to come, posts made by
  hand included.

## The calendar (`calendar.Default`)

- **An hour between two posts on a platform, before or after, whoever made them** (`Spacing`). Two posts minutes apart
  split the first hour of reach that TikTok and YouTube both judge a Short on. An hour still lets a run's 2 clips go
  out before the next run renders; 2 hours would not.
- **TikTok: 3 posts in a trailing 24 hours, from 14:00 to 20:00 UTC**, after school across Europe. At 10 to 13 a day,
  TikTok's views per clip fell from about 600 to about 15 and stayed there, while YouTube kept about 1,000 at the same
  pace. TikTok viewers also bring more players per view.
- **YouTube: 12 in a trailing 24 hours, from 07:00 to 23:00 UTC.** At 8, every run past the 8th posted nothing, and the
  channel lost about 5,000 views a day; it took 11 in a day and refused none. No night posts: the owner holds that a
  Short posted while Europe sleeps does worse. It is not measured.
- **A day is a trailing 24 hours**, as Zernio counts TikTok's cap. The hours are UTC, so they move an hour against
  Europe's clocks in summer.
- **A post scheduled ahead is a reservation, not a wall**: a new post goes before it when the gap and the trailing days
  around it leave room. Once, a post scheduled by hand for the next day held every clip of the day behind it.
- **A new post counts in every trailing day that holds it**: its own, and the one that ends with each post still to
  come within a day. So a post today never takes the room of one scheduled for tomorrow.
- **`Slot` leaves out a platform out of its hours or room, and never waits for it**: the time is found again for the
  others. **`SlotBy` leaves none out** (for the battle teasers): it waits for every platform, until `by`, a week at most.
- **What counts is Zernio's list, and the posts this server just made** (`remembered_feed`): a list read right after a
  post may not hold it yet, and a missing post would let the next one crowd it. A draft, a cancelled post and a failed
  target count for nothing.
- **A slot is a read; nothing is held.** `SchedulePost` reads the list again and checks the slot under one lock, so two
  jobs never take the last room of a day. The server is one process, so a mutex is enough.
- **A post goes out 5 minutes ahead at the soonest** (`leastLead`): Zernio publishes a time already past at once, inside
  the request.
- **A job names the platforms of each post; the calendar knows no run.** The clips job asks TikTok for a run's best
  clip alone.

## Posting

- **No byte of a file passes through the server**: `CreateMediaUpload` answers Zernio's own signed upload link, and the
  job uploads with one `PUT`. The link is a credential for an hour, so it is never logged, and no error carries a URL
  (Go's `url.Error` prints it).
- **What became of a post is the answer, not an error**: `scheduled`, `busy` (with Zernio's wait), `taken` (plan again)
  or `failed`. The caller waits and plans again; the server never waits, so no call over ssh hangs for a 20-minute
  backoff.
- **A post Zernio keeps as anything but `scheduled` is `failed`**: one that went out at once would be a post nobody
  planned.
- **One Zernio post, with a target on each platform**, so one cancel in the dashboard stops it everywhere.
- **It posts to the one connected account of each platform**, and refuses to guess between two.
- **YouTube's posts are never "made for kids"**, sent every time: the owner's legal choice, since made for kids turns
  the comments off for good.
- **The words and the metadata are the job's.** The server writes none, and checks only that each platform of the slot
  has its own words. The metadata is never published: it is what the job reads back and the snapshot sets beside the
  numbers.
- **On TikTok, photos can stand in for the video** (`tiktok_photo_urls`, for teasers and carousels): every other platform
  still gets the video. Zernio makes a photo post's text its title (90 characters, hashtags and links stripped), so the
  caption goes in the description. TikTok adds the music (`autoAddMusic`), since a carousel has no sound. JPEG, since
  TikTok's photo posts take no PNG.
- **No key, no posting**: every call is `FailedPrecondition`, and the rest of the server runs.
- **The connector hides `CreateMediaUpload` and `SchedulePost`** ([Claude as a connector](connector.md)): a job's
  plumbing, and a public post.
