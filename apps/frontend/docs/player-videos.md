# Player videos

**A player makes an 8 s video of its flag's last 24 hours in its own browser, and posts it.** The video shows the
player's address, which brings a viewer into the game on that flag and keeps who recruited them (see
[Arrivals](arrivals.md)). Nothing counts a video made, shared or saved: only the arrivals by its address measure it.
There is no reward in the game but a repost (below, "Delivery").

## Who can make one, and when

- **Everyone who clicked today, guests too.** The browser keeps the day of its last accepted click
  (`clickplanet-video-clicked`).
- **Only where the browser encodes H.264** (`encoderConfig`, `src/video/job.ts`): no encoder, no tile.
- **Not during an arena battle**, whose map is not the world's. No read tells the page that a map is an arena's, so a
  battle that plays the knock-out is taken for one.
- **The 24 hours are read once the map is up and the page idle**, only for a player who can make one, never on a
  render. The browser keeps a current answer until the next half hour and the previous step for up to two minutes.
- **The offer waits for a usable history.** The server returns no frames while building its first safe answer or
  when its last answer is more than one step old.
  The page hides the offer without retrying. Opening the maker checks an older step again. If the server can no
  longer serve it, the page drops that copy and closes the maker quietly.
- **The red dots light at most once a day**, only when the flag gained or lost a tenth of a country in the 24 hours
  (`dotsAfter`). Only a tap on the tile puts them out.
- **The loss moment plays once a day per account** (a `videoLoss` [guide](guides.md) mark, keyed by the day).
- **The loss moment says what happened and what the button does**, never the video's headline: alone on the screen, the
  headline read as news nobody explained.

## The story

- **The country is the one where the flag gained or lost the most**, on the last era alone: the tiles of two boards do
  not compare. Under a hundredth of that country is a quiet day: then it is where the flag holds the most, weighed by
  its share, so 62% of Poland comes before 1% of Russia.
- **The headline is a fixed sentence**, never naming the country twice when it is the flag's own. A share is never
  rounded up, and never 0% for something.
- **The name on the video is the maker's alone, and only if clips' `GetShownNames` answers it**: a guest, or a player
  whose name is not shown, has none. No other player's name: the viewer knows none of them, and under the maker's name
  they read as its title.

## The address

- **`shareAddress` puts the username in the address only when `GetShownNames` answers that very name**, the one place
  that decides it (see [Sharing the globe](sharing.md)).
- **The video's address has a source of its own, `/v`**: `clickplanet.lol/v?f=pl&r=kutza`. So an arrival typed off a
  video is told apart from a pressed link (`/r`).
- **`useShownName` reads it again 30 s later** when the name is not shown yet: a new name is judged within seconds.

## The video

- **Drawn in a page of its own**, `/video`, in a hidden frame, so the game's globe and clock run on. It keeps no storage
  of the game's (`isolate.ts`), or its globe would paint the player's ghosts.
- **Each era of the 24 hours is drawn on its own board**, with a white flash and "NEW MAP" at the cut.
- **The frames are drawn one by one on the virtual clock**, never in real time, with the clips' camera (`cameraOf`).
- **The globe is drawn at a ratio of 1, with no antialiasing**, like the game's ([HD graphics](pixel-ratio.md)).
- **The look is the clips'**, kept out of the apps' buttons: never the bottom fifth, never the right edge. The end card
  is in Rubik, so the name keeps its case.
- **Encoded by WebCodecs** (H.264) and **muxed by Mediabunny** (MPL-2.0) into an MP4 with its index first.
- **The anthem's AAC packets are copied into the MP4 as they are**: no audio encoder, since iOS Safari's is broken. So
  the sound stops at 8 s. A missing or unreadable recording gives a silent video. **Recordings that require a credit
  also stay silent** because a player can save and post the file without a caption.

## Delivery

- **The player taps again after the video is made**, since `navigator.share` needs a tap.
- **"Tag @clickplanetlol on TikTok. We repost the best."**, above the video so a phone shows it. The operator reposts by
  hand with TikTok's Repost button. **Never download a player's video and upload it again**: TikTok takes it for
  unoriginal content and keeps it off the For You feed. Nothing reads the tags: no API lists a TikTok account's mentions
  for the posting tool. The line is not in the shared text, which goes to every app.

## Welcome line

A browser that came by an address with a name tells, once, "kutza called you to fight for Poland" on the news line
(`useWelcomeLine`). No shown name, no line. A `recruiterWelcome` [guide](guides.md) mark keeps that it was told.

## In fake mode

`VITE_FAKE_BACKEND=1 npm run dev` makes up 24 hours that end on the fake map. The tile shows once a click of today is
kept: click a tile, or set `clickplanet-video-clicked` to today.
