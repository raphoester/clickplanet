# Sound

**There is no audio file for the effects**: every sound is built from oscillators and noise with the Web Audio API at
the moment it plays (`synths.ts`). Tuning a sound is changing numbers there. The sounds Country Clicker plays too are in
the shared package's `synths.ts`.

- **`play` never changes identity** and reads the settings when it plays: a change of `useGlobe`'s inputs rebuilds the
  globe, and a sound toggle must not do that.
- **Each sound has a least gap** (`MIN_GAP_MS`), or fast clicks and a busy chat are one long buzz. Nothing plays in a
  hidden tab.
- **Only the player who made a spread or an enclosure hears it.** An enclosure carries `yours`; a spread does not say
  whose it is, so `domain/ownClicks.ts` remembers the tiles this page clicked in the last 3 s, and a broadcast on one of
  them, for the same country, is ours.
- **A bomb's boom is scheduled `IMPACT_DELAY` after its broadcast**, so it lands with the tiles. Others' bombs, mines and
  traps play softer.
- **A refusal sound means the server said no.** `reportClickFailure` returns whether the server refused: a transport
  fault is not a "nope".
- **A player's own chat message never pings**: it is filtered on the account as well as on `mine`, since its broadcast
  can arrive before the send's answer fills `mine` in. A guest's first message can still ping: its account is known
  only once a message of its own came back.

## The audio context

**Audio is locked until a gesture.** The browser lets an `AudioContext` start only inside a tap or a key, so a sound
before the first gesture is silent by design.

**A context runs only while it can be heard.** A running context keeps the audio hardware and the browser's audio
thread awake, sound or not. Measured with nothing playing: 11.4% of a core with both contexts running, 9.0% with one
suspended.

- **No context while every sound is off.** Turning a sound on previews it, and the preview makes the context inside
  that tap.
- **The effects' context is suspended 10 s after the last sound** (`SILENCE_MS`), longer than the longest sound. The
  next sound resumes it, and drops itself if the wake takes more than `LATE_MS`. **Each gesture resumes it at once**,
  because iOS lets a context start only inside a gesture, never after a wait.
- **The anthem's context is made only when the anthem is heard**, after a gesture, and suspended a second after it goes
  quiet (off, volume 0, muted or hidden tab). React runs a tap's effects inside the tap, so iOS sees the gesture. A
  recording is fetched only to be heard.

## The interface's sounds

**One switch, "Buttons and menus", covers the press, the hover and the panel; each is quieter and shorter than the
tile click**, which stays the loudest sound heard often.

- **No component plays them.** `listenForInterfaceSounds` listens once on the window: a press on a button of the shared
  classes, a mouse entering one, a panel mounting (`usePanelSound`). A disabled button is silent.
- **The hover ticks only for a fine pointer that can hover** (`(hover: hover) and (pointer: fine)`): never on touch or
  pen.
- **Their gaps** keep a fast sweep over a menu from buzzing, and StrictMode's second mount from playing the panel twice.

## The leader's anthem

**The one sound that is a file.** The page plays the anthem of the country first on the board, in the order picked, on
a loop, with a player in the leader's frame. So the frame and the music always name one country.

- **The recordings are the US Navy Band's** (public domain). `npm run anthems` downloads them, normalises loudness, trims
  the silence so the loop has no gap, and writes `static/anthems/<code>-<hash>.m4a` and `anthemsAsset.ts`. It needs
  ffmpeg. The titles are written by hand (`TITLES` in the script): Wikidata's labels mix titles with "National Anthem
  of X". Territories share their country's file (`SHARES`). A sold flag plays the recording its holder chose from this
  library (see [A sold flag's anthem](../../../docs/flag-anthems.md)).
- **A new leader must hold first place 15 s before the music follows** (`HOLD_MS` in `domain/anthemLeader.ts`), so two
  countries trading first place do not restart it. Meanwhile the frame shows the last one's anthem under its own flag.
  **The first leader, and the leader of another order the player picks, play at once**: the hold is for a race, not for
  the player's own switch. The board reaches `useAnthem` only once the map is loaded: a half-loaded map's leader is not
  the real one.
- **Two `<audio>` elements crossfade through Web Audio gain nodes. Not `audio.volume`: iOS ignores it.** A muted or
  hidden tab fades out and pauses rather than streaming silence.
- **The player is built once**, so a tick or a toggle never restarts the music. Play and volume write
  `SoundSettings.anthem`, so the frame and Settings never disagree.

## A local page is silent

**A page served from this machine starts with every sound off**: `npm run dev`, and any build on a local host
(`localhost` or a `.localhost` name, `0.0.0.0`, `[::1]`, `[::]`, a loopback or private IPv4 address, a `.local` name:
`isLocalHost` in `packages/globe`). Agents drive headless Chromes on the owner's computer, and their sound reaches its
speakers. A production build served on `127.0.0.1` is not `DEV`, so the host decides too. Turn sound on in Settings
to hear it there.

- **A local page keeps its settings under its own key** (`…-local`), so a setting stored on that origin before, by any
  build, never turns the sound on.
- **A recording the player asks for plays muted there until sound is on** (`previewMuted`): the anthem preview of the
  flag forms, and the video preview's own volume button. The live site plays them whatever the switch says.
- **Country Clicker has no sound setting**, so its local page plays nothing.
- **Every Chrome a script or an agent starts must pass `--mute-audio`**, headless or not: the live site plays its
  sounds, and a local page plays the ones turned on. The frontend's scripts do.
