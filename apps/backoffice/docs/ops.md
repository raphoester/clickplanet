# Ops

**Timeline** (`TimelinePanel`, `timeline.ts`) is what the gamemaster does next, read from `GetSchedule`, `GetSeasons`
(with each season's days) and planet's `GetRules`, and worked out on the page:

- **Four lanes of blocks** over the range picked (1 day, 3 days, 1 week, 4 weeks, from a little before now), with a
  red line at now: Seasons (and the breaks between them), Rules in force, Battles (the entries and the seasons'
  Final Battles) and Days. Hovering a block gives its words and times.
- **Rules in force follows the gamemaster's rule**: a season's finale above all, else the running entry of the highest
  priority (at one priority, the one made last), else `default`, which is left blank. A set planet keeps as frozen is
  drawn as frozen.
- **The list below is every time something happens in the range**, the next one marked, each with how long until
  it, and what happens then in the gamemaster's order: a day closes, a battle ends, a season ends, a season starts,
  the map is reset (every season but the first), a battle starts, a rule set plays.
- **It reads, and changes nothing.** Reload reads again; the times move on by themselves every 30 s.

`src/ops/`: `progression.v1.AdminService/ReconcileTitles` (`TitlesPanel`, after a deploy that adds a title or changes
a rule). It asks first, and it is harmless twice.

**Link Discord members** (`DiscordMembersPanel`, `alerts.v1.AdminService/LinkMembers`): for the players who signed in
with Discord before the sign-in joined the server, or whose join failed. Each one already in the server (by the
invite) gets its flag's role and is linked, with no action of theirs; the others cannot be added by anyone but
themselves, and the game offers them "Join Discord". Every linked player, new or not, is also given their username
as their nickname in the server when they do not wear it yet: the first run after the nicknames came names everyone
linked before. A player linked before who holds another role than the one of the flag they play for is given it:
the players of a sold flag who pledged before the bot knew its name (Heiliges Römisches Reich's, at the deploy that
gave sold flags their roles). It asks first, takes the long timeout, and says how many it linked, how many it moved to
their flag's role, how many it named, how many are not in the server, and how many it could not link or name (`membersLinkedWords`, `discordMembers.ts`); the server's log says
why. The server's owner and the members whose role is above the bot's cannot be renamed, and are counted there at each
run. It is harmless twice, but it links again an account unlinked on the player page that is still in the server.
Alerts off, it says so. See the backend's
[Discord pings](../../backend/docs/alerts.md#the-players-a-sign-in-never-joined-linkmembers).

**The three rule pages (Game rules, Box & quiz rules, Anti-bot rules) edit a set the same way.** The list of sets
marks the one playing ("Playing now") and shows each set as it plays: its own values, and `default`'s for the rest
(`playedOf`, `overlay.ts`, as the backend plays them).
**Edit** opens a set, its name fixed, the one playing too; **Copy** opens a copy of a set, with no name. A copy of
`default` holds nothing of its own, so it plays as `default` until a value is typed. A save of the set playing takes
over at once, and the save's question says so ("It plays now: it takes over at once."), for an Edit and for a Copy
given its name. The form takes the page's place, with "← All sets" back.

- **What the form changes shows as it is typed** (`changesOf`, `components/Changes`): a value changed is outlined and
  says what it was ("2 min · was 4 min"), and the bar at the bottom of the window counts the changes. A duration says
  what it reads as beside its seconds ("240" → "4 min", `secondsWord`); "3" and "3.0" are one value.
- **`default` holds every value; another set holds only what it changes** (the backend's
  [Rules](../../backend/docs/rules.md#a-rule-set)). In a set other than `default`, an empty field plays default's value,
  which the field shows ("default: 60", and as its placeholder), and "Use default" empties a field the set holds; a
  switch is a choice of "Default (yes)", "Yes" and "No"; the toll is default's until "A toll of its own" is ticked,
  which starts from default's steps. A save sends only what the set holds, zeros included. In `default`, a switch is a
  box and every value it holds stays needed.
- **Save** sits in that bar, always in reach. It asks first (`ConfirmAction`) with **the list of changes**, each
  value's place, what it held and what it will hold. It is off until the set has a name and every value is a number,
  and, for an Edit, until something changed; a Copy may save as it came, under its new name. The server holds the
  rest: a refusal quotes its words (`The server refused it: …`, with the value's path), and the form stays.

**Game rules** (`RulesPanel`, `rules.ts`) is `planet.v1.AdminService/GetRules` and `SaveRuleSet` (the backend's
[Rules](../../backend/docs/rules.md)): every set postgres keeps, `default` first, with its map (`Open`, or `Frozen` for
a set that takes no play, `playOf`), its tempo (`3×`) and its clicks (`60 in hand, 0.2 a second`). **Planet keeps
what a hand holds and what a charge does, nothing of the boxes, the bonuses or the quizzes**: when a box and a quiz come, what each
may be and how much it grants are the Box & quiz rules', and the page says so above the list.

**The form edits every value of a set, grouped**, under six switches, "Frozen: the map takes no play" (the set's
`frozen`: while it plays, planet refuses every click, bomb, shield and refill, the boxes refuse every box caught and
the quizzes every answer; see the backend's
[A frozen map](../../backend/docs/rules.md#a-frozen-map)), "Flags locked: no player changes country" (the set's
`allegianceLocked`, for a battle's set: see the backend's [Allegiance](../../backend/docs/allegiance.md)), "Arena: the battle is
fought on a fresh map" (the set's `arena.on`, never shown on `default`, which the backend refuses it for: see the
backend's [Arena battles](../../backend/docs/arenas.md)), "Reach: a take lands only next to the flag's land or across
a bridge" (`reach`: see the backend's [The reach](../../backend/docs/reach.md)), "Knock-out: a capital taken clears
its flag", "No shield on a capital" and "Cut-off: land cut from its capital clears" (`capitals.knockOut`,
`capitals.fixedShields`, `capitals.cutOff`: see the backend's
[The capitals' rules](../../backend/docs/capitals.md)): Clicks (the tempo with them), Charges (the set's `charges`, the
wallet's: how many refills, spread clicks, bombs, enclosures, shields, viruses, mines, rallies and traps a hand holds
(`charges.refill.held`, `bomb.held` and `virus.held` beside `mine.held` and `rally.held`: the refill, the bomb and the
virus are counts too, one each in `default` for now, and the game's inventory counts them once a hand holds more than
one), a spread's rings (1 to 3), a bomb's rings, the tiles an enclose fills, the shields a tile takes and the clicks a trap takes (`trap.clicks`, at least 1); with "Enclosures unlimited: enclose spends no charge",
`charges.enclose.unlimited`: see the backend's [Unlimited enclosures](../../backend/docs/enclose.md), "Spread
unlimited: spread spends no charge", `charges.spread.unlimited`: see the backend's
[Spread](../../backend/docs/spread.md), and "Bombs off: no hand takes one, and none is
dropped", `charges.bomb.off`: a grant keeps no bomb then, a box's, a quiz's or the operator's, and the bombs held are
kept; see the backend's
[Bomb](../../backend/docs/bomb.md), and "Enclose off: no hand takes one, and none is used", `charges.enclose.off`: a
grant keeps no enclosure then, and an enclose click closes nothing; never with enclosures unlimited, which the
server refuses; see the backend's [Enclosures off](../../backend/docs/enclose.md#enclosures-off-chargesencloseoff), and
"Spread off: no hand takes one, and no click spreads", `charges.spread.off`: a grant keeps no spread click then, and a
spread click takes its tile alone; never with spread unlimited; see the backend's
[Spreads off](../../backend/docs/spread.md#spreads-off-chargesspreadoff), and "Rally off: no hand takes one, and none is
called", `charges.rally.off`: a grant keeps no rally then, and a call is refused with the rally kept; see the backend's
[Rallies off](../../backend/docs/rally.md#rallies-off-chargesrallyoff)), Arena (`arena.freeze`, how long an arena takes no play after its
fresh map plays and before the battle ends, `seed.capitals.shields`, the shields each capital starts with in the
capitals seed, the one pattern so far: a second one brings a picker, and "Board its fresh map plays", `arena.board`:
"The world's", or a board by name, from the boards the page carries (see [Boards on the page](boards.md)), and outside
`default` "Default (…)"; a board the set holds that the page does not carry is listed too, so a save keeps it; the
server refuses to open an arena on a board it does not carry), and the Toll, whose steps are rows to add and
remove.
`GROUPS` names each value by its path in the set's rules (`Rules.toJson`), so the form needs no code per value: a
duration is typed in seconds, a count is rounded to a whole one, a toll share is typed in percent. Every value has a
label and a number field, so a value cannot be left out or misspelled; a test (`edits every value of a set`) fails when
the set gains a value the form does not name. It reads the values `toJson` writes, which leaves out an optional field
unset, so `arena.board`, a string, is named by hand there and in its own tests. The fields and the switches are `RuleFields.tsx`, over `ruleValues.ts`
(a value as typed, as sent, and as read), which the Box & quiz rules share.

**Box & quiz rules** (`BonusRulesPanel`) is three lists on one page, each with its form: **Boxes**, the boxes' sets
(`boxRules.ts`, `boxes.v1.AdminService/GetRules` and `SaveRuleSet`, see the backend's
[boxes module](../../backend/docs/boxes-module.md)), **What a box or a right answer holds**, the bonuses module's sets
(`bonusRules.ts`, `bonuses.v1.AdminService`, see the backend's [Bonuses](../../backend/docs/bonuses.md)), and
**Quizzes**, the quizzes' sets (`quizRules.ts`, `quizzes.v1.AdminService`, see the backend's
[quizzes module](../../backend/docs/quizzes-module.md)). The schedule plays each by name, as it does planet's and the
antibot's. Each lists every set postgres keeps, `default` first: Boxes with its offers (`Open`, or `Frozen`,
`offersOf`) and its boxes (`Every 4 min to 8 min, 12 an hour at most`, `boxesOf`); what a box holds with the kinds it is
drawn as (`refill 5, spread 3, enclose 2, bomb 1, shields 4`, `kindsOf`) and its gates (`off`, or `on, open: refill,
spread, shields`, `gatesOf`); Quizzes with its offers and its quizzes
(`Every 4 min to 8 min, 12 right an hour at most`, or `Off`, `quizzesOf`). While a set is edited, its form takes the
page's place: the other lists go, and are read again after.

- **One form for both, the Game rules' form in each module's words** (`RuleSetsPanel` over `ruleBook.ts`): the same
  fields and switches (`SwitchField`, `ValueField`), the same default's values shown in a set that holds none, the same
  list of changes and Save. Each module is a book (`BOOK`): its frozen switch (none for the bonuses module, whose sets the boxes and the
  quizzes freeze), its `GROUPS`, each value by its path in
  the module's `Rules`, and how a set is made from a name and its protojson (`setOf`). A test per module (`edits every
  value of a set`) fails when the proto gains a value the form does not name, or the form names one it lost.
- **Boxes, "Frozen: no box is offered or caught"** (`frozen`): while it plays, the boxes offer none and refuse every
  claim. Planet's own Frozen refuses them too.
- **Boxes**: the shortest and longest wait between two boxes (`minInterval`, `maxInterval`), the boxes a caller catches
  an hour at most (`maxBoxesPerHour`), a box's flight (`offerTtl`), the next box after a miss (`missRetry`), and how
  recent a caller's last click must be for a box (`activeWithin`); for new accounts, how long an account is new
  (`welcome.within`) and when its first box comes (`welcome.boxAfter`; see the backend's [A newcomer's first
  box](../../backend/docs/welcome-bonus.md)). See the backend's [Bonus boxes](../../backend/docs/bonus-boxes.md).
- **What a box or a right answer is**: each kind's weight (`kinds`: refill, spread, enclose, bomb, shields); a kind's
  chance is its weight over the sum, drawn when the box is caught, whatever the hand holds. Planet keeps what fits: a
  kind drawn into a full stack, or one planet's rules turn off (bombs off), pays nothing, so a set weighs 0 a kind
  planet turns off while it plays.
- **Gates**: "Gates on" (`gates.on`) draws a win only from the kinds open to all and the ones progression unlocked for
  the player; a switch per kind says which are open to all (`gates.open.*`). Every set keeps them off until the levels
  are shown, and a battle's set keeps them off. The level each kind unlocks at is progression's, in code, not here. See
  the backend's [Bonuses](../../backend/docs/bonuses.md#the-gates).
- **What it grants**: the spread clicks and the enclosures one box or right answer adds at most, and the shields it
  adds, at least and at most (`spread.maxPerBox`, `enclose.maxPerBox`, `shield.minPerBox`, `maxPerBox`). What a hand
  holds at most is the Game rules' Charges.
- **New accounts**: "Refill at first sign-in" (`signInRefill`: see the backend's
  [A guest's first sign-in](../../backend/docs/sign-in-refill.md)).
- **Quizzes, "Frozen: no quiz is offered or answered"** (`frozen`): while it plays, the quizzes ask nothing and refuse
  every answer. Planet's own Frozen refuses them too.
- **Quizzes**: "Quizzes on" (`enabled`), the shortest and longest wait, the right answers an hour at most
  (`maxRightAnswersPerHour`), the banner's time, the time to answer, the next quiz after a miss, the lean to the leaders
  (`leaderBias`, 0 a flat draw) and how recent a caller's last click must be for a quiz (`activeWithin`). See the
  backend's [Quizzes](../../backend/docs/quizzes.md).
- **Quiz difficulty**: the draw weighed by how hard each question is, inside the subject the lean picked: the bell's
  width (`width`, **0 is off**, the draw of before), the share right it aims at (`target`), the share right under which
  a question measured is never asked (`floor`) once that many answers measured it (`floorAfter`), and the share of draws
  that ignore how hard a question is (`explore`). See the backend's
  [How hard each quiz question is](../../backend/docs/quiz-difficulty.md#the-draw).
- **New accounts**: how long an account is new (`welcome.within`): a new account is asked a quiz when its clicks run
  out, once.

**Anti-bot rules** (`AntibotRulesPanel`, `antibotRules.ts`) is `antibot.v1.AdminService/GetRules` and `SaveRuleSet`
(the backend's [antibot rules](../../backend/docs/antibot-rules.md)): every set postgres keeps, `default` first, with
whether it enforces its bans, the watchdogs it turns off (`<watchdog>.enabled` false: the jury reads them as clear), and its
crowd (`cohort.certainMembers`). The watchdogs are the parts of `antibot.v1.Rules` that have an `enabled` field, read
off the proto, so a new one shows with no edit here, but `sharing`, whose notice bans nothing: it has a part of its own
in the form, and is never listed as a watchdog turned off.

- **A form read off the proto** (`PARTS`, `LEAVES`): a set holds 98 values in a dozen parts, so each part (Bans,
  Jury, each watchdog, Sharing) is folded under one line that says whether it is on and how many of its values the form
  changed. Inside, its switch first, then a field per value, labelled from its name ("minReactions" → "Min
  reactions", the whole place as the field's name: "Metronome · Min reactions"), and its inner parts (Shape, Clock…)
  framed. A value the proto gains shows with no edit here; a kind of value the form has no field for (an enum, a map,
  a string) fails loud.
- **A value as it is typed**: a bool is a box in `default` and a choice with "Default" elsewhere, a count is rounded
  to a whole one, a duration is in seconds, and the ban ladder (`bans.banDurations`) is steps to add and remove. A value
  left empty is left unset: another set judges with default's, which the field shows. In `default`, a value it held
  stays needed, and one it left unset (`metronome.shape.maxSkew`, which then never reads) may stay so; the form says
  which value is missing or no number (`flawOf`). A part's line shows its switch as the set plays it, "(default)" when
  it is default's.

**Mission rules** (`MissionRulesPanel`) holds two things. First **Player missions**, the missions' rule sets
(`missionRuleSets.ts`, `missions.v1.AdminService/GetRules` and `SaveRuleSet`, see the backend's
[missions' rules](../../backend/docs/missions.md#the-rules)), in the same list and form as the quizzes' (`RuleSetsPanel`):
each set with what it plays (`5 a day, 3 open`, or `Off`, `playsOf`), `off`, `maxDonePerDay` and `open`. The schedule
plays them by name, so a set a battle plays needs one here too, or the schedule page says the missions lack it. Then
the flag missions' numbers: `missionRules.ts`, `flagmissions.v1.AdminService/GetRules` and `SaveRules`
(the backend's [flag missions' rules](../../backend/docs/flagmissions.md#the-rules), `missions.v1`'s until 2026-12-02):
the five numbers a flag mission is drawn with, one document and no sets, so no list: a field each, labelled by what it
does (`FIELDS`; a test fails when `flagmissions.v1.Rules` gains a number the form does not name), what a save changes, and a save that asks first.
A number left empty or not whole is named and keeps the save off (`flawOf`); the server checks the rest and its words are
quoted. A save saves every number, and the form stays, with "Saved." and what was saved as what the next save changes
from. The question says when it plays: a flag draws its mission once a day, so most flags see it the next day.

**Coin rules** (`CoinRulesPanel`, `coinRules.ts`) is `coins.v1.AdminService/GetRules` and `SaveRules` (the backend's
[coins](../../backend/docs/coins.md)): what each kind of mission pays in coins once done, and the items on sale for
coins (`Rules.offers`), **one document and no sets** (the gamemaster plays no coin set: no battle sells at other prices). A group per kind of mission (`KINDS`, in `missions.v1.MissionKind`'s order; a test fails when
`coins.v1.MissionCoins` gains a kind the form does not name), each with two whole numbers, "Coins, 0 is XP only" and
"Per, tiles" (or the kind's unit): a mission done pays floor(goal × coins / per) coins. Then **Offers**: one row per
offer, in the order the page shows them, with its item (`ITEMS`: each charge of `CHARGES`, one per
`planet.v1.BonusKind`, a test failing on a kind the form does not name, then "Streak freeze"), its quantity and its price
in coins, a Remove button, and "Add an offer". An offer read with no item is left out: the server keeps none. The change
list says the offers before and after as one line ("1 × Streak freeze for 100 coins"). A value left empty, not whole, or
an offer of 0 is named before the save; the server names the rest (two offers of one item and quantity). The rates and the offers are saved
whole and together, so a save never drops the offers. After a save the form stays, with "Saved.".

**An account's coins** are the player page's Coins tool (`players/CoinsPanel.tsx`, `players/coins.ts`): `GetCoins`
with 50 entries, the balance, the purchases (`purchase.offer` in the offers' words, and what its keeper kept and how
many coins came back, or "Paid, not granted yet": "1 × Streak freeze for 100 coins · Kept 0, 100 coins back") and the ledger, each entry's source (missions, operator, purchase, refund).
`GrantCoins` and `TakeCoins` stay the connector's (`CoinsAdmin` picks `getRules`, `saveRules` and `getCoins`).

**Rule schedule** (`SchedulePanel`, `schedule.ts`) is `gamemaster.v1.AdminService` (the backend's
[gamemaster module](../../backend/docs/gamemaster.md)), with planet's, the antibot's, the boxes' (`boxes.v1`), the bonuses' (`bonuses.v1`) and
the quizzes' (`quizzes.v1`) and, since 2026-12-02, the missions' (`missions.v1`) `GetRules` beside it: the gamemaster
plays its set in every one of them, and keeps an entry of a set one of them keeps at least: each that keeps none of
it plays its own default (since 2026-12-02; the backend's [A set a module
lacks](../../backend/docs/gamemaster.md#a-set-a-module-lacks)).

- **What plays now, its kind and since when**, from `GetSchedule.playing`, and what planet, the antibot, the boxes, the
  bonuses, the quizzes and the missions each play ("Planet plays calm, the antibot plays calm, the boxes play calm, the
  bonuses play calm, the quizzes play calm, the missions play calm."). When a module plays neither the schedule's set nor its default for a set it keeps none
  of (`plays`), the page says so in red ("The boxes do not play calm."): a module refused it, a set that cannot play.
- **The schedule**: every entry, by start, with its start and end on one line, what they share said once ("5 nov.
  2026, 22:00 – 23:00", `spanOf`), its kind, a battle's times (`3×`) and its description (cut at 60 characters, whole
  on hover), the row playing marked, an ended one muted. A row that has not ended and names a set a module keeps none
  of says which play their default, as information ("missions: default, quizzes: default", `lacking`); a set no
  module keeps (saved before the rule) is the one warning, in red.
- **On a phone (below 720px) each entry is a card**, not a row of seven columns: its set, kind, times and priority on
  the first line, then its span, its description and its buttons (`.schedule` in `index.css`). A cell breaks a word
  only when it cannot fit, so no column is squeezed to a letter wide.
- **Only an entry to come has Edit and Delete.** A running entry runs to its end; to change what plays, add an entry
  at a higher priority. There is no button that changes which set plays at once; the set playing is edited on its rules page.
- **Add an entry** opens a form: the set (every set one module keeps at least, planet's first, `playable`), its kind, a battle's times, its description, its start and
  end (`datetime-local`, in the operator's own time zone, named above the fields) and its priority (the higher plays).
  For a battle, the form says when days end ("Days end at 23:00.", from `GetSeasons.daily_cutoff`) and warns in red of
  one that neither starts nor ends then (`offCutoffOf`); Add stays on. Add, Save and Delete ask first
  (`ConfirmAction`); the server's refusal is quoted, its times in the operator's own (a set no module keeps, an entry
  that started, a start in the past), and the form stays.
- **The description is the entry's words for the players**, plain text the game client shows behind the battle chip
  ("Triple points. A bonus box every minute."): the client cannot know a set's values, so the operator writes them.
  At most 300 characters (`MAX_DESCRIPTION`, the server's bound, which the field and `complete` hold too); it may be
  empty.
- **The kind is what the entry is to the players** (`gamemaster.v1.EntryKind`): `battle`, which the game client gives a
  war-like look, or `plain`, a change of the rules with no look. A new entry starts as a battle. The picker lists every
  kind the proto names but unspecified (`kinds`, `wordOf`), so a kind added to the contract shows with no edit here.
- **A season's Final Battle is in the list too** (`linesOf`, `FinaleLine`), from `GetSchedule.finales`: its set, kind
  battle, its times and words, "above all" for its priority, and "Season N's final battle" where an entry has its
  buttons. It comes from its season and is changed on the Seasons page only. While it plays, "Playing" names it
  (`Playing.finale_season`) and its row is marked.
- **A battle's times** (`Entry.times`) are what its points are worth: scoring scores the battle's window as a round of
  its own, its points times this. A whole number from 1 to 10 (`MAX_TIMES`, the server's bound); a new battle starts at
  3. A plain entry has no round: the field is hidden and the page sends 0 (`timesOf`). Scoring keeps no rule set:
  only planet, the antibot, the boxes, the bonuses and the quizzes play the schedule's set.

**Seasons** (`SeasonsPanel`, `seasons.ts`) is `gamemaster.v1.AdminService/GetSeasons`, `AddSeason`, `EditSeason` and
`DeleteSeason`, with planet's, the antibot's, the boxes', the bonuses' and the quizzes' `GetRules` beside it. **The operator picks times, never durations**
(the owner, 2026-11-01: "I don't want to have to do mental calculations"): the page turns them into the break and the
length the server keeps.

- **Every season, by number**, with its break, start, length, end and Final Battle ("2 h, rush × 3 from …", or none),
  and whether it is done, running or to come; the running one marked, a done one muted.
- **The form takes the season's start and end** (`datetime-local`, in the operator's own time zone, named above the
  fields), and says what they give as they are typed: "27 d 6 h long, starting 16 h after season 0 ends"
  (`spansOf`). The break is the start less the end of the season before (season 0's own start less its break); the
  length is the end less the start. **A time left as it was sends its duration as kept, to the nanosecond**; a start
  moved alone keeps the end where it was. A new season starts as the last one ends, and lasts 28 days.
- **"Days end at 23:00."**: the daily cutoff in the operator's time on the season's end day, from
  `GetSeasons.daily_cutoff` (`cutoff.ts`). A server that sends none shows no line and no cutoff warning.
- **The form edits the season's Final Battle** (`FinaleDraft`): "Ends with a final battle", its length in hours, its
  rule set (a list of the sets all four modules keep, `playable`, as the schedule's), its times (1 to 10) and its words for
  the players, then **its times as they are typed** ("Final battle from … to …", `finaleWindowOf`). Add and Save are
  off until both times are filled, the set is picked and the times are whole. **Every Save sends the finale the form
  holds**, so an edit of the end keeps it; unticked, the season has none.
- **What the server will refuse shows in red as it is typed** (`flawsOf`): a start before the season before ends, a
  start or a moved end before now, an end before the start, a Final Battle longer than the season, and **a Final
  Battle that neither starts nor ends at the cutoff** ("The final battle runs 15:00 to 19:00: it must start or end at
  23:00, when a day ends."). Save stays on: the server holds the rules.
- **A season that has not ended has Edit**; a running one keeps its start (the field is locked). Once its Final
  Battle started, the end, the finale's tick box, its hours and its set are locked: the server refuses them
  (`FailedPrecondition`). **Its times and its description stay open until it ends** (2026-11-28, the owner, after a ×10
  that had to go back to ×3 mid-battle): the server sends the new times to scoring, whose round takes them. **Only the last
  season, before it starts, has Delete.**
- Add, Save and Delete ask first (`ConfirmAction`), with the times in the operator's time ("Run season 1 from … to …
  (27 d 6 h long, starting 16 h after season 0 ends), ending with a final battle of 4 h, urf × 3 from …?"); the
  server's refusal is quoted, its times in the operator's own, and the form stays.
