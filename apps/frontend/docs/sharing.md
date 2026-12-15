# Sharing the globe

The game's own map is the marketing material. The Share place (`src/app/share/`, opened from the top row of Settings,
[Screen](screen.md)) takes a picture of the globe, and hands out a link that brings a newcomer in under the player's flag. Above
them is "Make my video" ([Player videos](player-videos.md)). `src/domain/shareCard.ts` holds everything decided before
a pixel is drawn.

## The address

- **Every share carries the player's address**: `clickplanet.lol/r?f=<flag>&r=<name>`, or the flag alone for a guest.
  `/r` is the recruit link's source; a video's is `/v` ([Arrivals](arrivals.md)).
- **One `ShareAddress` decides which name an address shows**: the recruit link, the frozen dock's Invite, the text with
  a picture and the words drawn into it all read it. It holds the name clips' `GetShownNames` answers, so a name a clip
  could not show (not judged yet, judged hidden, or the player turned clips off) is left out.
- **The link switches whoever opens it to its flag** before the first render, over the one in storage. A flag opened
  since the build is chosen only if the list of flags says it is open. The parameter is then taken out of the address
  bar: left there, a reload would undo a flag switched since.
- **A phone gets its share sheet, a desktop a copy.** The sheet takes the link and the sentence apart, so no target
  shows the link twice. A refused clipboard falls back to copying a selection: an in-app browser, where a link from
  TikTok or Discord opens, often refuses the clipboard API.

## The picture

- **The camera is a button in Share, not on the globe**: it was one of six things over the globe on a phone, and is
  pressed rarely. It sits under the recruit card. A thin gold frame and a turquoise Share button draw attention to the
  link that brings a newcomer in.
- **The buttons under it never cut a label.** Side by side while both labels fit whole, each on its own full-width line
  when not (German, Russian at 360px); a label still too long wraps on two lines. A shrinking pair with "…" was tried.
- **Pressing it opens a preview, and the choice lives there**: the framing is the one thing a player cannot check after
  the fact. A capture that fails opens the preview too, saying so.
- **`preserveDrawingBuffer` stays off**: it would make the driver keep a second copy of the buffer on every frame of
  every session, for a button most players never press. So the capture reads the canvas in an `afterRender` hook, in
  the same tick as the `render()` that filled it; a read one tick later comes back blank. A hidden tab has no frames, so
  a capture waits until the tab is seen again.
- **The capture reads the canvas, not an offscreen target**, to keep the colours: three applies the output colour space
  only when it renders to the canvas.
- **The card is composed, never screenshotted**: the DOM over the globe makes a poor picture. The badge is drawn from the
  same numbers as the menu, in hundredths of the card's shortest edge, so it reads the same in portrait and landscape.
  **Its rank is the one the board shows**, in the order the player picked.
- **The link is drawn into the image**: a picture survives reposts, and an address typed from it counts as a recruit. It
  is drawn in the text face (Rubik), since the title face has no lowercase and a name in capitals reads as another name
  to whoever retypes it.
- **Anything beside a title is aligned on the capitals, not the box**: Luckiest Guy carries far more ascent than its
  capitals use (`titleFont.ts`; `CountryFlag` settles it in the DOM). A flex `margin-top` making this correction must be
  twice the rise, because centring applies to the margin box.
- **The card's size**: a small capture is lifted to a short edge of 720, and the long edge capped at 2400 so a share
  sheet still takes the file. The frame is cropped inside 9:16 to 16:9 first, centred, since the globe is centred.

## The delivery

- **Only what this browser can do is offered, and only what was asked happens.** A ladder that tried share, copy and
  save in turn posted text with no picture from a desktop share sheet, and called a refused copy "Saved!". So a refused
  copy reports a failure, never falls through to a download.
- **The share sheet is a phone's button only**: on a desktop, Chrome on macOS answers `canShare({files})` true for
  services that then drop the image (measured into Telegram). A sheet the player cancels delivers nothing.
- **The clipboard carries the picture alone**: handed `image/png` and `text/plain`, a chat window pastes the sentence.
  That is why the link is drawn into the image.
