# Who is playing

The "Online · N" tab in the chat's header lists everyone playing: players with a username, then guests, each with a
flag and a name. A line's name is the one the chat shows for that account. **No address, and no hash of one, is on
it.**

## Announcing

- **A page announces only with a token it already holds** (`SessionProvider.held()`, never a mint): a mint is a
  Turnstile check, and presence is not worth one. So a visitor who never clicked is not listed, by design.
- **An announce goes out as soon as a new token is held** (the first click, a re-mint, a sign-in), once the flag or
  the name has held still for a second, then every 30 s: the server drops a player 90 s after its last announce. It
  carries the flag alone; the server reads the name off the account.
- **An announce refused `unauthenticated` drops the token and is not retried with a fresh one**, which would mint.
  The next click brings one.
- **A closing page says it left**: `leave` on `pagehide` (not when the page only goes to the back-forward cache), sent
  on a second client whose `fetch` sets `keepalive`, so it still goes out after the page is gone. Two tabs of one browser
  are one account: closing one takes the line off until the other's next announce.

## The roster

- **It is streamed with no token**: the roster needs none. Each connection starts with the whole roster, then sends one
  line that joined or changed, or one key that left.
- **A line is named by its `key`, which the server keeps through a new flag, a sign-in and a new name**, so a guest who
  signs in is one row renamed in place. React keys the rows by it too.
- **A changed line goes where the server's sort would put it** (`applyRosterEvent`). A rare disagreement about case in
  a non-ASCII name lasts until the next reconnect's whole roster.
- **A 404 stops the stream for good and hides the tab**, as does a build with no presence backend.

## A name and its card

- **A name wears its colour everywhere it is drawn**, each player's own: a new pick shows on everything its player ever
  said once its nameplate is read again (see [Nameplates](nameplates.md)).
- **Its streak and its title are read from the badges store by account id**, not with the name (see
  [Badges](badges.md)). **A guest has neither, nor a colour**: the server gives a guest no badge.
- **The name wears the same frame as in [chat](chat.md#names)**, even when the player fights for a different
  country. Leave the flag, crown, title and streak outside the frame so each stays readable on narrow screens.
  Guests skip the appearance read.
- **An admin wears a crown**, as the server says (`admin` on the nameplate, the roster line and the card).
- **A card is read by the line's account id, never by its name**: a name that changed hands would open another
  player's card.
- **"Last active" is to the minute, on a public card**: the owner chose it knowing the card is public. A player no page
  announced since then falls back to the day of its last take.
- **"Fought for" and "Fought against" are in the past tense on purpose**: they are the player's whole history, not the
  flag it plays now, and they explain the flag beside its name on the Players board.
- **A guest's card asks nothing**: `GetPlayer` answers a guest with its name alone, which the line holds already. A card
  read for an account not known as a guest (a tile's holder) shows a guest with no progress, whatever `GetProgress`
  says. **A line with no account id asks nothing either**, and reads "This player is gone."
