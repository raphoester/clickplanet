# A sold flag's anthem

A sold flag may have an anthem, which the game plays as it plays a country's: in the leader's frame when the flag leads
the board. The game's own library is built (the backend's [flags module](../apps/backend/docs/flags.md#anthems)); a
recording from Wikimedia Commons is designed and not built.

## The owner's decisions

- **Optional.** A flag opens with no anthem.
- **Chosen by the player** at the submission, or later by the flag's holder. Never by the operator alone.
- **Never on the player's word.** A player who uploads a file and ticks "it is free" is out: "I don't think we can
  delegate that responsibility to the player." The rights rest on a source the game can check.
- **Two sources**: the game's own library, and a recording on Wikimedia Commons.
- **Licences**: public domain, CC0, CC BY and CC BY-SA. The last two need a credit wherever the recording plays.

## Why no upload

**Nobody can tell from a file who owns a recording.** The Claude API reads text, images and PDFs, not audio. A model
that could listen still could not tell a performer's copyright from a public-domain tune. An anthem's tune is mostly
old enough to be free, but each recording has its own rights (the performer's and the label's). So the game takes no
file from the player: only a recording it ships, or one Commons hosts under a free licence (Commons' volunteers check
each upload and delete what is not free).

## The game's library

- **Every recording the game plays for a country** is picked by its country's code. No judge is needed. The US Navy
  Band's recordings are public domain. [Antarctica's music](../apps/frontend/docs/sound.md#the-leaders-anthem) is
  licensed under CC BY 4.0, so its credit follows the recording wherever it plays.
- **The backend keeps a code, not the list.** The page offers only the codes it has a recording for. Vendoring the list
  for the backend was weighed and left: a check and a copy for a call no page makes.
- **Two flags may share a recording.**

## Wikimedia Commons (not built)

**The player pastes a link to a Commons file** (its file page, a Wikipedia file page that shows a Commons file, or the
file's own address). A file only a Wikipedia hosts is refused: the English Wikipedia keeps non-free files under fair
use, and Commons keeps free ones alone.

**The server refuses in code, before any model**, a file that is:

- not on Commons, or deleted;
- not audio (a video, an image, a MIDI);
- under another licence than `pd`, `cc0`, `cc-by-<v>` or `cc-by-sa-<v>`, or with any restriction;
- less than 30 days old: Commons' patrollers have not seen it, and a player could have uploaded a label's recording as
  "own work" that morning;
- tagged with a problem (a deletion request, a copyright violation, no source, no permission, no licence);
- without an MP3 on Commons (Safari plays no Ogg Vorbis);
- longer than 6 minutes, or an MP3 above 10 MB.

Decisions for the build:

- **The game keeps its own copy** of the MP3 on `media.clickplanet.lol`, as the flags' pictures (CORS for Web Audio). A
  file overwritten on Commons later is not the one checked, so the revision's timestamp and SHA-1 are kept.
- **The credit is kept** (title, author, source, licence) and shown under the player: "Recording: <author> · <licence> ·
  Wikimedia Commons".
- **A Claude judge reads what Commons says of the file, never the sound.** It approves music fit for a state's anthem
  that passes the flag's political test and whose licence is believable (a famous label's recording uploaded as "own
  work" by someone else is a reject). Unsure in every other case: a wrong approval plays a stolen or hateful recording
  to every player; a wrong rejection only costs a player its anthem.
- **An anthem never holds a flag's review**, and its rejection never rejects or refunds the flag.
- **One anthem plays and one waits at most.** A change waits for its verdict while the anthem before it plays.
- **Commons is read again every week.** An anthem whose file was deleted, re-licensed or tagged is removed, and its
  holder told why.
- **No clip plays a Commons anthem**: CC BY-SA would make the clip a share-alike work, and TikTok and YouTube captions
  are no place for credits.
- **No loudness levelling of a Commons recording**: the server has no ffmpeg.

## Not built yet

- The Commons link, its checks in code, the copy, the credit, and the operator's review on the backoffice.
- The operator's removal of an anthem with a note the holder reads.
- The Commons judge, and `ReviewAsked`'s cause for an anthem it leaves unsure.
- The weekly read of Commons.
- First step of the build: read a real Commons API answer and pin it in the adapter's test. The field names in this
  design were written from memory.
