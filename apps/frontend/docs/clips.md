# Clips

A clip is the game's real globe playing back a war, as a vertical video for TikTok and YouTube Shorts. `npm run clip`
makes one from a replay and a story (`npm run clip -- --help` lists every option; `--plan` renders nothing). The
backend's [clips job](../../backend/docs/clips-job.md) decides what to tell and posts it. **This app keeps only what
needs a browser**, and hands the rest over as data (`clips.v1` in the shared `proto/`, written as JSON).

## How it fits the job

- **The generator measures, the editor judges.** `--findings` writes what the replay holds, measured and not judged. A
  model in the backend's job writes the stories from it. `--story` renders one. **The page reads no rule**: a pick it
  cannot play is refused as it is read, and the job checked it against the findings first.
- **Every editorial choice is the model's**: the headline, the teasers, the line, the call and its flags, the anthem
  and the look. Until 2026-10-28 code chose them by branches on the story, and every rout outside the loser's home
  could be titled "GENERATIONAL DOWNFALL OF X". Only a day won and a call-up keep the page's own words, since no
  editor writes them.
- **The render runs on a GitHub runner with 4 cores and no GPU.** Chrome draws with SwiftShader at 1.9 to 3.1 s a frame,
  so a 22 s clip takes 21 to 34 minutes. More recorders do not help there, since each draws every frame. A loaded
  runner starts Chrome slowly: the page gets a minute, where 20 s failed a run.
- **The story reaches the render job through the environment, never inside the script**: it is the model's text.
- **A run's files are public.** The cast holds numbers and names, never an account id, and a clip can be watched in the
  artifacts before it is out.
- **A story's key says which story it is, never the headline** (`storyKeyOf`): the flag and the continent, and an angle
  (what it held, a saga, a day won, a call-up). Only a day won and its call-ups are kept out once told; the editor
  judges every other repeat.

## The record (`clipRecordOf`)

- **It records, and chooses nothing.** Every value is one `record()` already worked out, read once the clip is decided.
  The same replay and story give the same video, teasers and `Clip`, byte for byte.
- **`format` names the kind of video and the section that describes it**: `globe-replay` in `globe`, `carousel` in
  `carousel`. A new kind of video is a new format with a section of its own, beside `common`.
- **Every code is a word, every number a quantity in the unit its name says.** Additive only: a change that is not is a
  new message under a new name, since the job names the message it writes.
- **`storyEndedAt` is the newest moment the clip plays**: the post's `scheduledAt` minus it is how long the story took
  to reach the feed.
- **What it told is read back by the next runs** (`attacker`, `rival`, the place, the line, a war report's
  `narration`), so the editor knows what the viewers saw.
- **`generator` is the commit that made it**, so the editor's versions can be told apart. `variants` is `reserved`.

## The findings

- **A clip is news: only the last 12 hours are searched** (`newsSince`), even in a 72-hour replay. The busiest stretch
  of three days is rarely today's, and a day late, "Christmas Island is taking over the world" is about a flag already
  thrown out.
- **Every scale is searched**: the whole map, and each of the 12 most fought countries on its own ground, so Turkey's
  war is a front of its own beside the Middle East's.
- **Filling empty ground is not war**: the fronts, the score and the fighters count tiles taken from another flag.
- **Europe is held without Russia**: Russia is 71% of Natural Earth's Europe, so a flag holding Siberia would "hold
  Europe". Russia is a place of its own.
- **Sagas come from the hourly history, since 12 hours cannot see a war of days**: Czechia held China 5 days, and no
  clip showed it. A dip under half shorter than 3 hours does not end a reign; a shorter reign that ended is a raid, left
  out.
- **A tour counts only the landmasses whose painted flag switched to the flag**: a tour's camera stays far out, where
  that is all a viewer sees. "BRAZIL IS TAKING OVER THE WORLD" once spent half its length over France, where Brazil
  had taken tiles under other countries' big flags, and showed flashes and no Brazil.
- **A fighter's takes are matched by tile and stretch, never by time**: the cast's times are postgres's, the replay's
  the stream's.
- **The few numbers here say only what is big enough to count** (a country of 1,000 tiles is a place), never what is
  worth telling. Solidity (how much of a take is land, not letters written across a country) is told to the editor,
  never a reason to skip.
- **A carousel's lists rank by the number its photos show**. Fight-the-most ranks by tiles taken alone: a tile lost is
  no fight, and shows on the photo without ranking it.

## The page

- **A clip tells the board its replay ends on, alone**: its positions, borders and globe, and every count of tiles it
  judges by ([Sized by the board](board-scale.md)).
- **It is the game's own globe**, in `clip.html`, served by `npm run dev` and left out of the build.
- **The recorder owns the clock and the dice** (`virtualClock.ts`, a seeded `Math.random`), so a frame is drawn only
  when asked and every browser draws the same video. **No CSS animation or transition on the clip page**: they run on
  the real clock. An animation the globe brings is paused and set to the video's time each frame.
- **Several recorders take the screenshots in turn** (`--recorders`): the screenshot is nearly all of a frame's time,
  and each recorder plays every frame, so all hold the same map. Each holds the whole replay (1.8 GB for 72 hours).
- **The text stays where TikTok draws nothing** (`--safe-*` on `#clip` in `clip.css`, measured on a phone).
- **The counter counts where the headline says** (`inPlace`), not all the land near the front.
- **Each flag is drawn in its own shape**, one height for all, so a 2:1 flag never floats in a 3:2 frame.
- **Luckiest Guy draws Latin-1 only**: any other letter in a clip's words sets the whole clip in Rubik Black, never two
  fonts. A player's name is never cut: one too long for its row is set smaller.
- **A country is said as people say it** (`names.ts`: CLDR's English name, with its article), since the game's names
  are cut to fit its board ("N.Zealand").
- **The hashtags include Palestine and Israel**: the owner chose it, though a flag's tag can be a political feed.
- **The caption never repeats the headline**: the clip shows it already.

## The camera and the pace

- **A clip opens down in the tiles**, where the most change hands. A clip that opened on the map and dived in showed a
  second with nothing moving, while 70 to 90% of TikTok viewers left before the end.
- **Every clip ends pulled back out** over the front, and holds there 1 s before the call while the last tiles change.
- **It never sits still**: where the fighting crosses less than 0.4 screens a second, it breathes in and out every 3 s.
- **A bomb holds nothing still**: neither the camera nor the clock stops for it. Five bombs in a row once froze a clip.
- **Once the story is written, the front is found again from its own sides' fighting in its place** (`fightersOf`), so
  a war next door does not pull the camera off. A story whose sides fought nowhere in its place fails the render.
- **The look is the editor's** (`flags` or `dive`): `look.ts` only measures what the editor reads.
- **A tour flies from stop to stop, never out to the globe and back in**, which was brutal.
- **The clip is spent on what happens**: the clock jumps over every quiet stretch, and a clip is as long as its camera
  has somewhere to go, from 6 s up to 22 s. Only a war report runs longer.
- **A saga plays each change at the second it was made** (`seconds_into_step`), so an enclosure lands at once. Changes
  spread over their hour showed dots raining everywhere. Its clock is 40% calendar, so a week held reads as a week. It
  names nobody: the cast covers the replay's window, not the season.
- **A day won plays the winner's takes where it took the most**, never its losses and never two places at once. **A
  battle is never told as a day**, and **a battle fought in an arena is not told at all**: the replay is the world's map
  and holds none of it.
- **A call-up calls each country that can still win** (winning every day left and the Final Battle, the leader second
  each time, brings it level), in its own language when the clip has words for it. It never puts a country's name where
  a language would decline it. **It has no counter**: a country's tiles in the hours before say nothing of the season's
  points.

## The anthem

- **The anthem under a clip is the editor's pick**: YouTube Shorts cannot add a sound to an upload.
- **Only a public-domain, CC0 or CC BY recording is added without the owner's yes.** Nauru's is CC BY-SA, so a video
  synced to it is CC BY-SA too. **Never the Royal Australian Navy Band's**: Commons tags them public domain, but the
  band's catalogue is for non-profit use only.
- **The job puts the music credit in the TikTok caption and YouTube description.** For manual uploads copy `credit`
  from the clip's JSON or the MP4 comment. [Scott Buckley's *Aurora*](https://www.scottbuckley.com.au/library/aurora/)
  requires a credit in the YouTube description to avoid an automated claim.
- **An anthem starts on a highlight** (`highlight.ts`), never on its drum roll. After a new encode, run
  `npm run clip:highlights`; a test fails when a recording has none.

## A lab story

- **A hook is read alone first**: big words over the first 1.5 s, then the headline fades in as the hook fades out, so
  the two never cross. The control has no hook.
- **The experiment goes back in the `Clip` as it came**, for the post's record.

## A war report in phases

- **The recorder takes `--voice` and `--phases` together.** Each spoken line names a phase of a single front.
- **The voice is Kokoro** (`scripts/clip/voice/`, Apache 2.0, its phonemizer too), on the CPU, for nothing. One line at
  a time, since Kokoro truncates a long input. Each line's silent edges are cut and the lines joined by a short breath.
- **The voice is a package of its own**, with an `.npmrc` that skips onnxruntime's CUDA download, so none of it is in
  the game's dependencies. Its model (310 MB) is kept in the Actions cache, so no run waits on Hugging Face's limits.
- **The clip lasts as long as the voice**: 0.4 s, the voice, 0.4 s to read the last words, then the call. It passes
  22 s when the voice needs it, since cutting the voice cuts its last sentence. 30 s at most; a longer voice fails the
  render.
- **Every word said is on screen, in place of the headline**, in pieces of 6 words at most, cut at the punctuation
  first. The anthem plays at 16% under the voice.
- **The writer's title is the post's title**: the clip's one teaser, named `writer`.

- **A clip in phases plays its whole front**, since its phases are cut from the whole front (`phasesOf`), not from the
  story's sides.
- **Each phase plays while its lines are said**: the replay runs through the phase from its first word to its last,
  and holds on the breath between two.
- **An arrow is one curve per push of the phase's leader**, 3 at most, grown on the voice's clock, and kept only where
  the leader holds the ground under it. Tried and dropped on the owner's word: an arrow drawn through the takes' path as
  it grew (it turned, and read as a glitch); short straight legs in turn (not smooth); straight arrows side by side,
  grown with the replay's takes (useless, paused with the replay, and one joined two fronts across land the flag did not
  hold).
- **No effect on screen** (`ReplayBackend.plain`): a bomb's or an enclosure's tiles change hands as clicks do.

## A carousel

- **7 photos, not a clip**: the same page, globe and letters, still. The cover's hook, the ranks from the 5th to the
  1st, and the address on the last photo alone.
- **The numbers are the list's, never the editor's**: the editor writes the words and no number. The ranks are the
  list's first 5, in its order.
- **A rank is framed a little wider than its place, and never closer than where the painted flags give way to tiles**:
  the flag holding it reads, and its neighbours say where it is.
- **The slideshow is still rendered**: the publishing module asks every post for a video, though a carousel goes to
  TikTok alone.
