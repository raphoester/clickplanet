# Answering a note

The Ideas and bugs inbox (`src/support/`, `#/notes`): the open notes first, one note with its conversation, an answer
or a close, then the next. The server's side is the backend's [Answering a
note](../../backend/docs/support.md#answering-a-note).

- **The list reads the notes twice**: the open ones and every note. "Open" is the server's rule (an address, and the
  player wrote last), so the page never computes it.
- **Send asks first and names the address** the answer goes to. Close without answering asks too.
- **A refusal is said under its button, and the text typed stays.** `unavailable` is a mail that did not go and nothing
  was kept: send again.
- **A note with no address cannot be answered** (sent before notes kept one, or anonymized at 90 days), so it shows no
  answer box.
- **A reply from another address than the note's shows that address** in place of the player's name.

## Who sent a note

- **A note is always sent from an account.** Its account is blank only once the account was deleted: the backend
  anonymizes the note and keeps its text.
- **`ListNotes` carries no name**, so the page asks `GetPlayers` for the senders. Names that cannot be read leave the
  notes listed, each sender "no name".

## A note's photos and videos

- **The file links are signed for an hour** (`support.attachments.linkTTL`): Reload signs new ones.
- **A file the browser cannot show** (HEIC outside Safari, a QuickTime video Chrome cannot decode) keeps its Open link.
