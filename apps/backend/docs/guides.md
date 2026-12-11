# Guides (`internal/guides/`)

The guides module keeps, per account, what the page has already shown its player once: a tutorial step, a notice, a
moment. A second browser of the same account then shows none of it again. Guests are accounts too.

## Why a module, and not facts

- **A guide is read from a fact where one exists.** The first-visit guide asks progression's `GetStats`: an account
  with enough takes is no newcomer. The page computes nothing else from facts it does not have.
- **Most of what the page shows once answers to no fact.** "This player saw the fortify tip" or "the page told this
  flag's loss up to this time" is not a game event. So it lives here, in a module of its own, and no game module
  learns about the page's screens.
- **This bends the rule "no backend shaped for a screen"**, by choice of the owner: the marks are the page's own
  memory, not a view of game data. Keep it that way: no game module reads the marks, and the module decides nothing
  for the game.

## The marks

- **One shape for every guide: a mark is `(guide, key, at)`, one row per account, guide and key.** A guide that shows
  something once per thing keys it by that thing (a clip's post id, a mission and its stage). A guide that needs "the
  last one" reads its newest mark. The guide is a postgres enum: a closed set, one value per proto `Guide`.
- **A write keeps the union and the later time.** Each browser uploads what it has; `ON CONFLICT` keeps
  `GREATEST(at)`. Two browsers never undo each other, so the merge needs no versions.
- **A guide keeps its newest 50 marks per account.** A guide only reads its last few. The prune runs in the same
  transaction as the write, under an advisory lock per account, so two writes cannot both prune.
- **Bounds: 500 marks per call, a key of 1 to 200 bytes, a time between the years 2000 and 3000.** One bad mark
  refuses the whole call with `InvalidArgument`: the page sends again only what it can fix.
- **`PlayerForgotten` deletes every mark of the account.**

## Who may call

- **Both RPCs take the identity token (`Identified`)**: a guest holds one from its first click. A caller with no token
  has no account, and the page keeps its marks in the browser until it has one.

## Old pages and new guides

- **A new guide is a new enum value in the proto, the Go constants and a migration that adds it to the enum.** The
  page must ignore a value it does not know, or an old tab could loop on it. The server refuses an unknown value
  from a page, so the page deploys after the backend that knows the value.
