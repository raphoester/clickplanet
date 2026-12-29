# Anti-bot (`internal/antibot/`)

Sessions stop a script that does not run a real browser. A player who passes Turnstile and then runs a userscript holds
a real session, and no address or token check can tell them from a player. The signal that is left is
**behaviour**, and this module reads it.

- **Planet never imports the antibot, and never says "ban".** Planet and the boxes tell what callers did as facts
  (`ClickTried`, `MapRead`, `StreamOpened`, `BoxCaught`, `BoxLapsed`, `ForeignBoxClaimed`). The antibot judges them and
  asks planet, in planet's words, to refuse or admit a caller (`RefuseCaller`, `AdmitCaller`). Planet keeps its own
  table of refused callers.
- **Every bound is a rule of the set in force**, kept in postgres (see [The antibot's rules](antibot-rules.md)). A
  bound named here by its key (`minSuspects`, `bans.enforce`) is that rule.
- **Off, the module is never built.** Then nothing tells planet to refuse anybody.
- **Detection and consequence are apart.** `bans` takes a scope or an account and a clock, and runs a ban. It knows
  nothing of what earned it, so every finding uses the same ban.
- **The guard words its own opinions.** An opinion and a reading leave the guard as strings (`Fired()`,
  `String()`). The edge (the log line, the metric label, the wire) copies them and never compares a level. Once, the
  clicks package compared levels itself, and the antibot's rules leaked into it.

## A ban is told

- **A banned caller's click, bomb and shield are refused, and the answer says when the ban ends.** Most callers the
  rules banned were people. A click dropped in silence read to them as a bug, with no way to ask.
- **No reason goes out.** The answer is `PermissionDenied` with a `planet.v1.BanRefusal` detail (the end only). The
  rule that fired is in the `antibot ban` log line, `ListBans` and `InspectPlayer`, never on the wire: a reason tells a script
  where the line is. The VPN block answers the same code with no detail, which is how the client tells the two apart.
- **Every change of a ban is the antibot's own fact (`BanChanged`), kept in the ban's own transaction** through the
  antibot's outbox. The antibot's subscriber to that fact calls planet, and acks it once planet answered. A ban kept in
  the antibot and never refused by planet is the failure the outbox prevents.
- **Planet keeps the latest decision on each caller by `decided_at`.** A call made again, or an older one that comes
  after a newer one, changes nothing and is answered the same, so the antibot keeps nothing of what planet heard.
  `decided_at` is taken under the ban's lock, so two changes of one key are told in order. A scope and an account are
  two callers: a guest's ban is two facts.
- **A call planet refuses for good is logged and acked** (a fact with no caller or no time). Any other error is no
  answer: the fact is not acked, and Redis gives it again.
- **Each rule set taken tells planet every running ban again** (`bans.Book.Restate`). The first is at boot, so the
  bans running at a deploy reach planet with no hand migration. A set that turns `bans.enforce` off admits every
  banned caller at once.
- **A ban lands about a second after the click that earned it** (the click's fact, the outbox's tick, then the ban's
  fact and the call). The clicks in between play. `reflagInterval` keeps them from extending the ban.
- **A refusal is decided before the throttle, the bomb and the shield are spent**, so a refused caller loses nothing
  and sees the ban, not a 429.
- **A refusal that cannot be read refuses nothing.** Postgres down lets a refused caller click. The other way, every
  player's clicks would be refused.
- **A ban does not feed itself.** A refused try reaches no watchdog, so the end the player was told does not move
  however much it clicks. Only an accomplice's click can extend it.

## A ring is warned before its ban

Players banned for playing several accounts did not know where the ban came from, and many did not know it is
forbidden. So turns alone warn first. The ban still gives no reason; the warning gives the rule, before any ban.

- **The jury warns on turns alone** (the `rotator` at `certain`, no other watchdog guilty), when no account of the
  ring was warned before. Each account of the ring is warned, and nobody is banned. **No other verdict is warned**: a
  warning would tell a script where the line is.
- **A ring with a warned account is banned on a `suspect` reading.** A new account beside a warned one is the same
  person.
- **The rotator forgets each warned account's turns up to its warning** (`rotator.ForgetTurns`), and a boot forgets
  them again after it loads the evidence. Without that, the turns that earned the warning would read `certain` on the
  next click and ban at once. So the ban comes about ten shared minutes of new turns after the warning. A ring that
  stops plays on.
- **The operator's warning runs the jury's own path** (`WarnPlayer`, `Jury.Warn`), for a player known to play several
  accounts that the rotator has not read `certain`.
- **Each account is warned once, ever, and the warning is never forgotten.** A pardoned caller is not warned.
- **Not enforced, nobody is warned** (`bans.enforce` off). A warning kept then would later ban a ring that never saw
  it.
- **The page hears it on the antibot's own stream, never from planet** (`antibot.v1.AntibotService/ListenForEvents`).
  The page's modal cannot be dismissed: the player holds a button for 2 seconds, and `AcknowledgeWarning` keeps when.
  So the player cannot say it was missed. Clicks are not refused by a warning.
- **The cost is one more stream a page.** Production serves HTTP/2. A local plain-HTTP stack already runs out of
  connections at 6, Chrome's pool per host.

## Two accounts on one connection: a notice, never a ban

The rule is one player, one account, and the alt is most often a guest in a second browser. But a shared address
proves nothing: a household, a school, a carrier's NAT. So two accounts that play in turns from one scope are each
reminded of the rule, once, and nothing is judged.

- **`sharing` is not a watchdog.** The jury never hears it. No ban and no warning counts it.
- **Only turns count (A, B, A).** A guest that signs in is a new account that follows the guest (G, G, B, B), and is
  never found.
- **A crowd is no pair.** A scope where more than `sharing.maxAccounts` accounts tried in the window is a school or a
  carrier, and nobody on it is noticed.
- **Each account once, ever.** An account warned before is not noticed: its warning says more.
- **The page shows nothing of it.** Its modal was deleted after a player was stuck behind it. The notice still goes
  out on the warnings' stream, and is never acknowledged now.
- **It is kept in memory.** A restart forgets it, and the next turns find the pair again.

## The jury

**Every watchdog has two levels, and that is the design.** `certain` is a reading no hand produces, and bans alone.
`suspect` would ban real players if trusted alone, so it counts only beside another watchdog that measures something
else. A watchdog with one level must sit at the strict end and miss every bot that jitters, or at the loose end and
ban people.

- **The jury is guilty on one `certain`, or on `jury.minSuspects` watchdogs at `suspect` inside
  `jury.suspicionWindow`.** The signals are only half independent: a machine sweep is regular *and* sequential *and*
  never rests, and so is the most obsessed player. Production sets `minSuspects`
  to 3: at 2, nearly every ban on suspects alone read as a person in a tile war. **The cost**: a loop that only two
  watchdogs suspect plays on until one reads `certain`, or an operator bans it.
- **Defence and pace count as one suspect.** A player taking back lost tiles by hand can tap steadily in bursts
  or play for hours. The jury groups `defence` with either `cadence` or `stamina` as zeal, whichever rises first.
  Both readings stay visible. A loop showing only that pair casts one vote. An independent suspect such as
  `stride` still supplies another. `shape` and `clock` remain independent of defence,
  and a `certain` reading of cadence or defence still bans alone.
- **A `suspect` reading of the rotator counts for nothing**, but on a ring warned before. The bans it made beside
  another watchdog were children switching browsers in a tile war. Rotation beats the rate limit; it is not a bot
  signal.
- **A `certain` reading of the rotator acts alone**: a warning first, then a ban (see above). It bans accounts, never
  a network: a guest's network can be a school, a household or a VPN exit. It bans the whole ring, not the newer
  account: a fresh guest costs seconds, and the person plays the main account. It bans only the partners it reads at
  `certain`.
- **A rule that reads the same behaviour as a watchdog is a rule of that watchdog, not a new watchdog.** `shape`,
  `clock` and `stamina` are rules of `metronome`, `foreign` of `catcher`, `relay` of `churner`. Two watchdogs that
  read one behaviour could reach `suspect` together and ban on it. Each watchdog reports its stronger rule.
- **The answer to a counter-move is another watchdog, not a looser bound.** Shuffle the ids and `sequencer` goes
  quiet; `metronome` alone then needs `certainFor`. Loosening `metronome` to catch it sooner bans the
  obsessed player. `hopper` reads shuffled ids instead.
- **Every watchdog sees every try until the caller is banned, and none while it is.**

## What each watchdog reads

Most bounds were measured on production's access log or ledger before they were set; the replays of those cases are
the guard's scenario tests. A rule that "ships measuring" has its bounds unset (zero or a nil pointer never reads): it
feeds its histogram, and its bounds are set from that.

- **`retaker`: regularity, not speed.** Two people fighting over a tile are fast, and the player clicking back at a
  bot is the fastest of all. The spread of the reactions (`maxSpread`) reads `suspect`; a fast median on top reads
  `certain`. The first bounds were sized for a bot answering off the stream; the real one answered at ~1 s, with a
  tight spread, and passed. Production's `maxSpread` is 200 ms: a person defending a few tiles by hand reads near
  300 ms.
  - **`roam` (fast on many tiles) only reads `suspect`.** A duel along a line puts every tile under the cursor, and
    no bound tells it from a bot. It banned two players at `certain`.
- **`sequencer` compares the most frequent signed tile-id step with the path on the globe.** A player can follow a
  row of consecutive ids in either direction, even across a gap in the land. A constant step along that line reads
  at most `suspect`. A step of zero belongs to the throttle.
  - **`certain` needs a break in the line as well as the configured count and share.** Two consecutive steps of
    the dominant size and sign must double back on the globe or the second must go off the board. When an id sweep
    wraps to the start of the next row, the two movement vectors have a negative dot product. A jump to the start
    of a drawing or a skip over a held tile with a different step does not count.
  - Planet supplies the positions. The sequencer saves the last position, last movement and a break flag per step.
    Older evidence without these fields contributes no breaks. A script that stays on one straight row needs
    another signal to earn a ban.
- **`metronome`: a run that never varies and never stops.** The median is not bounded: the claim is never that the
  caller is fast.
  - **It times every try, not every click accepted.** A loop just above the refill rate has some tries refused, and
    the gaps between the survivors look human. So planet tells throttled tries too.
  - **It keys on the payer, not the scope.** Keyed on a network, every hand behind it was one stream of short,
    tight gaps, and people in a tile war were banned. With no account, the hands behind a scope are one caller.
  - **`maxSpread` is 150 ms in production, and `certainFor` an hour.** At 400 ms, thirty seconds of fast tapping read
    `suspect`. **Known risk**: only the last `minClicks` gaps are read, so past `certainFor` one tight window reads
    `certain`.
  - **`shape`** reads the skew of the gaps: a random sleep is even around its median, a hand's gaps have a long tail.
    It ships measuring, and is beatable with a lopsided sleep.
  - **`clock`** reads where in the second each try lands: a hidden tab fires its timers on whole seconds, through
    every pause. It ships measuring.
  - **`stamina`** reads busy time in a window, so no pause resets it. It only reads `suspect`: alone it banned a new
    player on a phone, chatting all evening.
  - **At a faster tempo, the rate rules read the game as at the plain tempo.** Each gap is scaled by the tempo the
    click carries (a rally's ring included), so a faster rule set does not turn its players into suspects.
- **`defender`: what is clicked, not when.** The share of takes that win a tile back for the flag that lost it. It
  only reads `suspect`: two people fighting over one tile retake on every click. A strike on a shield is neither a
  loss nor a retake: the tile did not change hands.
- **`catcher`: every box, and fast.** A box flies a slow orbit that is rarely in view; a script claims it off the
  stream at once. All of the last boxes must be caught, and the median delay must be short (`certainMedian` is 1 s in
  production). Neither half is enough alone. **`foreign`** reads claims of a box offered to another scope: a second tab or a late claim is the caller's
  own box and says nothing. It ships measuring.
- **`cohort`: scopes in step, across scopes.** A pool rotates fresh scopes, each too short-lived to read. `lockstep`
  (scopes that start, pace and stop together) only reads `suspect`: two friends join a war in the same second.
  `chain` reads `certain`: groups of fresh scopes, one after another, from one wider prefix. A person keeps their
  address when they come back; a pool does not. A `minMembers` or `certainCohorts` of 1 is refused. Off in
  production (see [A streamer's chat](#a-streamers-chat)).
- **`scraper`: what a caller reads.** The web app reads the map once per page load and then follows the stream. So
  maps read beyond one per stream opened are counted. **A read outside the map is `certain` from the second one**: a
  real client's read can never land outside it, whatever its batch size, so no agreement with the frontend is needed.
  Planet decides what is off the map. A scraper that caches the map is still caught by the walk that made the copy.
  It only observes: reads and streams are never refused.
- **`churner`: accounts, not scopes.** `churn` counts guest accounts born on one scope; a phone that changes /64 is
  one account born once. IPv4 has higher bounds: one address is often a carrier's NAT. `relay` counts fresh guests
  that take over from one that just stopped, in a carrier's wider prefix. A signed-in account reads `clear`: it costs
  a provider identity to replace. Off in production.
- **`hopper`: where a caller aims.** A hand paints where it looks; a loop that picks tiles from anywhere jumps a
  continent on most steps. Two tries closer than `minGap` are no step: taps held through a stall arrive together. It
  keys on the payer, and only reads `suspect`.
- **`rotator`: one hand on several accounts.** The rate limit is per account, so a second account doubles the
  clicks.
  - **Two clocks.** Two accounts of one hand share the minutes of each change of account, and almost no second. Two
    people share seconds at the rate chance gives. A pair rotates when its shared seconds are a small share of what
    chance gives. A share of active seconds would not do: two slow players share few seconds too.
  - **Accounts across networks.** One player played a home IPv4 and a guest over WARP on many /64s; a pair kept per
    scope never saw it.
  - **Two guests are never a pair**: guests behind one scope spend from one bank already. **Same flag only.** **Each
    pair is judged alone**, so a pair inside a school is read and the school is not.
  - **What it cannot tell**: two people passing one device back and forth read as one hand. That is the cost of the
    rule. A hand that waits more than a minute between accounts reads nothing.

## A streamer's chat

**Production's `default` keeps `cohort` and `churner` off, so a streamer's chat that joins at once is never
banned.** The switch is a value the operator saved, not a migration: a fresh database seeds both on. The game
grows through small streamers. The chat opens the game in the same 30 seconds, all new guests on one flag, and a
mobile carrier puts part of them on a few prefixes. With the two on, those viewers were banned in the first minute:

- `chain` banned a carrier's /44 or /24;
- `lockstep` with `churn` banned a carrier's NAT address, and every guest behind it with it;
- `lockstep` with `relay` banned part of a carrier's /32.

Nothing less than both off kept every viewer, in replays of raids up to 300 viewers. They are off in `default`, not
in a set for the stream hour, so a surprise stream is kept too. **The cost**: a pool that rotates its scopes and a
phone that sheds its guests are free. Both watchdogs keep watching, so a set that turns one on reads at once.

## A cheating report freezes its evidence

A cheating report is judged by a person, days later, and the ledger in memory keeps 72 hours. So each report of
cheating (`support.v1.PlayerReported`, reason `CHEATING`) freezes what the ledger holds of it then, in a typed read
projection (`cheating_cases`, no domain package: no rule reads it). `GetCheatingCase` reads it.

The antibot asks [arbitration](arbitration.md) for advice under `antibot.cheating_report` when it freezes
new evidence. The advice and decision id stay with that window so a later lookup never spends another request.
The allowance is two requests an hour. Marking advice wrong has no sanction to undo.
Only the reported account and up to 19 neighbours qualify. Account labels, age in hours, activity,
network counts and overlap or switches involving A1 suffice. The model sees no account identifiers,
addresses, tiles or reporter text. Reconstructed windows, a missing reported account and larger groups
stay with the operator. Nothing in this path can ban an account or decide a report.

- **The antibot owns it.** It already judges behaviour from planet's facts and asks planet in planet's words. Support
  stays a mailbox, and the chat judge still leaves cheating reports to a person.
- **The ring is the reported account and every account that played from one of its scopes** in the window, with all
  their takes, in any scope and any stage. A take is an act by hand (`hand.go` in planet's ledger): a take, a strike,
  a bomb, a shield. A derived take (a fortify, an enclosure's capture) is not a hand. A take a revert forgot is
  kept: it is evidence.
- **Planet reads its memory, never postgres** (`InternalService/GetSharedScopeTakes`): three passes, no lock held,
  no connection. `ledger_events` has no index on the scope. The time is to the second, as memory keeps it.
- **No address is kept.** A scope is kept as a label (`S1`, `S2`), an account as one too (`A1` is the reported
  account). The ids stay beside the labels, so the operator can act.
- **One case per report, kept for good.** A report told again changes nothing. A deleted account is blanked where a
  case names it, as reporter or in a ring (`PlayerForgotten`): its label and takes stay.
- **The reads are bounded.** At most `cheatingCases.capturesPerHour` (6) cases an hour are frozen as reports come;
  the next one gets a warning log line and no case. A report told more than an hour late is the backfill's, not
  the subscriber's: a first deploy reads the stream from its start, and the ledger has moved on.
- **`GetCheatingCase` answers numbers, never takes**: for each account its first and last take, takes, active
  seconds and scopes; for each pair the seconds both played, the seconds expected by chance (n1·n2/T), and the
  shortest hand-overs (one account's take, then the other's, under a minute apart).
- **`FreezeCheatingReports` is the backfill**: reports the operator copies from `ListReports`, with a dry run, at most
  100 a call, outside the cap. A case frozen so is marked `backfilled`: its window is the ledger at that time, not at
  the report.

## A ban is kept with its cause

The ban row keeps the ladder (offence, end, pardon), not why. The jury's readings decay to `clear` within hours, so
`InspectPlayer` on a ban days old said nothing of the reason, and the `antibot ban` log line was the only record.

- **Each change of a ban writes one `ban_history` row in the ban's own transaction** (`bans.History`): a given or a
  lifted ban, its key, its offence and end, and its cause. A ban kept without its cause, or a cause with no ban, is
  what the one transaction prevents. A guest's jury ban is two rows, its account and its scope, as it is two bans.
- **The cause is a proto kept as jsonb (`antibot.v1.BanCause`)**: the jury's verdict (each watchdog's reading at the
  time, the ring, whether a warning lowered the bar, the click summary) or the operator's act (who, which client, the
  reason typed). No rule reads it, so it is a read projection: `ListBans` reads it back with no domain type between.
- **A reason is at most 500 characters**, cleaned as the chat cleans one (control characters out, trimmed). Over the
  limit is refused, and nothing is banned.
- **A row is kept while its ban runs and 90 days after it ends or is lifted**, then pruned every hour. A 100-year ban
  keeps its cause for 100 years. The ban row itself is never deleted (see below), so the ladder outlives its causes.
- **The cause keeps no address.** Click behaviour tied to an address is kept 72 hours (the privacy page), and a cause
  lives as long as its ban plus 90 days. So the verdict has no scope, and a reading drops any evidence field whose
  value is an address or a prefix (`Evidence.WithoutAddresses`: `churner`'s and `cohort`'s `prefix`). Only a guest's
  scope ban keeps its scope, as the row's key, as the `bans` table does.
- **A deleted account is blanked, the rest stays** (`player.v1.PlayerForgotten`, as the cheating cases do): the key of
  its own rows (`ListBans` then never answers them), `clickedBy`, its place in a `ring` (an empty string, so the ring
  keeps its size) and an operator's id. A blanked row is pruned at its end plus 90 days: with no key, a lift no longer
  pairs with its ban.
- **A ban given before the table existed has no row.** The page then says the reason was not kept, never that there
  was none. Rows read back from the log after the fact are marked `imported`.

## What survives a restart

**Bans, evidence and how far each stream was heard are in postgres.** Production once restarted every few minutes
during a bot attack. With the evidence in memory, no window ever filled, and nothing was banned.

- **Bans are postgres only, with no copy in memory.** Each change runs under an advisory lock on its key, in one
  transaction. So two processes or a restart cannot disagree, and an operator's unban needs no restart.
- **A row keeps when the key was last flagged, not when it may be flagged next.** So a new `reflagInterval` applies
  to every row at once.
- **A ban row is never deleted, and an offence is never forgotten** but by an operator's unban. Each unban is a
  pardon, kept.
- **Evidence lives in memory and is flushed whole every minute, and on shutdown.** It changes on every click, so a
  write per click is too much. A section that does not decode at load starts that one watchdog empty: a changed
  shape after a deploy costs one watchdog's windows, not the boot. Any other error at boot refuses the boot.
- **Each fact the watchdogs read is heard once, though Redis delivers at least once.** Each kind of fact is told in
  time order, and the listener skips what is at or before the last time it heard. **The marks are saved with the
  evidence, as of the same moment**, so after a crash Redis gives back only what the last flush had not heard.
- **Windows are wall clock.** A restart of 20 s costs every window 20 s. Stretching windows over an outage would let
  a long outage hide a real absence.
- **But where a gap is the signal, the outage is taken out of it.** `metronome` ends a run on a gap over `maxGap`
  (7 s), and no restart is that short, so `certainFor` could never be reached across restarts. A gap stitched across
  an outage is no sample: it would widen the spread like a burst.

## The parts that are easy to get wrong

- **Three clicks are not reactions**: one onto a tile the caller's flag holds (a no-op publishes nothing), one the
  handler refused, and one planet refused. Without that, a griefer spams a tile with invalid clicks, and the next
  honest player to click it looks like it is reacting to something.
- **The listener feeds the guard as far as the click went.** Every try but a refused one reaches `Attempted` (what
  times a hand). Only what the throttle let through reaches `Inspect` (what spent a token). Only what the game
  accepted reaches `Committed` (what changed a tile). An outcome the listener does not know is an error, never a guess.
- **A click a shield takes is a click, not a take.** The `retaker` times it, and the `defender` counts it among the
  clicks; neither records a take or a loss.
- **`sequencer`, `metronome` and `hopper` read every try**, no-ops and invalid ids too: a sweep walks over tiles it
  owns and ids the handler refuses.
- **`try_click` is the outermost step of the click chain**, so every try is told whatever stopped it. Planet sends its
  facts from one ordered log (`facts.Log`), so the tries of one caller reach Redis in the order they ended.
- **`bans.enforce` is the rollout switch.** Off, the antibot judges, logs and counts, and refuses nobody.
- **The `antibot ban` log line carries every watchdog's numbers, the ones that read `clear` too**: what did not fire
  is half of reading a line that did. The ban's `ban_history` row keeps the same readings.
- **An address is never a metric label**: unbounded cardinality, and personal data in every scrape. Per-address data
  is in the ledger, `InspectPlayer` and the Caddy log.
- **`topCountry` is never an input to a rule alone.** The client declares the flag, and real players paint the same
  flags a bot does. `cohort` only uses it to group scopes that already started together.
- **A day with no ban still says how close it came** (`antibot_opinions_total`, `antibot_opinions_standing`). The
  counter counts rises to a level, not clicks. The gauge sets every watchdog and level, zero too, or it would hold
  its last value. Levels are cumulative: `suspect` includes `certain`.
- **The watchdogs judge a scope; a ban falls on the account, and on the scope too for a guest.** A guest sheds its
  account with a new cookie and must not shed the ban with it. A signed-in account's ban leaves its scope alone, so a
  campus is not banned for one player. The evidence stays keyed on the scope (the /64 over IPv6), so a caller cannot
  move to the next address of its /64.
- **A ban on one account of a ring falls on every account the guilty watchdog names** (`Evidence.Accomplices`), each
  at the level read. A guest's scope falls with it, but when turns alone make the verdict, no scope falls.
- **A scope ban only bites a bot with a stable address.** Against a proxy pool, the account ban follows a guest until
  it drops its cookie, and `cohort` and `churner` read across scopes.
