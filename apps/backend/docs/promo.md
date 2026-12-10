# The promo module (`internal/promo/`)

Promo is how the game reaches out: a battle's teaser, and the marketing emails. The emails share no type with the
teasers' cards. The emails' engine is [The marketing mails](promo-mails.md); the teasers' posts are [Battle teasers on
TikTok and YouTube](teasers-job.md).

## A teaser's cards

- **The cards are data, kept per rule set under the set's name.** Game modes and battle kinds are data (the owner). A
  battle that plays `urf` is teased with `urf`'s cards, whatever entry or season finale plays it.
- **A set with no card is not teased at all** (the owner: "If there is no carousel let's just not tease anything").
- **Cards are kept only for a set planet keeps.** Cards of a set planet later deletes stay, read by nobody.
- **Words name a rule's value with a `{path}` placeholder**: a field of planet's rules, or of the bonuses', the boxes' or
  the quizzes' rules under `bonuses.`, `boxes.` or `quizzes.`. Each prefix reads that module's set of the battle's name.
- **Only a number or a duration fills a placeholder.** A boolean, a list or a whole message reads as no word in a
  sentence, and is refused.
- **Words name the battle's points too** (`{battle.times}`, `{battle.points.first}` …), so the words never hold a
  number that changes with the battle.
- **The lengths count a placeholder as written.**
- **The values are filled when a player reads the cards, never written into them.** A save of the rules or of the
  battle's times shows at the next read, with no event. An earlier design rendered the words into the images and
  re-rendered them on each rule change; the owner dropped it as over-engineered.
- **Scoring keeps the one table of points, and promo asks it** (`GetRankPoints`), so no copy drifts the day scoring
  changes it. The gamemaster cannot answer: it only sends scoring the times, and the round does not exist before the
  battle starts.

## The backgrounds

- **A library of images in the bucket `clickplanet-media`, under `promo/backgrounds/<id>`, public on
  `media.clickplanet.lol`.** Cloudflare serves `/promo/*` alone, cached a year: an id is drawn once and its file never
  changes. The support files and the clip videos in the same bucket stay private.
- **The server reads the type and the size back from the bucket**, never from the page.
- **A background a card shows cannot be removed.** The operator changes those cards first.
- **A removal deletes the row, then the file**, so no card ever shows a file the bucket no longer holds. Cloudflare may
  still serve a removed file from its cache for a while.
- **An upload never kept leaves its file in the bucket**, as a clip video's does.

## The teaser

- **The client asks promo for a battle's cards when it shows the teaser**, so the gamemaster stays unaware of promo
  and its timeline does not carry cards every second.
- **A card whose words no longer fill is left out and logged at Error**, and the other cards still show (a rule renamed
  after the cards were written).
- **`GetTeaser` is a cached GET** (60 s), so a change reaches a page within a minute.
- **The operator's `GetCards` fills a set's cards as in an example ×3 battle**: a set plays in no battle of its own.

## The marketing emails' consent

The owner's decisions are [Marketing emails](../../../docs/emails.md#consent). Here, how promo keeps them.

- **No row means in** (`promo.optouts`), as the clips keep their own opt-outs. Auth and player never hear of it: a
  module that sends nothing has no reason to know who said no.
- **`SetEmails` is a signed-in account's own** (the token's `linked` claim), with no Turnstile check: it writes nothing
  but the caller's state. A guest has no address and is refused.

### The key and the page a mail links to

- **The key is the proof**: `StopEmails(key)` and `ResumeEmails(key)` take no token. Whoever holds the key, a forward of
  the mail included, may stop and resume that account's mails, and nothing else.
- **The one-click `POST /promo/unsubscribe?k=` stops the mails whatever its body, and answers 200 whether or not the key
  is known.** The answer says nothing of which keys exist. A stop that was not kept is a 500, so the mailbox tries
  again.
- **A GET never unsubscribes**: it is a 303 to the page and its button.
- **It is a plain handler on the public listener**, not the admin one Stripe's webhook is on. Caddy routes `/promo/*`
  to it with no CORS, as no page calls it.

### An account asked deleted, and one forgotten

- **A leaving and a return are kept with the time player decided each, and the latest wins**, as player, progression and
  scoring keep theirs. It uses an advisory lock of promo's own.
- **A forgotten account loses its opt-out, its key and its departure**, each on its own group.
- **Accepted gap**: a leaving or a return told after the forget would keep a departure row again. It cannot come that
  late (the purge waits 30 days), and the row would say `leaving`, which mails nothing.
- **The accounts asked deleted before the consent's deploy were never heard leaving**, so the round also asks player
  (see [What no scenario changes](promo-mails.md#what-no-scenario-changes)).

## Shutdown

- **The pool and the Redis connection close after the subscribers and the round's runner return**
  (`cppg.CloseAfter` around `cpredis.CloseAfter`), not as closers: closers run before the runners stop.
