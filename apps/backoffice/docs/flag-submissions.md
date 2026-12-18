# Flag submissions

The inbox of the flags players submit (`src/submissions/`, `#/submissions`), under Moderation beside the reports and
the graffiti: it is an inbox of what players send. The rules are the backend's [flags module](../../backend/docs/flags.md).

## The inbox

An uncertain paid submission can show an [AI second opinion](evaluations.md). A suggestion changes
neither the submission nor the form. Appeals always wait for the operator.

- **The same pattern as the reports** ([Acting on a report](reports.md)): the list, one submission open, the open one in
  the address bar, and after a verdict the next waiting one opens.
- **A row is marked "Appeal" when its player asked a person** to look again at Claude's rejection. It waits for the
  operator even unpaid.

## The submission open

- **A likely photo is flagged** from 15% of the picture in colours past its 8 most common (`PHOTO_FROM_PERCENT`). The
  built-in flags give 0 to 10%, photos 24 to 65%.
- **The picture shows as the server drew it, then as a tile shows it**: a disc cut from the middle square, as the game's
  shader does, at 50 and 16 px.
- **A waiting or rejected picture is a private link good for an hour.** A link that ran out asks for a reload.
- **The capitals near it and the flags of the same name** (case and accents aside) are listed, so the operator sees a
  second flag for one place.

## The map

- **The land is drawn from the tiles of the board the world plays, into pixels, never one element per tile.** A board
  has up to a million tiles; a grid of tiles by one-degree cell hands each drawing only the tiles in its box.
- **The other capitals are marks over it**: the countries', the sold flags' and the other submissions'.

## Moving the capital

- **On a waiting submission only, the operator drags or taps the capital to a new place before approving.** It is
  rounded to four decimals, so what the page shows is what it sends.

## The verdict

- **Approve and Reject ask first** ([Every action](actions.md)).
- **Nothing changes a flag once approved.** A player's change while it waited is a new submission in its place, so the
  one shown may be gone (`NotFound`: reload).
- **A rejection's reason and note are read by the player**, and the page says so.
- **The server's `failed_precondition` and `invalid_argument` are quoted.**

## Reopening Claude's rejection

- **"Look again" reopens Claude's rejection for the operator's own verdict**, as if its player had appealed. Only on a
  rejection Claude made, that no person looked at, whose picture is still kept. The operator's own rejection is final.
- **What was paid was refunded at Claude's rejection**: an approval waits to be paid for again.

## Writing to the player

- **One letter per submission, one conversation** (the backend's [Writing to a player
  first](../../backend/docs/support.md#writing-to-a-player-first)). A founder of two flags has two letters, and a reply
  about one never shows on the other.
- **The page sets the subject, "Your flag <name>".** The operator types no subject.
- **Send asks first and names the address.**
- **A reply waiting for the operator marks the row "Replied"** and shows under the Replies filter.

## Opening an approved flag

- **Open asks first**: every player sees the flag at once and a flag is never deleted. It opens at the submission's
  capital. A founder who pays opens it through the shop instead.
