# The list of flags

**The built-in flags are in the build. The sold flags come from the server** (`ListFlags` and the flags module's
stream). `FlagCatalog` (`domain/flags.ts`) merges the two. A sold flag's code has a shape the build does not ship: `r-`
and ten letters or digits, or the code a flag kept when it left the build (Brittany, England, Scotland and Wales; see
the backend's [flags module](../../backend/docs/flags.md#moving-a-built-in-flag-to-the-sold-flags)).

- **A built-in flag keeps the page's own names and sprite**, whatever the list says of it.
- **A closed flag stays known**: history and the boards still name it and draw it, and its land stays. It is not
  playable, so the picker leaves it out.
- **A sold flag's name is the list's English name, never translated.**

## When the page reads the list

- **At load, and each time the flags stream opens.** A `flag_changed` is merged with no read. A flag told during a read
  is merged again over that read's answer, which may be older.
- **At most one read in flight**, and one queued after it, never two.
- **An unknown code starts one read, never more.** A code still unknown after its read never starts another. Trap: on
  2026-10-31 a new enum value made old tabs reconnect every 500 ms, so nothing here may loop on an unknown flag.
- **Only the load read may come from the browser's cache.** Every later read goes past it, since it reads because the
  list may have changed.
- **A read that fails keeps the flags the page knows.** A server with no flags module leaves the built-in flags.

## A sold flag on the globe

- **The built atlas stays as it is, and each sold flag is drawn under it in the same texture**
  (`packages/globe/src/flagAtlas.ts`). With no sold flag the texture is the built atlas, unchanged.
- **A sold flag's number is given once and never changes while the page lives**, so a tile keeps it. At most 256 sold
  flags (`SOLD_MOST`); a flag past them wears the blank.
- **The 16 rows under the built atlas repeat its last row**, so a sample past a bottom flag's edge finds its own colours.
- **The texture grows by 256 rows**, so the built atlas keeps its texels' place in every mip level, and never past
  4,096 rows: some players' GPUs take no more.
- **A picture is sent to the GPU only while the camera is not moving.** Until then the flag wears the blank.
- **A flag opened, closed or opened again while the page is open is drawn with no reload.** The globe follows the store
  itself, so the archive's and the clips' globes draw sold flags too.

## A sold flag in the page

- **Its picture is its public URL** wherever the page draws a flag as a picture.
- **Its anthem is a built-in flag's code**, chosen by its holder (see [A sold flag's
  anthem](../../../docs/flag-anthems.md)). `FlagCatalog.recordingOf` gives the code whose recording plays.
- **`media.clickplanet.lol` must answer `Access-Control-Allow-Origin: *`** (a Cloudflare rule): the globe and the share
  card read the pictures with CORS. The game's pages send no Content-Security-Policy; one added must allow that origin in
  `img-src` and `connect-src`.

## A held flag closed

- **`GetAllegiance` answers `closed` when the flag held is closed and no lock of the rules holds it.** In a battle the
  server keeps the flag playable, and `closed` stays false.
- **The page reads the allegiance again when the stream tells that the held flag closed or came back.**
- **The closed flag's window has no close**: nothing plays for the flag held, so the player must pick another.

## A code the page does not know

**Every place that looks up a flag by its code survives a code it does not know.** Until the list names it, a code
reads as itself, with a plain grey flag and no anthem. The globe gives it a number and the blank. The flag held and a
share link's flag are set as they are, known or not. A share link's sold flag waits for the first read, and is chosen
only if it is open and the player has not changed flag meanwhile.

## In fake mode

The fake lists Brittany, England, Scotland and Wales as the server does, and keeps the server's rules on a name.
**Nothing ends a flag when its time runs out: `endFlag(code)` does.** `openFlag` gives a flag no pin and no holder. The
console commands are in [Commands](commands.md).

## Not built yet

- A sold flag's name in other languages.
