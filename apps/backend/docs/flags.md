# The flags module

The flags module owns the catalog: the flags the game ships with, and the flags sold since. It also owns the players'
submissions, the paid time of each sold flag, its holder, the Claude judge and the appeals. It asks [arbitration](arbitration.md) for a decision and hears when an operator marks it wrong.

## The catalog

- **The built-in flags come from the page's `static/countries/countries.json`**, copied by `make flags` (checked in CI
  and by the pre-push hook). Never a list kept by hand.
- **A flag is closed, never deleted.** The season standings, the Hall of Fame, the map history and the videos still
  name it. There is no call to delete one. A flag opened by mistake that nobody played for can be deleted by hand in
  postgres, in both `flags.flags` and `planet.heard_flags`.
- **A sold flag's id is `r-` and ten random letters or digits, never its name.** A rename keeps the id. A built-in flag
  has two letters, so no ISO code can collide with a sold one.
- **A flag that left the build keeps the code it shipped with** (Brittany `xb`; England, Scotland and Wales `gb-eng`,
  `gb-sct`, `gb-wls`). So its land, players, chat room, season points and ledger rows stay its own. See
  [Moving a built-in flag to the sold flags](#moving-a-built-in-flag-to-the-sold-flags).
- **Two flags never share a name, whatever its case, a built-in flag included.** It is checked at the open, the rename,
  the approval and a removed flag's return. A unique index on `lower(name)` holds it against two calls at once.
- **A removed flag's name is free. A closed flag keeps its name**, because a player may still claim it.
- **The first to pay takes a name. An approval reserves none.** Two players' flags of one name can both be approved.
  Once one opens, the other is sold nothing and reads `name_taken`; its player sends it again under another name.
- **A sold flag's name is English and is not translated.**
- **A flag's capital is a point (`pin`), never a tile.** Each board numbers its tiles its own way, and a new board
  renumbers them all. Planet seats the flag on it at each Capital Siege. The code and the wire say `pin`; the pages say
  capital.

## What it tells

- **Each change of a flag is a fact recorded through the outbox, in the transaction that changes the flag.** A lost
  `FlagOpened` or `FlagClosed` would leave planet refusing or playing a flag for good.
- **At each boot it tells every flag again**: an open one as `FlagOpened`, a closed or removed one as `FlagClosed`. A
  module that subscribes later hears every flag at the next boot, with no hand migration. A wrong pin is put right the
  same way.
- **Of one flag, the fact with the latest time holds.** The facts go on separate streams, so a listener can hear a close
  before its opening. A fact told again changes nothing.
- **A removal is told as `FlagClosed`.** Planet needs no other word. The removal's note is told to nobody.
- **No fact moves a capital.** A founder cannot change an approved flag.

## Planet keeps a catalog, the others check a code's shape

- **Planet alone keeps the flags it heard** (`planet.heard_flags`), because whether a flag is open is a rule of the
  click. A click for a sold flag is one read of planet's own postgres, not an RPC to the flags module. A built-in flag
  is never read from postgres, so a normal click costs nothing more.
- **The chat, scoring and player check only a code's shape** (`cpflags.Codes`): two letters, `gb-` and three, or `r-`
  and ten. They only show a flag or filter by one, so a made-up code shows as its code with a grey flag and harms
  nothing. `shared/cpflags` is platform data: reading it does not make a module depend on the flags module.
- **A closed flag is refused as an unknown one** for a click, a pledge and every charge.
- **A closed flag's land and shields stay**, and so do its season points. The game never removes land by itself.
- **Its players pick another flag at once, with no hour of wait.** Nothing is written at the close: the next pledge does
  it.
- **While the rules lock the flags (a battle), a closed flag stays playable** until the lock lifts. The flags module
  closes a flag at its end date and knows no battle; the lock is planet's.
- **Its chat room can be read but not written.**

## The stream

- **The flags module tells the pages itself, on a stream of its own.** It reads no token: every page hears the same,
  and never a flag's holder.
- **Only a fact decided since this process started is news.** The restatement at each boot is skipped. A page reads
  `ListFlags` each time its stream opens, so it misses nothing told while the stream was down.
- **`ListFlags` has no cache header**: a cached answer would not hold a flag opened while the page's stream was down.
- **A stream that falls 32 flags behind is closed, not skipped.** Its page opens it again and reads the list.
- **Trap: this stream is the seventh of a guest page.** Over HTTP/2 the streams share one connection. On a local
  HTTP/1.1 stack the browser has 6 connections per host, and the unary calls wait behind the streams.

## The operator's calls

- **Open a flag only when the owner says so.** Every player sees it at once, and a flag is never deleted.
- **A flag opened by hand has no holder.** Nobody pays for it until its time ends; then any player may claim it.
- **Each change reads the flag `FOR UPDATE`**, so two changes at once never undo each other. A rename while the runner
  closes the flag at its end keeps it closed.
- **The upload is deleted only once the flag is kept**, so a refused open can be tried again with the same file.
- **`AddTime` brings a closed or removed flag back**, however long ago, with the same code, name, picture, holder and
  land. A removed flag whose name a new flag took since is refused: rename one of them first.
- **`CloseFlag` is a removal, for good, with a note its holder reads.** The EU's rules for online platforms ask for this
  statement of reasons. It is a free note, not a list of reasons, and every removal has one. Nobody pays for a removed
  flag; only `AddTime` brings it back.
- **At its end a flag closes by itself**, checked every 30 seconds.

## Submissions

A signed-in player submits a flag (a name, a picture, a capital and an optional anthem). The judge or the operator
approves or rejects it.

- **Pay first, review after.** A buyer who waits a day to pay may change their mind. The time paid waits for the
  review; an approval opens the flag with it, and a rejection is refunded by the shop.
- **Only a signed-in account submits, never a guest.** A guest account is deleted after 90 days away, and a flag needs a
  founder that lasts.
- **An account's submissions wait side by side.** A new one never replaces or waits for the others.
- **A player changes a submission only while it waits, never once decided, paid or appealed.** The change is a new
  submission that replaces the old one in one transaction. The old id is then `NotFound`, so the operator never
  approves a picture it did not see.
- **A submission's picture stays private until its approval.** The operator sees it through a link to the private
  bucket.
- **The share of the picture in colours past its 8 most common flags a likely photo.** Measured on the built-in flags:
  0 to 10%; photos: 24 to 65%. The backoffice warns from 15%.
- **A deleted account's submissions keep its id**, as the ledger's takes do. Hearing `PlayerForgotten` would make the
  flags module speak player's language, and player already speaks the flags' (a cycle).
- **20 upload links a day per account and address together**: each link is room in the bucket.
- **`name_taken` and `GetPayable` share one rule**, written twice: in Go and in the query's SQL.
  `submissions_query/parity_test.go` holds the two together. Change both or neither.
- **A removal's note is in the game, never by email.** Only the holder's `ListMySubmissions` carries it.
- **Never approve or open a player's flag in production unless the owner says so.**
- **While the shop sells, the operator's list shows only the waiting flags paid for or appealed.** A flag left unpaid
  waits unseen.
- **An approval checks the picture against the hash the submission keeps**, then makes it public.
- **A rejection has a reason and a note the player reads** (the EU's statement of reasons again). The shop refunds what
  was paid. The picture never becomes public, and stays private while the founder can appeal.
- **Only the operator deletes a rejected picture, one at a time** (`DeleteRejectedPicture`), for a picture that is
  unlawful to keep. Nothing deletes one by age. The file goes first, then the row's `picture_held`, so a row never says
  it holds a picture that is gone. The submission stays, and its player can no longer appeal it.

## Paid time

- **The shop is downstream.** It asks `GetPayable` before a checkout, and calls `GrantTime` and `TakeBackTime` in the
  flags' words, each under the payment's grant id.
- **`GetPayable` never sells a submission whose name another flag holds now.** Before this rule, a second player's
  "Heiliges Römisches Reich" was approved 6 minutes before another player's flag of that name opened; a payment would
  have bought nothing and been refunded.
- **`GetPayable` answers `same_flag`**: the flag and the submission that opened it. The shop sells no second plan while a
  renewal of either runs.
- **A payment grants its time once**, keyed by the payment's id under an advisory lock. Called again, `GrantTime`
  grants nothing and answers what the first call did.
- **A waiting submission holds the time.** At the approval, each payment held is granted from now. So the time starts at
  the approval, never at the payment.
- **A refund closes the flag now, never at the past end.** The past end could be before the opening, and planet keeps
  the fact with the latest time.
- **A refund never cuts the time of the player who claimed the flag after.** A flag that opened again since the grant
  keeps its time.
- **A refund heard before its grant makes the grant come to nothing**, and the grant then answers OK: the shop calls
  from two subscribers, with no order between them, and the money went back already.
- **A payment the rules refuse buys nothing, for good.** It is kept as taken back and refused, and `GrantTime` answers
  `FailedPrecondition`: the shop refunds it and cancels its renewal. Called again, it answers `FailedPrecondition`
  again, so a first answer lost on the way never reads as a grant. Only a race or a late renewal leaves one, since the
  shop checked before the checkout.
- **The submission is read `FOR UPDATE`**, so a payment and the operator's `OpenSubmittedFlag` never open one flag twice.

## Flag time held

An account holds flag time (a week, a month or a year) as credits, and spends a credit on a flag later, as a payment
would.

- **Flag time lives in the flags module, never in coins.** The coins buy a credit by calling `GrantCredit` in the flags'
  words.
- **A credit is granted once by its id**; its id given with another account, period or source is refused.
- **Only the [shop](shop.md#choosing-credit-or-cash) asks to spend a credit**, over the internal listener after
  checking its outstanding orders. Flags verifies ownership, approval and the target again in the spend transaction.
- **A credit is never spent on a submission that waits.** A rejection refunds payments, not credits.
- **A refused use keeps nothing.** The transaction rolls back and the credit stays held: nothing is refunded, so
  nothing is kept refused.
- **A credit's time is never taken back**: no refund names it.
- **Prestige, not power**: a credit buys flag time and no other edge.
- **Euros give no credit yet**, but the `source` column is there from the first day. Feature debt the owner accepted.

## The flags that wait

- **`ListUnpaidSubmissions` lists the approved flags their founder could pay for today**, for promo's marketing mails.
  The parity test holds it to `GetPayable`. The question names no mail.

## Holders and claims

- **A flag lives only while someone pays for it.** Before this rule a closed flag came back for its founder alone, and its
  name was taken for good.
- **The holder is the account whose payment opened the flag or claimed it last.** It stays after the time ends, until
  another account claims the flag, and stays on a removed flag so the holder reads the note.
- **While a flag is open, only its holder adds time.**
- **Once its time ended, any signed-in account may claim it, forever**: the same code, name, picture, pin, land and
  players, with no new review.
- **A payment ordered before the flag's time ended claims nothing.** So an old holder's late renewal, charged after
  another account claimed the flag, is refused and refunded. The holder's own late renewal still opens its flag.
- **A new holder is told (`FlagHeld`)**, never the same holder again and never at a boot. Planet may prompt the holder
  to use its [seasonal move](move-offer.md). Flag time and the move allowance are independent.

## The judge

A Claude model reviews each flag as it is sent, while its buyer is on Stripe's page. With no API key nothing is sent,
and the operator reviews every flag.

- **The model is called through [arbitration](arbitration.md)** (task `flags.submission`), which keeps the settings and a
  record of each decision. The flags keep the case (`judgements.Cases`), the policy (`claude_flag_judge`) and the effect.
- A wrong rejection goes through the usual approval in one transaction. A pending appeal is answered as accepted.
  Without an appeal, the founder sees an ordinary approval and keeps the right to appeal. The founder can then pay.
  This approval cannot release held time, since its refund may still be in flight. A final decision on an appeal,
  a deleted picture or a name now taken prevents automatic approval.
- **A wrong approval before opening goes through rejection.** The player gets the usual rejection with a fixed
  explanation. The operator's note stays private. Flags cancels time still held for review in the same transaction.
  The rejection identifies the withdrawn approval and its held grants so Shop can stop sales and return eligible
  payments in Shekels without issuing a provider refund.
- **A wrong approval after payment removes the flag** while the original opening is still active. The usual close
  leaves land and shields in place. Flags replaces each spent credit with one for the same account and duration.
  It commits the close, replacement credits and `FlagApprovalWithdrawn` together. The fact names the submission,
  flag and outstanding payment grants, including added time. If another purchase opened the flag before
  the initial payment left review, Flags cancels that pending time and includes its grant id too.
  [Shop](shop.md) returns Shekels for those grants.
- **Every removal, including a hand close, tells Shop `FlagRemoved`** with the flag and all its submission ids.
  This stops renewals and closes checkout pages independently of any wallet return. Natural expiry sends only
  `FlagClosed`. A hand close alone gives no credit.
- A different decision id, an unsure verdict, a rejection, a hand close, expired time or a later opening leaves
  the current state and payments alone. Duplicate delivery checks the same locked rows.
- **It judges every waiting submission, paid or not**, so a flag paid a minute later is decided already.
- **The review rule is in `judgements/claude_flag_judge/instructions.md`.** In short: the picture looks like a flag; it
  is not too political (no flag of an ideology or a movement, and no separatist state in a war going on now, which puts
  the game's TikTok and YouTube posts at risk); its name reads as a state's, real, historical, fictional or invented.
  **The picture decides, not the name**: another version of a country is fine, but a built-in flag with a small change
  confuses the map and is `exists`.
- **It sees the names of every sold flag but the removed ones**: a removed flag's place is free.
- **Reject only when sure, else unsure.** A wrong approval shows a bad flag to every player and in the clips. A wrong
  rejection loses a player who paid. Unsure only costs a wait. An answer cut short or one the game cannot read is
  unsure.
- **The ruling goes through the operator's own use cases**, so an approval or a rejection by the judge has the same
  effects as the operator's.
- **The judgement is kept under the submission's row lock.** The judgement and the payment both read the submission
  `FOR UPDATE`, so exactly one of them sees both halves and tells `ReviewAsked` for a paid unsure flag. An unsure flag
  never paid for is told nothing.
- **A person looks again on request, once.** The terms of sale say so: the EU's rule on decisions made by a machine.

## Ask a person

- **The founder may appeal the judge's rejection, once**, while its picture is still held. The operator's own
  rejection is final.
- **An appealed flag is never judged again**, shows to the operator even unpaid, and cannot be replaced.
- **No money moves at the appeal**: the payment was refunded at the judge's rejection. An approval then asks the player
  to pay again.

### The operator's reopen

- **The operator may reopen the judge's rejection, kept as the founder's appeal.** So it shows unpaid, is never judged
  again, and its founder can neither replace it nor appeal. Nobody is told: the operator is the person who looks.

## Anthems

The design and its why: [A sold flag's anthem](../../../docs/flag-anthems.md).

- **The backend keeps a code, not a recording.** The page owns the recordings and offers only the codes it has one for.
  So no list is vendored here.
- **The anthem is the flag's, not the holder's**: a claim keeps it.
- **Only the holder sets it**, open or closed, never on a removed flag. A flag opened by hand has no holder, so nobody
  sets its anthem.
- **No judge for a library pick**: the game ships the recording.

## The pictures

- **A sold flag's picture is never in the atlas**: no deploy per flag, and pages load only the pictures of the flags
  there are.
- **The server draws each picture again.** Only PNG, JPEG or WebP, read by its first bytes, whatever the upload said.
  SVG is refused (it can carry a script), and so is any animation. The output is a PNG, which drops every chunk but the
  pixels (names, places and dates the file held).
- **A picture is named by its content's hash and cached as immutable**: a name never holds another picture.
- **The pictures are public on `media.clickplanet.lol`.** The zone must let that path through and add
  `Access-Control-Allow-Origin: *`: WebGL reads a picture with CORS, and the cache keeps one copy whatever the origin
  (`deploy/vps/README.md`, "Sold flags' pictures").
- **With the pictures off, no flag can be opened.**
- **Not done: a lifecycle rule on `flags/uploads/`.** A file uploaded and never submitted stays in the bucket.

## Moving a built-in flag to the sold flags

Brittany, then England, Scotland and Wales, moved this way. The flag keeps its code, so nothing of it is rewritten.

1. Take it out of the build: `countries.json` (`make flags`), the atlas, its SVG, its fit, its names in the page's
   languages, and the backoffice's and the alerts' own names for it.
2. Move its quiz questions to the parent country's subject, ids kept so their ratings stay. The quiz generator takes
   only a subject the game ships.
3. Write a flags migration that opens it as a sold flag: its name, an end, its picture as `pictures.Redraw` draws it, and
   its pin.
4. Write a planet migration that marks it heard open, on its pin, in the same deploy. Without it, a player could be told
   its flag closed in the second before the restatement arrives.
5. Put its picture in the bucket by hand (`clickplanet-media`, `flags/pictures/<sha256>.png`, `Content-Type: image/png`,
   `Cache-Control: public, max-age=31536000, immutable`). Until then the page draws it blank.
6. Deploy the frontend first, then the backend ([A server restart reloads the page](../../../docs/reload-on-restart.md)).

What it loses: its translated names, its old address (`clickplanet.lol/<code>/<name>`), and its Discord role until its
next grant. Its anthem stays: the page maps a code to a recording whatever the build lists.
