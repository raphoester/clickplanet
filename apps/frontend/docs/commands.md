# Commands

```bash
npm run dev        # Start Vite dev server (binds to 0.0.0.0:5173)
npm run build      # TypeScript check, Vite bundle → /dist
npm test           # Run the vitest suite once
npm run test:watch # Re-run affected tests on change
npm run lint       # ESLint check
npm run proto      # Regenerate protobuf types from the shared ../../proto/ using buf CLI
npm run atlas      # Repack the flag sprite atlas from static/countries/png100px
npm run mail:wordmark # Draw the wordmark the backend's mails wear into static/mail (see static-assets.md)
npm run map        # Copy every shared /map board into static/boards, and write boardsAsset.ts (see static-assets.md)
npm run map:fixture # Write the tests' coarse board, fixture-1, into each app's test data (see testing.md)
npm run map:generate -- earth-2 # Rewrite a board's runs, borders and capitals from the ground oracle; earth-1 with none named (see ../../map/README.md)
npm run bridges -- earth-2 # A board's crossings, from its tiles and capitals; earth-1 with none named
npm run map:audit -- earth-2 # Check a board's tile set, Natural Earth, the bridges, the terrain and the provinces against each other; earth-1 with none named
npm run map:carry -- earth-1 earth-2 # Write map/carries/carry-earth-1-earth-2-<hash>.bin, each new tile's parent, and print what it carries (map/README.md)
npm run map:measure -- earth-2 # A board's geometry as docs/boards.md records it: areas, spacing, a bomb, the pentagons, the creases
npm run quiz:generate # Rewrite the shared quiz bank (see ../../quiz/README.md). The backend embeds it; this app never does
npm run borderLines -- earth-1 # Trace a board's outlines onto its lattice, every board with none named (see country-outlines.md)
npm run terrain -- earth-2 # Each lattice point's kind of land or sea, from the board; earth-1 with none named (see terrain.md)
npm run flagFit    # Work out which flags stretch, where each one is cropped, and how much detail it has
npm run mobile     # Screenshot/inspect a URL as a phone (see styling.md)
npm run clip -- --replay replay.json --findings findings.json  # What the replay holds for the editor, as data (clips.v1.Findings), and no clip
npm run clip -- --replay replay.json --story '{"front":3,"kind":"battle","attacker":"fr","rival":"tr","countries":["tr"],"headline":"FRANCE VS TURKEY"}'  # One clip of a story of the findings, as the job's choose prints it
npm run clip -- --replay replay.json --race race.json --story '{"seasonal":1}' --plan  # With the season's race: the day it closed is a story too
npm run clip -- --replay replay.json --race race.json --season season.json --findings findings.json  # And the countries called up after it
npm run clip:anthems # Vendor the anthems only the clips play (Europe's, and the countries the US Navy Band never recorded) into scripts/clip/anthems
npm run clip:highlights # Measure where each anthem a clip plays is worth starting (run by both anthem scripts)
npm run teaser -- --teaser teaser.json --out teaser/  # A battle's cards as the stills of a TikTok carousel and a slideshow (see teasers.md)
npm run regions    # Rewrite each country's continent (Asia's part of it) from Natural Earth, for the clips' headlines
npm run landmassNames -- earth-1 # Name a board's landmasses but each country's main one, every board with none named (see fortify.md)
npm run islands                # Write the islands Wikidata knows, the landmass names' second source (see static-assets.md)
npm run provinces -- earth-2 # Cut a board's provinces from Natural Earth's admin-1 units and name them, every board with a floor with none named (see ../../docs/provinces.md)
npm run map:provinces -- earth-2 100,200,400 # PNGs of a board's provinces at each floor: the world, Europe, the USA (node_modules/.cache/provinces, or --out)
```

`.github/workflows/check-frontend.yml` runs lint, build and tests on every PR
touching this app.

**`npm run dev` cannot reach the production API.** `api.clickplanet.lol` sends
`access-control-allow-origin: https://clickplanet.lol` and nothing else, so the
browser blocks every request from `localhost`. Point `VITE_API_BASE_URL` at a
local backend, or run `VITE_FAKE_BACKEND=1 npm run dev` to play against
`FakeBackend` and `FakeChatBackend` — the fake serves a full map of the real tile
count, with a version on every write and the counts the server would send,
simulates other players at a few clicks a second, and reproduces every refusal the
chat can show.
The switch is gated on `import.meta.env.DEV` as well, because an unset `VITE_*`
variable is **not** folded away in a build: without the `DEV` check both fakes
ship in the production bundle.

**The fake plays `earth-1`; `/play?fakeBoard=earth-2` plays another board the page carries**, read only in fake mode, to
look at it or measure it (docs/boards.md). A build that keeps the fake, for timing the page as it ships:
`NODE_ENV=development VITE_FAKE_BACKEND=1 npx vite build --mode development`, still bundled and minified, `DEV` kept.

`VITE_KLIPY_KEY` turns the chat's GIFs on (see [Live chat](chat.md#gifs)); fake mode needs none, it draws its own.

Every tile starts French in the fake, and it keeps shields on its tiles as the
server does: in its map batches, its tile updates and its bombs' struck tiles.

In fake mode the console has a few commands: `giveBomb()` puts a bomb in the
inventory as if a box holding one had just been caught, `giveBonus("refill")` does
the same for any other bonus (the fake holds charges as the server does: a refill
and a virus at most, as in production, but two bombs, so `giveBomb()` twice shows a stack of them (`2/2`), a pool of 8
spread clicks, a stack of 3 enclosures and 30
shields, a box adding 1 to 4, 1 to 3 and 5 to 20 of them, spread and enclose
spent only while switched on,
both at once refused, a refill refused on a full bank), `giveQuiz()` puts a quiz
banner up at once, `giveTitle("warlord")` plays the unlock of any title (after
`signIn()`: a guest earns no title, so no stream listens), `giveXp(500)` adds XP to the signed-in player as a
mission's, `giveXp(30, "boxesCaught")` as any source's (`tilesTaken`, `daysPlayed`, `missionsDone`, `bombsDropped`,
`boxesCaught`, `rightAnswers`, `tilesFortified`): the gain shows on the XP bar, and the level-up plays when it passes a
level, once for a jump of several. Each take of a signed-in page is 1 XP, its first 100 more (see [The
level](level.md)), and its first adds a day to the player's streak (9), which plays the streak moment (see [The streak
moment](streak-moment.md#in-fake-mode)); `missDays(1)` reads the streak a day after one missed, kept by the
player's freeze (it holds 1, `giveFreezes(1)` adds one up to 2), and `missDays(3)` breaks it. `giveCoins(200)` gives
coins to spend in the shop (see [Coins](coins.md#the-fake)). `crowd(50)` makes 50 named players click around the
last tile clicked, 25 clicks a second, and `crowd(0)` stops them (see [Player tags](player-tags.md#the-fake)). `closeDay()` closes the
fake's day: scoring scores today's round, its countries with a little luck, the
fake gamemaster debriefs it and the next day runs, and the chat announces the
podium, so the cutoff plays (see [The cutoff, revealed](cutoff.md)). Each call
closes the next day, so the reveal plays again.
`playGates()` turns the bonuses' gates on and `playGates(false)` off; the fake's ladder is the server's (spread at
level 2, shields 3, enclose 5, bomb 7, virus 10, mine 13, trap 15, rally 17), and a guest plays level 0, so those show locked in
the tray (see [Charges](charges.md#the-inventory)).
`playReach()` plays the reach on the page: the bridges drawn and the front rung across them (see
[The reach](reach.md)); `playReach(false)` stops it. The fake refuses no click out of reach.
`startBattle(minutes = 120, description, times = 3)` plays a battle at once, under a
new entry id: the mood, the halo, the chip, the start moment, and the battle's round
at `times` in scoring, so the board's column is the battle's (see [Battles](battle.md)).
As the gamemaster does, it ends the day that runs at the battle's start, a second after the turn, so the day's reveal
plays before the start moment; with no day running, the start moment waits 10 s for it. The fake dates its Season 0
from the clock (`seasonRunningAt`: started 20 days before today), so a day runs whatever the date; until 2026-11-03 it
kept Season 0's real dates, and after 31 Oct no day ran, so `closeDay()` played nothing.
`scheduleBattle(inMinutes = 90, minutes = 120, description)` adds a battle to come
and answers its id, `moveBattle(id, inMinutes)` moves it and `deleteBattle(id)`
deletes it, as an operator's edit does: the chip's and the home page's "Next battle
in" follow at once. `scheduleFinale(inMinutes = 90, minutes = 120)` gives Season 0 a
finale: its end moves to after it, and the countdowns say "Final Battle in".
`startFinale(description, times = 3)` plays the finale at once, to the season's end,
under its round `season-0/finale`: the chip and the start moment say "Final Battle". `moveSeasonEnd(inMinutes)` moves Season 0's end, as an operator's
edit of the season does: every season countdown follows (the home page has these four alone).
`giveBox()` flies a bonus box at once,
whatever the hand holds: its kind is drawn at the catch, as the server's is.
`finishBattle()` finishes the battle's arena, as planet does when one flag stands: "The battle is over" at once, the
map frozen, the end moved to 30 s from now; `endBattle()` then ends it and thaws the map.
`endBattle()` ends the turn and leaves the battle's round undebriefed, so the line says
the results are coming. `closeBattle()` scores the round with its numbers (its points at
its times, the tiles each flag took, its top players, drawn with a little luck) and the
fake gamemaster debriefs it, so the debrief plays; with no battle started it scores one
of 2 hours at ×3 that ends now, under an id the page never saw, so it plays no debrief
once the page saw a battle. `closeFinale()` debriefs it as the Final Battle, then the
season: the debrief, then the season's results, which end on the champion; the chat
says who won, and the season chip becomes the champion's. `fakeBackend.botBomb(tile, "fr")`,
`fakeBackend.botSpread(tile, "fr")` and `fakeBackend.botShield(tile, "fr")` play
somebody else's bomb, spread click or shield. `fakeBackend.takeLandmass(landmass, "es", leave)`
takes a landmass for a flag, shields and all, and leaves the last `leave` tiles to
click by hand (it answers them); the fake fortifies as the server does, and every
landmass starts locked to France. `fakeBackend.shareClicks("guests")` (or
`"network"`) reads the bucket as shared, and `fakeBackend.unlockFlag()` ends the
wait for another flag; `lockFlags()` locks the flags as a battle's rule set does, and `openFlags()` opens them (see
[The flag played for](flag.md)); `openFlag("Bavaria", days)` opens a sold flag with a picture, `addTime(code, days)`
ends it later or brings it back, `endFlag(code)` ends its time (any player may claim it), `claimElsewhere(code)` has
another player claim it, `renewingElsewhere(code)` keeps another player's renewal running on it, `removeFlag(code)`
removes it, and `renameFlag(code, name)` renames it (see [The list of flags](flag-catalog.md#in-fake-mode));
`offerMove(country = "gb-wls", tiles)` offers to move the fake player's tiles to a flag, every play refused until it is
answered, and `announceMove(name, country, tiles)` writes the World's chat line of a move (see [The move
offer](move-offer.md#in-fake-mode)); once `signIn()` has signed in, a flag sent from the flag picker waits until
`approveSubmission()`, `rejectSubmission("hateful", "note")` or, after an approval, `openSubmission(days)`, and
`refuseSubmissions("waiting")` refuses the next sends (see [Flag submissions](flag-submissions.md#in-fake-mode)),
`askPush()` tells the flag under attack, and the push ask follows its moment until it is answered (see
[The push ask](../../../docs/push-ask.md)), `pushAttack(tiles, ground)` hands an attack to the service worker, which
shows its alert as a push would, once the alerts are on (see [Web push attack alerts](web-push.md#fake-mode)),
and `fakeBackend.shareClicks()` as the
player's own again. `fakeBackend.closeShapes(false)` makes every enclose click
close nothing, for the bubble that says so, and `closeShapes(true)` puts it back.
`unlimitEnclosures()` plays a set with unlimited enclosures (enclose on, ∞, nothing spent), and
`unlimitEnclosures(false)` stops it. `encloseOff()` plays a set with enclosures off (no Enclose slot, an enclose click
closes nothing, the enclosures held kept), and `encloseOff(false)` stops it. `spreadOff()` plays a set with spreads off
(Capital Siege's since 2026-11-18: no Spread slot, no spread, no box of spread clicks, the spread clicks held kept), and
`spreadOff(false)` stops it. `rallyOff()` plays a set with rallies off (no Rally slot, a call refused, no box of a
rally, the rallies held kept), and `rallyOff(false)` stops it. `unlimitSpreads()` plays Capital Siege's spread (spread on, ∞, nothing spent, 2
rings: the fake takes the tiles within 2.3 tile spacings), `unlimitSpreads(true, 3)` another number of rings, and
`unlimitSpreads(false)` stops it.
`fakeBackend.ban(90)` refuses this player's clicks, bombs and shields for 90
minutes, as a ban does, and `fakeBackend.ban(0)` lifts it.
`fakeAntibot.warn()` warns this player for playing several accounts, as the antibot does, and holding the warning
modal's "Hold to confirm" acknowledges it. `fakeAntibot.notice()` still sends the notice that another account played
from this connection, and the page shows nothing of it.
`fakeBackend.setTempo(3)` refills the bank three times as fast, as a rule set
of the server can, and `fakeBackend.setTempo(1)` puts it back.
`fakeBackend.fastStart(true)` plays a new guest's fast start (the signed-in pace, "Sign in: keep this speed"), and
`fakeBackend.fastStart(false)` ends it, which opens the nudge that asks to keep the speed.
`fakeBadges.calls` counts the `GetBadges` calls the page made (see [Badges](badges.md)).
`offerSignIn()` offers the fake guest Google, Discord and email, so the sign-in pitch and the nudge show on an
empty bank (the buttons are refused: the fake has no flow).
`signIn("Nova")` signs the fake account in, with that username (see [Sign-in](sign-in.md)). From a guest it is a
first sign-in: the fake grants a refill a second later, and the game spends it. And
`giveClip("France vs Turkey")` posts a clip that names it: `signIn()` reads it at once, so the notice
plays (see [In a clip](clip-appearances.md)). `localStorage.removeItem("clickplanet-clips-shown")`
makes the clips shown new again.
`localStorage.removeItem("clickplanet-bonus-guide")` makes the bonuses new again.
`fakeSupport.refuse("rate-limited")` (or `"rejected"`, `"no-session"`,
`"reported-already"`, `"no-reply-address"`, `"invalid-reply-address"`, `"failed"`) refuses what Settings and a
player's card send next, `fakeSupport.refuse("upload-failed")` fails each file half way up,
and `fakeSupport.refuse()` takes it all again; `fakeSupport.sent` is what it
took, with the ids of each note's files and its address, and `fakeSupport.uploaded` the files
behind those ids (`fake-file-<n>` is its place there).
`fakeSupport.rules.maxPerNote = 0` is a server that takes no file.
`scheduleBattle(90, 60)` plans a battle within a day, which a returning page teases at once with the fake promo's
cards (see [Battles](battle.md#the-teaser)); `fakePromo.cards = []` is a set with none, so nothing is teased, and
`fakePromo.asked` is the battles it was asked of.

A local backend is the quickest way to exercise the real chat: `cmd/api`'s
`example.yaml` runs chat (it is always on), and the Go server answers
`Access-Control-Allow-Origin: *` itself, so `VITE_API_BASE_URL=http://localhost:8080
npm run dev` works with no proxy in between.

Docker (only for the local full stack in `deploy/`; production is a Cloudflare Worker with static assets):
```bash
npm run dBuild   # Build the image as clickplanet-front:local, from the repo root (it copies packages/ too)
```

The image is self-contained — `nginx.conf` is baked in and mirrors what the
deployed site does: the caching rules from `public/_headers`, the game at
`/play` and `/auth/callback`, and the fallback to the home page that
`wrangler.jsonc` sets with `not_found_handling`.
