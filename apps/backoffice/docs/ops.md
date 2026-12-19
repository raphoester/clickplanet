# Ops

The Ops pages: the Timeline, the rule sets of each module, the rule schedule, the seasons, and two one-off tools.

## The rule pages

- **Every rule page edits a set the way the backend plays it.** `default` holds every value. Another set holds only
  what it changes, and an empty field plays default's value, which the field shows. A save sends only what the set
  holds, zeros included. The list shows each set as it plays (`overlay.ts`), so this page repeats the backend's
  overlay: a change of the backend's rule is a change here too (see the backend's
  [Rules](../../backend/docs/rules.md#a-rule-set)).
- **A save of the set that plays now takes over at once**, and the save's question says so.
- **The page checks only that each value is a number. The server holds every other rule**: its refusal is quoted with
  the value's path, and the form stays. A warning in red (a battle off the daily cutoff, a season that will be refused)
  never turns Save off.
- **No value can be left out of a form.** Planet's, the boxes', the bonuses' and the quizzes' forms name each value by
  its path in the module's `Rules`, and a test per module (`edits every value of a set`) fails when the proto gains a
  value the form does not name. `arena.board` is named by hand: `toJson` leaves out an optional field that is unset.
  The antibot's form is read off the proto (`PARTS`, `LEAVES`), so a new watchdog or value shows with no edit, and a
  kind of value it has no field for (an enum, a map, a string) fails loud.
- **Each module keeps its own sets.** Planet keeps what a hand holds and what a charge does; the boxes, the bonuses and
  the quizzes keep theirs. The bonuses have no frozen switch: the boxes' and the quizzes' sets freeze them.
- **Disabling a charge in Game rules preserves existing stock and blocks use and grants.** Set its weight to 0 in the
  matching Box & quiz rules set as well. Both sources share the same draw, and the draw cannot see the Game rules.
  A disabled charge would leave a win empty. Give unlimited charges zero weight too.
- **A set a battle plays needs a set of that name in each module the schedule plays**, or that module plays its own
  default. The schedule page says which. A set no module keeps is the one red warning.
- **The flag missions' numbers and the coins are one document each, with no sets.** The gamemaster plays no coin set: no
  battle sells at other prices. The coin rates and the offers are saved whole and together, so a save never drops the
  offers.

## The rule schedule

- **Only an entry to come has Edit and Delete.** A running entry runs to its end. To change what plays, add an entry at
  a higher priority. No button switches the set at once: the set that plays is edited on its rules page.
- **The operator writes the entry's description**, the words the game shows behind the battle chip. The client cannot
  know a set's values. It holds 300 characters at most, the server's bound.
- **The kinds are read from the proto** (`gamemaster.v1.EntryKind`), so a kind added to the contract shows with no
  edit.
- **A battle's times are what its points are worth**, a whole number from 1 to 10 (the server's bound). A plain entry
  has no round and sends 0.
- **A season's Final Battle is listed but edited on the Seasons page alone.**

## Seasons

- **The operator picks times, never durations** (the owner: no arithmetic in the head). The page turns the start and
  end into the break and the length the server keeps. **A time left as it was sends its duration as kept, to the
  nanosecond**, so an edit of one field moves nothing else.
- **Once a Final Battle started, its end, its hours and its set are locked** (the server refuses them). **Its times and
  its description stay open until it ends**: a ×10 once had to go back to ×3 in the middle of a battle. The server
  sends the new times to scoring, whose round takes them.
- **Only the last season, before it starts, can be deleted.**
- **Every time is in the operator's own time zone**, named above the fields.

## The Timeline

**It reads and changes nothing.** It works out on the page what the gamemaster does next, from `GetSchedule`,
`GetSeasons` and planet's `GetRules`, with the gamemaster's own rule: a season's finale above all, else the running
entry of the highest priority (the one made last at a tie), else `default`. A change of that rule in the gamemaster is
a change in `timeline.ts` too.

## One-off tools

- **Reconcile titles** (`ReconcileTitles`): after a deploy that adds a title or changes a rule. Harmless twice.
- **Link Discord members** (`LinkMembers`): for players in the Discord server whom no sign-in linked. Harmless twice,
  but it links again an account unlinked on the player page that is still in the server. The server's owner and the
  members above the bot cannot be renamed, so they count as failed at each run. See the backend's
  [Discord pings](../../backend/docs/alerts.md#the-players-a-sign-in-never-joined-linkmembers).
