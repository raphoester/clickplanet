# Support

What a player sends the operator: an idea or a bug report from Settings, and a report of another player from that
player's card or a chat message. The server's side is the backend's [Support](../../backend/docs/support.md).

## Sending

- **A send carries the click token, minted when none is held**, so a guest sends too. A refused token is dropped and the
  call made once more with a fresh one.
- **A send is never retried.** A call that landed and lost its answer would be kept twice, and the text is still in the
  box.
- **The rate limit's line says "Try again later"**: the wait can be a day.
- **One form, `NoteModal`, for all three.** A click beside it does not close it once something is typed.
- **One Feedback entry for an idea and for a bug**, with a pick between the two. Two tiles for the two calls were one
  tile too many in a place of eight.

## What a note says of the page

- **The graphics card comes from the globe's own WebGL context.** No second context is made to ask: a phone has few to
  give. A page cannot read `chrome://gpu`.
- **The build is the name of the bundle the code runs in** (`buildOf(import.meta.url)`), so it needs no build variable.
- **The context is read when the note is sent**, not when the form opens.

## The reply address

- **The form asks for an address only when the account holds none** (`GetMe`'s `has_email`). With one, nothing is sent
  and the server takes the account's.
- **A refused address keeps the form**: the text, the files up and the address typed. The refusal is read from the
  `NoteRefusal` detail, not the code.
- **A player report asks for no address.**

## Photos and videos

- **The server says what a note may carry** (`GetAttachmentRules`). No limit is written in the page. A server with no
  bucket, an older server and a read that failed all give the plain form, with no picker.
- **The files first, the note after.** Each file goes up through its signed link, then the note names every file.
- **The upload is one `PUT` over `XMLHttpRequest`**: `fetch` tells nothing while a body goes up, and a 50 MB video on a
  phone needs a bar. It is not a Connect call: no token, no retry.
- **A file already up is not sent again**, after a failed upload or a refused note.
- **Closing the form calls the upload off and sends nothing.** The `AbortController` is made in an effect: one made once
  per component was aborted by StrictMode before any use, and every upload in dev stopped at 0%.

## Reporting a player

- **The report names the account, never the name.** A name can change hands. A line with no account id has no Report.
- **The report opens in place of the player's card, not over it**: two modals would both close on one Escape.
- **The card's report names a player and no message.** Opened from a chat name, it once sent the message's id, and the
  name is only on the first message of its author's run: the report of an insult sent after "hi" pointed to "hi".
- **Every chat message has its own Report, with no reason asked**: the message is what is reported. A pill that armed on
  the first press and sent on the second was tried: it covered the reply and reaction buttons, and left no room for
  details.
- **A report's Send is lime, as Feedback's is.** In a dialog the confirm is the one thing to press. A navy Send for
  reports was tried, so as not to invite reports: the two dialogs then disagreed, and the report's Send read as off.
- **No Report on a signed-in player's own card or messages.** A guest's own card still has the button; the server refuses
  the report.
