# Flag submissions

A signed-in player makes a flag (a name, a picture, a capital pinned on the globe, an optional anthem), sends it, and
pays for it while it is reviewed. The server's side is the backend's [flags module](../../backend/docs/flags.md); the
payment is [the shop](shop.md).

- **The [storefront](storefront.md) discloses the price before a player starts.** Step 1 collects the flag. Next
  sends it for review while the player reads step 2, the paywall. A flag approved and paid opens at once.
- **The player changes a flag only while it waits and is not paid**, never once paid or decided.
- **The page says "capital" for the pin**: in Capital Siege the flag starts there, as a country starts on its capital.

## The doors

- **Make my flag** opens a new draft with the hometown typed in the preview and the displayed plan selected for
  step 2. Choosing a different term under [Plans](shop.md#its-doors) carries that choice through instead.
- **Your flags** opens the account's [flags and credits](#your-flags). A signed-in player who chooses a cash term
  without entering a place goes to the only flag they can pay for, otherwise to their flags or a new draft.
- **Guests can browse before signing in.** Starting a flag asks the guest to sign in. Email keeps the draft in
  place. A provider return can restore the name and plan from [this tab](storefront.md#leaving-for-sign-in).
- **The flag picker's row always reads "Add your region's flag" and never shows a submission.** When it showed the
  latest one, a founder lost its way to a new flag.
- **The picker's door is a gold candy button with the shop doors' shine**, the shop's door colour. A door that holds
  what the player typed is set in the text face: a player's words are never in the display face.
- **A picker search that finds no country offers to put the typed name on the map.** A search that finds a flag whose
  time ended offers its claim. A removed flag is never offered: its name is free.

## A mail's link

A marketing mail links to `/play?submission=<id>&m=<mail id>` or `/play?flags=mine&m=<mail id>` (see
[Marketing emails](../../../docs/emails.md)).

- **The page tells promo the first click (`MailClicked`) and drops the parameters from the address bar.** A refresh or a
  sign-in tells nothing again.
- **`m` stays in the tab's session storage**, and every checkout of the visit carries it as its source, `mail:<m>`.
- **What the link opens is kept in the tab too**, so a Google or Discord sign-in, which leaves the page, opens it again
  on its return.
- **A browser not signed in sees the sign-in buttons first.** Signed in as another account, the submission is not its
  own, and the door lands on that account's flags.

## The place

- **`FlagSubmissionPlace` is mounted with the game, not inside the picker.** The form is put aside while the pin is
  aimed, and on a phone the sheet that held the picker closes.
- **What was typed stays while the form is aside**, and on step 2 for Back and Fix it.

## Step 1: make your flag

- **No price shows.**
- **A new flag waits beside the others**: it replaces none. Only Back on a flag that waits unpaid makes a change of it.
- **A name that is a flag whose time ended offers its claim, and Next stays off.**
- **A flag sent again because another flag took its name keeps that name off.** With no picture in the draft, the
  player picks the picture again. The page never fetches the approved public picture back into the form: it is the
  server's redraw, and a second redraw would resample it.
- **The page checks the picture's type, size and shape as it is picked.** The server checks it all again, and refuses a
  moving picture, which the page cannot tell.
- **The anthem picker lists each recording once, under the country it was made for.** It never takes a file of the
  player's: see [A sold flag's anthem](../../../docs/flag-anthems.md).
- **Each send uploads the picture again**: the server may have used or dropped an upload it refused.
- **A change refused as `decided` shows that flag's paywall**, read again: the judge decided it while the player changed
  it.
- **Closing the form calls the upload off** (an `AbortController` made in an effect: one made once per component was
  aborted by StrictMode before any use). A click beside the form does not close it once something is typed.

### The flag card

`FlagCard` shows the flag on the game's own map, at its capital: a real shot of the globe, not hexagons drawn on the
card.

- **The globe flies to the capital behind the modal.** For one frame the capital's tile and 3 rings around it wear the
  picture, under a flag code no flag has.
- **That frame shows no shield and no other mark** (rings, another capital's crown, a mine, a trap), but the game's own
  capital crown. Shields' badges covered the new flag, and a crown drawn by the card floated between the tiles.
- **It is paint only, a ghost**: no count, version or read sees it, and the tiles go back at once.
- **Land previews** keep each tile at its playing size. A pin at sea has no tile to paint. For that pin the camera
  pulls back once to frame the globe and the card shows the chosen flag alongside it. The original pin stays put.
- **One shot per picture and capital for the visit.**

## Aiming the capital

- **The capital is aimed as a rally is** ([Rally](charges.md#rally)): a tap on any point, land or sea, at any zoom, with no fly
  down from orbit.
- **The point is read in the backend's convention** (y the north pole, longitude 0 on −x).

## Step 2: the paywall

- On a compact screen the card places the picture beside the flag details. The single set of payment actions lives
  in the dialog footer. Scroll the body to compare terms and give consent. A pending check can remove the Pay action
  entirely. The [storefront](storefront.md) and review share the current territory move disclosure.
- **Pay never waits for the verdict.** While the flag waits, the page reads `ListMySubmissions` every 3 seconds for 2
  minutes at most, and a newer read of the flag wins over the one sent.
- **A flag whose name another flag took shows no plan and no Pay**, and offers "Send it under another name" (the server's
  `name_taken`). The first to pay takes a name; an approval reserves none. A paid one is rejected as `exists` and
  refunded.
- **A checkout the shop refuses reads the submissions again**, so a name taken while the paywall showed reads as above.
- **The judge's rejection offers "Ask a person to look again", once.** The operator's rejection after it is final. No
  plan shows before any payment of a rejected flag.
- **"Fix it" sends a new submission**: a decided submission is never replaced.

## Your flags

- **One row per flag, and a row is one button to the flag's own page.** No chip, plan, note or button in the list: the
  owner rejected rows that put them on three corners, then rows with a big button each.
- **What shows**: each flag held, then each flag sent whose flag did not open; the newest of a name only; none of a name
  the account holds.
- **A finished row can be hidden** (a flag removed, rejected, or approved and left unpaid), never one that waits. The
  hidden rows are `flagRow` [guide](guides.md) marks, so they stay hidden in every browser of the account. A removed flag that comes back shows again.
- **A row's flag is shown whole**: a picture of another shape gets bars in its well, never a crop.
- **Flag time held is one line per length, with no button**: it is spent on a flag's page.

## Flag time held

- **A credit is spent where a payment would be**: on an approved, unpaid flag whose name is free, never one that waits;
  and on a flag the account holds or whose time ended, never a removed one.
- **No consent box**: no money moves.
- **The [shop](shop.md#back-from-stripe) checks for an outstanding payment across tabs** before asking flags to
  spend the credit. The call still takes the click token. A use is never retried because it may already have landed.
- **A lost answer keeps the original credit ID and blocks another payment on that target**, even if the player
  closes and reopens the offer. Check status reads the buyer's credits and the uncached flag list. A read already
  in flight can predate the attempt. A credit disappearing proves delivery only together with the opened submission
  or a later expiry on a flag the buyer holds. A confirmed extension returns the open offer to Your flags so spending
  another credit requires selecting the flag again.
- **The server can finish a disconnected spend for seven seconds.** If the credit still appears, check again after
  ten seconds. Only a fresh read started after that wait can release a still-held credit. Failed or inconclusive
  checks leave a read-only check available. The next credit of the same length is a separate purchase.

## A flag's pay page

- **A flag held and a claim open the same page as a new flag's paywall.**
- **Nothing is offered for a removed flag, nor for an open flag another account holds.**
- **The holder sets the anthem there**, sent at once. A claim keeps the flag's anthem.

### What the player reads

- **Once a submission opened its flag, the page shows the flag's state, not the submission's.** The server keeps the
  submission `opened` for good, while the flag closes, is removed and opens again.
- **A removal's note is the operator's own words, in English, never translated.**
- **The page reads the submissions again when a flag the account holds closes or comes back**, so the note shows at once
  and a flag claimed by another leaves the list.
- **One read at a time, one queued behind it.** A read that fails keeps what is shown.
- **Changing buyers clears the form, submissions and credits immediately**, even on a direct switch between two
  linked accounts. Old replies cannot reopen the paywall. A profile arriving for the same sign-in keeps the offer,
  as does a guest signing in to finish a draft.
- **Each decision is told once on the news line.** The states told are `flagSubmission` [guide](guides.md) marks, so a
  reload or another browser tells nothing again, and nothing is told before the marks are known. A verdict after an
  appeal is told again.
- **Nothing is told before the list of flags is read**: an opened flag would be told open, then closed.
- **Nothing is told of a flag another player claimed since.**

## Once the flag opens

A newly held flag can prompt the player to use the same [seasonal move](move-offer.md) available in the picker.

## In fake mode

Sign in first (`signIn()`). The fake reads the verdict within 3 seconds, as the page polls, and after each verdict it
reopens the flags stream so the page reads it. The console commands are in [Commands](commands.md).

## Not built yet

- **A decision while no paywall shows and the stream stays up.** The server tells none on a stream, so the page learns
  it at the next opening of the flags stream, of the flow, or at a load.
