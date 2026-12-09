# Clips

**A clip is the real globe playing back a war, for TikTok, Shorts and Reels**: 1080×1920, 8.5 to 22s, a headline,
the map moving under it from the first frame, and the link at the end. A war report is a clip given a voice, its
subtitles in place of the headline (`--voice`, below). `npm run clip` makes one from a replay and a
story: **the generator measures, the editor judges** (2026-10-27). `--findings` writes what the replay holds, every
front, tour and place with its numbers and nothing decided; a model in the backend's job writes the stories from it;
`--story` renders one of them, and chooses the camera's path, the length and the music's start itself. Each comes with a
`.json` holding what to post with it, as data for the job that posts it (below), and a `.txt` with its teasers, one a
line, for a person. `--plan` prints what the clip would be and renders nothing, and `--preview 3` renders only the
first 3 seconds; every choice can be forced (`npm run clip -- --help`).

**Every 2 hours a workflow posts the best ones with no person and no laptop** (`.github/workflows/clips.yml`, at
17 past every even hour from 06:00 to 22:00 UTC, or by hand with `workflow_dispatch`), so a story reaches the feed 2 to 3 hours after it
happened rather than 10 to 20 under the two runs a day before (2026-10-24). Four jobs:

1. **fetch**: the backend's `clips fetch -hours 72 -race race.json -season season.json -cast cast.json -history history.json` over SSH, with
   the deploy's `VPS_*` secrets. The job runs no npm at all, so the key to the VPS is in no job that installs this app's
   dependencies. The replay, the gamemaster's turn (`season.json`) and the round it debriefs (`race.json`) go on as an
   artifact; all are public data, the cast's names and numbers too, never an account. A turn or a round that could not be fetched is no file, and the run goes on without
   a round to tell or a country to call up. So is a history (`history.json`, the map every hour since the season
   started): the run then tells no saga. 72 hours since 2026-11-20 (12 before): a carousel's fight-the-most counts 3
   days, and the clips' stories are still searched in the last 12 (`newsSince`).
2. **findings** and **choose**: `npm run clip -- --findings findings.json`, then, in a job of its own (it holds
   the Anthropic key and the VPS's, and runs no npm), the backend's `clips choose` reads it and prints the stories to
   render, up to 2, and no more than the platforms have left of their day, as the backend's publishing module counts
   it over SSH (3 posts in a trailing 24 hours on TikTok, the best of a run, and 12 on YouTube), each with its number in the run,
   `[{"pick":1,"story":{"front":3,…}}]`. **A day won goes first**, told once; **the
   model makes the rest** (the backend's [The clips job](../../backend/docs/clips-job.md), "The editor"): which fronts
   are stories, of what kind, between whom, where, and their headlines. The job checks each against the findings, and
   against the headlines of the last week, and skips one that does not hold with why. None, or a full day: the run ends
   there, green. **No rules choose any more.** Until 2026-10-26 hand-written rules decided what a front was a story of
   and what may be told, and the model only ranked what they let through: that evening they posted Brittany taking a
   corner of Australia while France and Turkey fought the biggest battle in weeks and France took all of India, both
   skipped because a flag was "told already" on that continent or "shown lately" as a bystander in other clips.
3. **render**: one job per story, side by side, `--pick <n> --story <its JSON> --recorders 1`; a carousel's pick
   renders its photos and their slideshow in seconds (below, "A carousel"), and a war report's pick is said first, then
   rendered with `--voice` (below, "A war report").
   The story goes through the environment, never into the script: it is the model's text. A runner has 4 cores and
   no GPU: Chrome draws with SwiftShader, **1.9 to 3.1s a frame, by the runner it lands on** (measured 2026-10-12: the
   same 12s clip in 11.5 minutes, then in 18.5; a 22s one would take 21 to 34), the same picture as with a GPU. More
   recorders do not help there: each one draws every frame. Chrome gets a minute to start: 20s failed the run of
   2026-10-26 18:40.
4. **schedule**: the backend's `clips schedule` hands each clip to the backend's publishing module over SSH, which
   posts it as one post on TikTok and YouTube Shorts, **5 minutes ahead at the soonest, an hour from any other post on
   each**; the video goes straight to the posting service's storage. Then it tells the backend who each post names, so
   the game tells them. There is no review: nobody cancels
   clips in the dashboard, so the 4 hours one cost were 4 hours of the story getting old. A clip can still be
   cancelled in the service's dashboard before its time, which stops it on both.

What chooses, when a clip goes out, the client of the service and the run's summary are Go, in the backend
(its [The clips job](../../backend/docs/clips-job.md)). **This app keeps only what needs the browser**, and hands the rest over as data,
`clips.v1` in the shared `proto/`, written as JSON:

- **`--findings <path>`** writes a `Findings` (`src/clip/findings.ts`, `findingsOf`): what the replay holds, measured
  and not judged, for the editor to make the stories from. One page load, no globe, a few seconds. With nothing it is
  `{}`, not an error.
  - **`day`**: the day of the season in progress, from the gamemaster's turn (`--season`, `timeline.today`), which a
    war report's voice says; none between two seasons or with no turn.
  - **`fronts`**: where tiles changed hands the most, the busiest first, 30 at most (`MOST_FRONTS`). Each is a
    stretch of time and everything within about 2,900 km of where most changed hands (`window.ts`, `front.ts`, below),
    on the whole map or on one country's ground alone (`scope`: each of the 12 countries whose ground changed hands
    the most, 400 tiles or more, as `--focus` does, so Turkey's war is a front of its own beside the Middle East's),
    with its numbers (`domain/clip/findings.ts`, `frontFactsOf`): the tiles changed and the ones taken from another
    flag (`captured`: filling empty ground is not war); its countries by tiles changed there, each with its continent,
    its size, who held the most of it when the front opened and when it ended (`holdersStart`, `holdersEnd`) and who
    took the most there (`takers`); its flags by tiles taken and lost, each with what it took, filled, lost, whom it
    took from, the solidity of what it took (below) and the tiles of the landmasses whose painted flag switched to it,
    by continent (`flippedByContinent`, as a tour's below, over the front's cut); the bombs, spreads and enclosures in
    sight; and the score it was ranked by. So a flag that held most of a country at the start and took more of it is
    kicking someone out, a flag that held much at the start and little at the end is thrown out, and two flags taking
    from each other are at war: **the editor reads that, no threshold does.**
  - **`tours`**: each flag taking land across the whole map, in its busiest stretch, with what it took on each
    continent and from whom, what the second flag across the world took in the same stretch, its solidity, and **the
    tiles of the landmasses whose painted flag switched to it, by continent** (`flippedByContinent`, from `flipsOf` and
    `flippedTo`; a landmass under 100 tiles, Belgium's size, does not count: it is a speck at a continent's framing): a
    tour's camera stays far out, where a landmass's painted flag switching is all a viewer sees. A flag far ahead of the
    next, switching landmasses on two continents or more, is taking over the world, which the camera tells as a tour
    (below); the job refuses a tour of a flag that switched none.
  - **`places`**: what the map is at the end: the flag holding the most of the world, of each continent and of each
    country of 1,000 tiles or more (49 of them), with its share, the next holders, how many tiles of the place
    changed hands to it or from it in the window, which is what its clip plays, and the tiles of the landmasses whose
    painted flag switched to it in the window, by continent (`flippedByContinent`); a place where nothing changed is
    left out, since there is nothing to play. **Europe is held without Russia**: Russia's ground is 71% of Natural
    Earth's Europe, so a flag holding Siberia would "hold Europe"; Russia is a place of its own. A share is of all the
    place's tiles, empty ones too.
  - **`sagas`**: each place over the whole season, from `--history` (`domain/clip/saga.ts`, `sagasOf`): the world, each
    continent and each country of 1,000 tiles or more, as a place is. Its reigns: each flag that held over half of it,
    oldest first, with when its conquest began (`pushedAt`, the last hour it held under a tenth before), when it held
    over half (`since`) and when it fell (`until`, none while it holds), its peak, whom it took the place from and whom
    it fell to. Its contenders: each flag that held a tenth of it or more, from the first hour it did to when it fell
    under a tenth for the last time (none while it still holds a tenth), with its peak and its share at the end: a
    flag invading a place another rules is one before it holds half. **The 12 hours the rest is searched in cannot see
    a war of days**: Czechia held China 5 days and lost it in the battle hour of 2026-11-07, Brazil held South America
    for 9, Palau took Russia whole; China was in no clip in 9 days. A dip under half shorter than 3 hours does not end
    a reign, and a reign shorter than that which ended is a raid and left out. A place no flag held a tenth of has no
    saga, and a country that is its whole continent (Antarctica) is told as the continent.
  - **`paths`**: each flag that held over half of a place, and its tiles on each continent every 12 hours of the
    history and at its end (`pathsOf`). **A flag's story crosses places**: Brazil ruled South America from 2026-11-01,
    took Antarctica from the 5th and India in the battle of the 7th, from 9% of the world to 22%. The sagas tell it
    place by place; a path tells it whole, so the editor sees where a flag spread, was beaten and turned next.
  - **`seasonal`**: a day of the season won and each country called up after it (`round.ts`, `callup.ts`, below),
    told whole by this app, with the title, the key, the countries and the facts their clips would record
    (`StoryFacts`, `storyFactsOf`, the numbers `record()` works out, measured once by `measuredOf`).
  - **`names`**, how a clip says each code in the findings ("gb": "the UK"), **`continents`**, each with its own
    flag when it has one (Europe's) and its size in tiles, and **`anthems`**, the codes a clip has a recording for (below).
  - **`fighters`**, with a cast (`--cast`): the players who took the most, 3 at most (`topFightersOf`,
    `domain/clip/cast.ts`), each with its number in the cast, its name and the tiles it took from another flag. On each
    front's flag, its takes on the front's tiles in the front's stretch; on each tour, the flag's on the tour's tiles;
    on each place, the holder's of the place in the window. **`players`** beside them (since 2026-11-26,
    `playersOf`): how many players of the cast made those same takes, the 3 and every other, so the war report's
    writer can say "ten Turks against one Bulgarian". A guest is in no cast, so there may be more; a saga has neither. **A take is matched by its tile and the stretch, never by
    its time**: the cast's times are postgres's, the replay's the stream's.
  - **`lists`**, a carousel's (`domain/clip/lists.ts`, `listsOf`; the root's [The video lab](../../../docs/video-lab.md),
    "Photos, not a video"), each ranked, 5 entries at most: **`fightTheMost`**, the flags by the tiles they took from
    other flags since `foughtSince` (3 days before the window's end, or the replay's start), alone: a tile lost is no
    fight, so a flag that only lost is not ranked; each with the tiles it lost, the flag it fought the most tiles with,
    both ways, and on which country's ground it fought the most; **`farFromHome`**, each flag's land on another
    country's ground, from its middle to the nearest ground of its own country (its ground read at 2,000 tiles at
    most), to the nearest 100 km, its farthest holding of `readableFlipTiles` at least each, ranked by that distance,
    the number its photo shows; and
    **`biggestEmpires`**, the flags holding the most of the world, each with the country it holds the most of. All of
    the map at the window's end.
- **`--story <json>`** is the story to render, a `Pick` (`toldOf`): one front, tour, place, saga or seasonal story of
  the findings by its number, from 1, for a saga the time its clip starts (`since`), its `attacker` and its `rival`,
  and for a front what the editor made of it: its `kind` (`attack`, `invasion`,
  `comeback`, `kickout`, `rout`, `battle`), its `attacker`, its `rival` in a battle, whom it took from (`takenFrom`,
  the flag thrown out first), where it is told (`countries` of the front, or `continent`), the continent whose flags
  strike back together (`team`). A tour, a place and a seasonal story are the facts' own: the flag taking the world,
  the holder holding its share, the day won. **Every story but a seasonal one comes with the editor's words**: its
  `headline`, its `teasers`, its `line` (empty for none), its `call` and the flags it asks to fight for
  (`callFlags`), and the `anthem` under it (below); a front and a place also come with their `look`, `flags` or
  `dive` (below). **The page builds the `Story` from it and reads no rule**: a pick that names no front, a kind no
  front tells, no attacker, no place, no headline, no call, or no look for a front or a place, is refused as it is
  read, and the job checked it against the findings before the render. `--headline` overrides the story's. Its
  `fighters` are the players the editor names, by their number in the cast, each a top fighter of a side of the story
  in the findings; a number the cast does not have fails the render. A seasonal story names nobody.
  **A story written for the lab** (the root's [The video lab](../../../docs/video-lab.md)) names its `experiment`, and
  may have a `hook` and a `language` (empty is English): the page draws the hook (below), keeps the language in the
  record's `common.language`, and hands the experiment back in the `Clip`'s `experiment`, as it came, for the post's
  record. A pick of the control has none of the three, and plays as before the lab. **A carousel's pick** names a
  `list`, its cover in `hook` and its `ranks`, and is no clip (below, "A carousel").
- **`--season <path>`** is the gamemaster's turn, a `gamemaster.v1.GetTurnResponse` as `GetTurn` answers it, served
  to the page at `/__clip/season.json`. Its `debrief` is the moment scoring scored last, in the game's words: a day
  (`DayEnded`), a battle (`BattleEnded`, `ends_season` for the finale) or the season's end (`SeasonEnded`, told as
  its finale's round, numbered as its `finale_battle` so it keys as that battle does; 0 with none), with the round's id. Its timeline's battle to come that `ends_season` says when
  the finale starts (`finaleAtOf`). With none, that path answers 404, never the app's fallback page: no round is told
  and nobody is called up.
- **`--flag-list <path>`** is the list of flags, a `flags.v1.ListFlagsResponse` as `ListFlags` answers it, served at
  `/__clip/flags.json` the same way: the clip page serves the flags store with it before it reads the replay, so a flag
  sold since the build is named by its name and drawn from its picture, on the globe and in the overlay (see [The list of
  flags](flag-catalog.md)). With none, such a flag is blank and named by its code. The backend's clips job fetches it
  (`clips fetch -flag-list`) and hands it. Not `--flags`, the look that comes back out of the tiles halfway.
- **`--history <path>`** is the map every hour since the season started, a `planet.v1.GetMapHistoryResponse` as the
  backend's `GetMapHistory` answers it, served at `/__clip/history.json` the same way: the sagas are measured on it,
  and a saga is played from it. With none, no place has a saga.
- **`--race <path>`** is that round, a `scoring.v1.GetRoundResponse` as `ScoringService/GetRound` answers it by the
  debrief's id, served at `/__clip/race.json` the same way: its podium (`standings`), its end, and the season's
  scores after it (`after`). `src/clip/race.ts` (`dayOf`) makes a `Day` of the two, and none when either is missing
  or the round is not the one debriefed (`{}`, the job's file when nothing was debriefed). **A battle is never told
  as a day** (`Day.own`): it is numbered apart from the days, so its clip says "wins the battle" ("the final battle"
  for the finale) and calls to play, never "day 1" or "who wins day 2", and nobody is called up after it, since its
  podium scored its times. **A battle fought in an arena is not told at all** (`roundStoryOf`): the replay is the
  world's map and leaves out each stretch an arena's played (`asides`), so it holds none of the battle, and the 3 hours
  before its end would be the world's takes from before it (see the backend's [Arena
  battles](../../backend/docs/arenas.md#the-ledgers-readers)).
- **`--cast <path>`** is who took which tiles, a `clips.v1.Cast` the backend's `clips fetch` makes for the run,
  served at `/__clip/cast.json` the same way (`src/clip/cast.ts`, `castOf`): each player with a username who lets the
  clips show it, under a number of this cast alone (1 took the most), and only its takes from another flag. **No
  account id is in it**: a run's files are public. With none, nobody is named and every clip is as before.
- **A story's key says which story it is, the headline never does** (`storyKeyOf`, `domain/clip/story.ts`): the
  flag the clip is about and the continent it is told on, `{flag: "dz", continent: "Africa"}`. **Its angle says what
  the story tells of the flag there**: none for what it did, `holding` for what it holds, `saga` for its reign over
  days, `round` for a day it won,
  with the day (`round: "1.5"`, season and number; `"1.battle.2"` for a battle's round of its own), `callup` for a
  country called up after a day, with that day. The
  flag is the first of `sidesOf`: the loser of a rout, a continent's own flag when it strikes back together. The
  continent is the place's (Asia's parts as the headlines name them, `the world` for a tour), else its first
  country's. The job keeps it on each post, so the editor reads what was told, and a day is told once. **It keeps
  nothing else out**: the same key the next day is a new story when the facts say so, which the editor judges.
- **A story's countries are every country it shows** (`storyCountriesOf`): its place's, both sides and the flags it
  takes from, only the game's countries. The job counts them in what it posted: "VATICAN CITY VS PALAU" is Vatican's
  story and shows Palau. The `Clip`'s countries are the same list, with their hashtags.
- **`clip-<n>.json`** is a `Clip`: its number in the run (`--pick`), its title (the headline), its key, which the job
  keeps with the post, and **the words of its caption that need the story**: its teasers, its countries with their
  hashtags, its continent's hashtag, the credit of its music, and the players its end card names (`fighters`, each
  with the flag it fought for in the story, and `cast`, the cast's id, empty when it names nobody), which the job
  keeps so each player is told in the game. **The job writes the caption** from them (the
  backend's [The clips job](../../backend/docs/clips-job.md)): this app has the names, the job has the platform. The
  repo is public and so are a run's logs and artifacts: a clip can be watched there before it is out.
- **A `Clip` also says what the clip was** (`record`, a `ClipRecord`, written by `clipRecordOf` in
  `src/clip/clipRecord.ts`): the job keeps it with the post, never published, and the backend's publishing module sets
  it beside the post's numbers on TikTok and YouTube every day (its snapshot, in the server: the backend's
  [The posts' numbers](../../backend/docs/post-stats.md)), to learn what makes a clip do well. **It records, and chooses nothing**:
  every value is one `record()` already worked out, read once the clip is decided, and the same replay and the same
  story give the same video, teasers and `Clip` byte for byte. **It is shaped to outlive this kind of clip**, since
  the clips will be experimented on:
  - **`format` names the kind of video**, and the section that describes it: `globe-replay`, the game's globe, in
    `globe`. A clip made another way (another layout, a video made by AI) is a new format with a section of its own,
    beside `common`, what every format has.
  - **Every code is a word that says what it means**, never a number standing for one: `camera` is `front`,
    `tour` or `saga`, `look` `dive`, `flags` or `none` (a tour and a saga have none), `music` the anthem's country code or `none`,
    `storyKind` the story's kind, `language` `en` or a call-up's own (`voiceOf`). **A number is a quantity**, in the
    unit its name says: `durationSeconds`, `musicStartSeconds`, `spanMinutes` of the replay played, `tilesChanged`
    where the story is told (a bomb's cleared tiles too), `storyTilesChanged` (the fighting the camera follows),
    `placeTiles` (the place the headline names), `flagTilesStart` and `flagTilesEnd` (the counter, for the key's
    flag), `landmassesFlipped`, the effects in sight of the story as `--plan` counts its bombs (`bombs`, `spreads`,
    `enclosures`, from `ReplayBackend.effects`), `screensCrossed`, `tourStops`, `solidity`, and in `common` the
    `fighters` its end card names. One protojson leaves out is its zero.
  - **`storyEndedAt` is when the stretch it plays ends**, the newest moment of the story, as a time (the stretch's
    `until`, so the cutoff for a day or a call-up). The post's `scheduledAt` minus it is how long the story took to
    reach the feed, which is what running every 2 hours set out to cut.
  - **What it told, for the next runs**: the story's `attacker` and `rival`, where it is told (`placeCountries`, else
    `placeRegion`, a continent or "the world"), and in `common` the `line` under the headline. The job reads them back
    from each post of the season, so its editor knows what the viewers know and tells the next chapter.
  - **`generator` is the commit that made it**: `render.mjs` passes the workflow's `GITHUB_SHA`, else the checkout's
    `HEAD`, to the page as `commit`; `unknown` without either.
  - **`variants`, the arm of each experiment the clip was in, is `reserved`**: none runs since 2026-11-05, and the
    records of the clips made before keep theirs.
  - **Additive only**: a new value is a field at the end of its message. A change that is not is a new message
    under a new name, since the job names the message it writes (the backend's [The clips job](../../backend/docs/clips-job.md)).
- **A war report's record keeps what its voice said** (`narration`: its lines, Kokoro's voice, its pace and how long it
  spoke, from the `voices.json` `render.mjs` reads): the job reads the lines back from each post, the episodes its
  writer goes on from.
- **Each teaser has a name** (`Words.teaserNames`, beside `teasers`, in the same order): `editor` for the editor's,
  `writer` for a war report's title, its one teaser (below, "A war report"),
  and for this app's own the name of its wording, the same for every flag and every language, `takes-the-day` for a
  day won, `can-anyone-stop` for a call-up's leader in any of its languages. The `Clip` carries them (`teaserNames`),
  so the job can say which wording a post opens with and the posts can be compared by it.

- **The replay is the backend's** (`planet.v1.AdminService/GetReplay`, see the backend's [GetReplay](../../backend/docs/admin.md#getreplay)): the map as it
  was at the start, and every act after it as the live stream sent it. The backend's job asks for the last
  72 hours over SSH (`cd ../backend && go run ./cmd/clips fetch -out ../frontend/replay.json`, with `-ssh` or
  `CLICKPLANET_SSH`: it needs no browser, so it is Go); `npm run clip:record` follows the public stream for a few
  minutes instead, to try the generator without the operator tool.
- **A clip tells the board its replay ends on** (`GetReplay`'s last era, `replayErasOf`): its positions, borders and
  globe, and every count of tiles it judges by, sized on that board (see [Sized by the board](board-scale.md)): a
  landmass too small to flip (20 tiles on `earth-1`), a flip read from far (100), a country fought over (400), a big
  country (1,000), the dive's zoom. **Over a switch of the world's board it tells the board after it alone, from the
  switch on, as after a reset** (docs/boards.md): `GetReplay` starts its window at the switch, on the map it carried
  over (2026-11-18, PR 6), so a replay holds one era and `ReplayBackend.of` plays it as any other. The sagas and paths
  are measured on the history's last era (`lastEraOf`), when it ends on the replay's board.
- **It is the game's own globe**, so a clip shows exactly what a player sees: `clip.html` is a page of its own,
  served by `npm run dev` and **left out of the build** (it is not in `rollupOptions.input`). `src/clip/main.ts`
  builds the globe with `createGlobe` over `backends/replayBackend.ts`, which plays the replay through the same
  decoders as `PlanetBackend` (`updateOf`, `bombOf`, `spreadOf`, `enclosureOf`): tile updates in batches, and a
  bomb, a spread or an enclosure as an effect. It numbers each step from its opening and counts what each flag
  holds from the borders' landmasses, as the server does (see [The counts are the server's](counts.md)), and the
  clip waits for `Globe.tilesRead` before its first frame. `ReplayBackend.cut` opens on the map at a later time.
- **The page measures, then records** (`window.clip`, `src/clip/main.ts`): `findings` is what the replay holds,
  known before any globe is built, and `record()` builds the globe for the story `--story` names and answers what
  the recorder needs. A story that names nothing in the findings fails `record()`, never `findings`.
- **The recorder owns the clock.** `src/clip/virtualClock.ts` replaces `performance.now` and
  `requestAnimationFrame`, so a frame is drawn only when `window.clip.frame(i)` asks, and a bomb takes its second
  of video however long a frame takes to capture. **No CSS animation or transition on the page**: they run on the
  real clock. The overlay is set from JS each frame, and an animation the globe brings with it (the bomb pointer's
  pulse) is paused and set to the video's time at every frame. **It owns the dice too**: `main.ts` seeds
  `Math.random`, so a bomb's debris and its shake are the same in every browser that plays the clip.
- **The camera is the clip's** (`GlobeOptions.director`): with one, `createGlobe` turns OrbitControls off and
  aims the camera at the shot it is given every frame. The game passes none.
- **The counter counts where the headline says**: the tiles each side holds in the story's place (`inPlace`), a
  country, two, a continent or the world. Not in all that is near its front: "CYPRUS IS KICKING POLAND OUT OF
  PAKISTAN" showed Poland still holding 675 tiles, its land in India and Iran, when it held 7 in Pakistan.
- **The text stays where TikTok draws nothing** (`--safe-*` on `#clip` in `clip.css`, measured on a phone): a tall
  phone crops the sides, the tabs cover the top, the buttons run down the right from the middle, and the name and
  the caption cover the bottom. The counter sits left of the buttons, and the call to act in the top half, darkening only that half: the map
  pulled back out stays in sight under it. The call
  shows the flags the editor names it with (`callFlags`): a country's, or a continent's own flag (Europe's alone,
  `static/countries/svg/eu.svg`, from the same set as the others). **Each flag is drawn in its own shape, the frame
  round the flag itself**: one height for all, 120px, and each as wide as its flag, the UK 240px and Colombia 180px
  (`.clip-ending-flag`). Until 2026-11-20 each had a width of 180px alone, the row stretched every one to the tallest's
  height, and a 2:1 flag floated in a 3:2 frame. A row wider than the card is drawn lower, every flag at the same height
  (`fit`, once the pictures are in): two Union Jacks at 105px. Nepal's pennant gets a rectangle round it.
- **The bench's voice** (`scripts/clip/voice/`, the root's [The video lab](../../../docs/video-lab.md), "The war report's
  bench"): `node voice.mjs <bench.json> <out> [am_adam,af_heart] [speed]` says each script of a bench round in each
  voice, **Kokoro** (`kokoro-js`, Apache 2.0, its phonemizer too) on the CPU, one line at a time since Kokoro truncates a
  long input, at 1.15 times Kokoro's pace by default (the owner's pick on 2026-11-23, from 1.1 to 1.25: 1 was too slow,
  1.5 too fast). Kokoro leaves silence at both ends of a line, 1.25 s between two sentences with the old 0.3 s breath:
  each line's silent edges are cut (`trimmed`, a margin of 40 ms kept) and the lines joined with a breath of 0.25 s,
  0.33 s in all. It writes `<id>-<voice>.wav` and a `voices.json` with when each line is said (`lines`: its `text`,
  `from` and `to` in seconds), which subtitles are timed from; the workflow turns each into an MP3. Adam (`am_adam`) is the default, the owner's pick by ear. **A package of its own**, with its lock and an
  `.npmrc` that skips onnxruntime's CUDA download, so none of it is in the game's dependencies. Its model comes from
  Hugging Face on the first call, which the runner reaches: 310 MB in `node_modules/@huggingface/transformers/.cache`,
  which the clips' render job keeps in the Actions cache (below, "A war report").
- **A war report is a clip given a voice** (`--voice <wav>`, built 2026-11-23; the root's [The video
  lab](../../../docs/video-lab.md), "The formats"): any story, played as its clip is, with the voice over the globe and
  every word it says on screen. `render.mjs` reads the voice's lines and their times from the `voices.json` that
  `voice.mjs` wrote beside the WAV, and hands them to the page (`voice`).
  - **The voice starts 0.4 s in** (`VOICE_AT_SECONDS`, `domain/clip/voice.ts`), over the anthem, which plays at 16% of
    its volume under it (`MUSIC_UNDER_VOICE`, ffmpeg's `amix`). With `--silent`, the voice alone.
  - **The clip lasts as long as the voice** (`voicedTimelineOf`): 0.4 s, the voice, 0.4 s more to read its last
    words, then the call's 2.5 s (4 s after a day's podium), so the call never crosses the last words: the first
    render, with the 0.4 s inside the call, faded "AND INDIA COULD BE TURKEY'S" into "FIGHT BACK". `--seconds` goes with
    no voice. **It passes 22 s when the voice needs it**: the writer's 45 to 65 words at 1.15 take 15.4 to 19.3 s (the
    ten scripts of 2026-11-23), so the clips run 18.7 to 22.6 s, two of the ten past 22, and cutting the voice would
    cut its last sentence, the question it ends on. 30 s at most, the design's ceiling, inside the render job's 60
    minutes; a longer voice fails the render.
  - **The subtitles** (`subtitlesOf`): each line is cut at its commas, semicolons and colons, then evenly into pieces
    of 6 words at most ("Okay," / "so it's day twenty three," / "and Bulgaria rules India."), each timed by its share
    of the line's characters between the line's `from` and `to`. A piece shows until the next one starts, over the
    breath between two lines too, and the last until its line ends and 0.4 s more. The page shows the piece of each
    frame on the recorder's clock, so every frame is exact.
  - **Layout A, the owner's pick of 2026-11-23**: no headline, no line under it and no hook; the subtitles where the
    headline was (`.clip-subtitle`), in capitals, Luckiest Guy, white on `--text-outline-l`, 36px on the 540-wide page,
    centred, two lines at most (`text-wrap: balance`; a piece that would take a third is set smaller by `fit`), the
    spaces widened to 0.22em, since Luckiest Guy's read as none. The headline stays the `Clip`'s title and the
    `.txt`'s. The date, the counters, the address and the call stay as they are.
  - **In the clips' runs** (2026-11-25, the lab's experiment `war-report`): the backend's `choose` hands a war report's
    pick with its script (`Pick.script`: the writer's title and its lines; the backend's [The clips
    job](../../backend/docs/clips-job.md), "The war report"). The render job then installs the voice's package,
    restores Kokoro's model from the Actions cache (keyed on `voice.mjs` and its lock; a miss downloads it from Hugging
    Face once and saves it, so no run waits on Hugging Face's limits for anonymous downloads), has `jq` write the lines
    as a bench file of one entry, `clip-<n>`, from the environment, never the shell, says it with `voice.mjs` into
    `voice/`, and renders with `--voice voice/clip-<n>-am_adam.wav`. A pick with no script skips all of it.
  - **The post's title is the writer's**: the pick's title is the clip's one teaser, named `writer`, kept even when it
    says the headline, since the voice is drawn where the headline was; the caption opens on it and YouTube's title is
    it with the brand. The headline stays the `Clip`'s title and the `.txt`'s.
  - **Measured on 2026-11-25** on round 2's findings (saga 5, Palau in Russia, a script of 58 words): the voice 17.5 s
    in 5 s on a laptop's CPU, the clip 20.8 s, 16 subtitles.
- **A war report in phases** (`--phases 1,1,2,3`, built 2026-12-01 for round 5 of the bench, posted since 2026-12-02
  as the experiment `war-report-phased`; the root's [The video lab](../../../docs/video-lab.md), "The formats"): a
  front's story, its phases each played while the lines that tell them are said. `--plan` lists a front's phases
  (`phasesOf`, `domain/clip/phases.ts`: when, the flag that took the most, from whom, on whose ground), and `--phases`
  names the phase each line of the voice tells, from 1, in order. **The findings carry each front's phases**
  (`Front.phases`, `frontFound`), cut from the whole front, for the clips job's writer; so **a clip in phases plays its
  whole front** (`reviewOf`), not the story's sides and place alone as another clip of a front does, and its phases
  are the ones the writer told. The render job passes `--phases` from the pick's `script.phases`.
  - **The clock** (`spokenOf`, `inPhaseAt`, `domain/clip/phased.ts`): a phase runs from the first word of its first
    line to the last word of its last, its replay paced by its own changes as any clip's (`paceOf`); before the first
    word the replay waits at the first phase's start, and on the breath between two it holds the phase just told.
  - **The camera** (`phasedCameraOf`): each phase framed on the tiles its leader took, at the clip's dive at most and the
    whole front's overview at least, closing in by 15% while it is said; a flight of 0.8 s centred on the breath to
    the next; the whole front's overview over the 1.2 s after the last word.
  - **The arrows** (`arrowsAt`, `src/clip/arrows.ts`; redesigned 2026-12-02 on the owner's notes on round 5): one
    arrow for each push of the phase's leader (`thrusts`, `phasesOf`), 3 at most, each at least 15% of what it took. A
    push is a run of takes that touch: each within 2.5 times the takes' spacing (the median distance from a take to its
    nearest) of the next, so two fronts on either side of a land never join across it. Its arrow is one curve
    (`curveThrough`): a quadratic from the heart of its first fifth of takes in time to the heart of its last, bent
    toward the hearts between by least squares, at most 35% of its chord off it: it can bend, never turn a corner. A
    push whose ends are closer than 35% of its spread (it took all over at once) comes from the leader's land nearest
    to it, outside 80% of what it took. An arrow is kept only when every point of it is within 3 spacings of a tile
    the leader holds at the phase's end: none crosses ground it does not hold. It grows on the voice's clock, not the
    replay's: from 20% of its length, a small whole arrow fading in over 0.3 s from the phase's first word, easing out
    to its whole length over 75% of the phase's words, then holding; at least 22% of the screen's width, its tail
    drawn back along its first stretch; arcing a little off the globe. Its look is a campaign map's: a band that widens
    from its tail (1.2% of the screen's width) to the head's neck (2.6%), a broad head (6% wide, 5.5% long), all
    smaller on an arrow too short to hold them, filled in its flag's colour at 92% with a dark edge. The colour
    (`arrowColoursOf`, `@clickplanet/globe/domain/flagColors.ts`): the one that covers most of the flag's picture, white, grey and
    black only when it has no other, a second flag of the story taking its next colour when its first is the hue of
    one before it, softened (saturation × 0.8, lightness held between 45% and 62%). All faded out 0.3 s after the
    phase's last word; an SVG over the globe and under the words, projected from the shot each frame (`onScreen`).
    `--plan` lists each phase's pushes, from where by where to where.
    Tried and dropped the same day, each on the owner's word: one arrow drawn through the takes' path as it grew (it
    turned, and read as a glitch); short straight legs in turn (not smooth); straight arrows side by side across a
    wide front, grown with the replay's takes ("parallel is useless", pauses with the replay, a triangle at birth, and
    one joined two fronts across a land the flag did not hold).
  - **No effect on screen** (`ReplayBackend.plain`): a bomb's crater and an enclosure's tiles change hands as clicks,
    a spread shows only its tiles.
- **A lab story's hook is read alone first** (`.clip-hook`, `HOOK_SECONDS`): big gold words over the first 1.5 s,
  "WHY IS HUNGARY IN INDONESIA?", below where the headline then fades in over half a second as the hook fades out, so
  the two never cross. The map plays under it from the first frame, and the counter shows. A hook in letters Luckiest
  Guy cannot draw sets the clip in Rubik Black, as a headline's do. A clip with no hook shows its headline from the
  first frame.
- **The end card names the top fighters** the pick names: "TOP FIGHTERS" under the call, then each side's players
  (`sidesOf`), two sides and 3 a side at most, a row each with the side's flag, the name and the tiles it took in what
  the clip plays, counted again from the cast on the story's tiles in the stretch the clip is cut to
  (`namedSidesOf`). Each is under the side it took the most for; one who took nothing for a side there is left out.
  `--plan` prints them. It fades in once the counter has faded out, half a second into the call, and covers where the
  counter was, left of the buttons, in small outlined words and no panel, so the map shows through. **A name is the player's, in any script**: one Luckiest Guy cannot draw sets the
  clip in Rubik Black, as a call-up's words do, and one too long for its row is set smaller (`fit`), never cut.

**A player's own video borrows this look and this camera** (`src/clip/names.ts` for how a country is said, the
virtual clock, `cameraOf`), drawn on a canvas in the player's browser: see [Player videos](player-videos.md).

**`src/domain/clip/` measures and plays; it judges nothing**, pure and under test:

- **`window.ts` finds the candidates**: for each length from 1 to 24 hours, the busiest stretch of a few places
  far apart, counting the tiles taken from another flag in each 10° cell and the eight around it. Filling empty
  ground is not war. **A clip is news**: with no window asked for, only the last 12 hours of the replay are searched
  (`newsSince`), since the busiest stretch of three days is rarely today's and would hide today's from the search;
  posted a day late, "Christmas Island is taking over the world" is about a flag already thrown out. A window asked
  for (`--since`, `--until`) is split into its places the same way, so a war next door is a story of its own. **Every
  scale is searched**: the whole map, and each of the 12 countries whose ground changed hands the most (400 tiles or
  more), on its own ground alone, as `--focus` does: on 2026-10-26 the 12-hour front of Western Europe reached Ankara,
  and Turkey's own front is how its war is seen whole.
- **`front.ts` finds the front** of a candidate: the point where most tiles changed hands, and every change within
  about 2,900 km of it, so a war in France brings in England, Spain and Germany. Two fronts within about 1,900 km on
  one scale are one, whatever window found them, the busiest kept (`sameFront`): Paris and Amsterdam, not Paris and
  Ankara. **Once the story is written, the front is found again
  from its own sides' fighting where it is told** (`fightersOf`, `inPlace`): the attacker's, both sides' of a battle,
  the loser's land going for a rout, every flag of the continent's for a team, in the country or the continent the
  story names; so a war next door (Israel in Turkey) does not pull the camera off Belgium's, and Germany and Romania
  trading Germany is told on Germany beside the war across Europe it is part of. A story whose sides fought nowhere in
  its place fails the render, and the job's log says so.
- **`findings.ts` measures a front, a tour and a place** (`frontFactsOf`, `tourFactsOf`, `placesOf`, above): who
  held what, who took what from whom, where. It holds the few numbers that say what is big enough to count (a country
  of 1,000 tiles is a place; the top 6 countries and flags of a front, the top 3 holders of a country) and none that
  says what is worth telling.
- **`story.ts` is what a clip tells, as the editor wrote it** (`Story`): its kind, its attacker, its rival, whom it
  took from, its place, and the continent striking back together (`team`). `sidesOf` is who the clip is between,
  `storyKeyOf` which story it is, `storyCountriesOf` what it shows, `fightersOf` whose fighting the camera follows.
  `src/clip/overlay.ts` draws its words (`wordsOf`): the editor's, every one, and its own only for a day won and a
  call-up, which no editor writes. A story the editor tells with no words is no clip.
- **A country is said as people say it** (`src/clip/names.ts`). The game's names are cut to fit its board ("Christmas", "N.Zealand", "Czech
  Rep."), so a clip says the English name they were cut from, from the CLDR data the browser carries
  (`Intl.DisplayNames`): "CHRISTMAS ISLAND IS TAKING OVER THE WORLD". A name the game chose over CLDR's stays: "Turkey",
  "Ivory Coast", "UAE", "DR Congo", and its own flags'.
- **Names are said with their article** where English wants one: "the UK", "the Netherlands", "the Dominican
  Republic". Tags keep them bare.
- **Every editorial choice is the model's, never a rule here** (2026-10-28): the headline, the teasers, the line
  under the headline, the call at the end with its flags, the anthem, and the look. Until then each kind of story had its words
  and its anthem in code, chosen by branches on the story (its kind, whether the loser was at home, whether two flags
  fought): every rout outside the loser's home could be "GENERATIONAL DOWNFALL OF X", so a YouTube Short of China
  losing Finland was titled "GENERATIONAL DOWNFALL OF CHINA". The editor's instructions say what each was for. Only a
  day won ("FRANCE WINS DAY 5", "FRANCE TAKES DAY 5", "WHO WINS DAY 6?") and a call-up keep words of their own, since
  no editor writes them. **The caption never repeats the headline**: the clip already shows it, so a teaser that says
  it is left out.
- **The hashtags are every flag of the story and the countries of its place** (`hashtagsOf`), bare
  (`#christmasisland`, `#uk`), and the place's continent. Palestine and Israel included: the user chose it on
  2026-10-14, though a flag's tag can be a political feed. A continent's own flag is not a country and has none.
- **The anthem under the clip is the editor's** (the pick's `anthem`), since YouTube Shorts cannot add a sound to an
  upload; a day won and a call-up play their flag's. A clip with none plays none. They are the game's own anthems (see [The
  leader's anthem](sound.md#the-leaders-anthem)), US Navy Band recordings in the public domain, and more the game does
  not play, vendored by `npm run clip:anthems` into `scripts/clip/anthems/` from Wikimedia Commons: the Anthem of
  Europe (Navy Band too), and the anthems of countries the Navy Band never recorded (Palestine, Andorra, Bhutan,
  Grenada, Nauru, Niger, Samoa, San Marino, Taiwan, Tonga, Zambia). A recording under a
  licence carries its credit, and the caption of every clip it plays under ends with it. Nauru's is CC BY-SA, which
  makes a video synced to it share alike, so its credit says the video is CC BY-SA too. Only a public-domain, CC0 or
  CC BY recording is added without the user's yes. Never the Royal Australian Navy Band's, which Commons tags public
  domain: the band's catalogue is for non-profit use only. Commons has no clean recording of the Solomon Islands', and
  only CC BY-SA ones of Burundi's, Tuvalu's and Zimbabwe's. It fades out over the
  last 1.2s. `--silent` leaves it out, and its credit with it, for TikTok and Instagram, where a sound is added
  when posting.
- **An anthem starts on a highlight**, never on its first second: the UK's opens on 11s of drum roll, Algeria's on 7s
  of drums. `highlight.ts` hears a drum roll from a tune (a noisy spectrum, against the band's notes) and ranks the
  notes struck with the band playing on, loudest first, a phrase after a pause counting as louder.
  `npm run clip:highlights` writes what it finds for every recording into `src/clip/anthemHighlightsAsset.ts`,
  keyed by the content-addressed file, and both anthem scripts run it, since a new encode is a new file; a test
  fails when one is missing. A clip starts on the best highlight that leaves the anthem playing to its end, else
  early enough that it does.
- **A saga's clip plays its place over days** (`sagaReviewOf`): from the time the pick names to the end of the
  history, its counters the share of the place the attacker and the rival hold (with no rival, the flag holding the
  most of it after the attacker at the start is the one it is told against), and **the day it is at
  as big as the counters** ("SAT 7 NOV"), since the days going by are the story. The history is played as a replay
  (`ReplayBackend.ofHistory`): **each change at the second it was made**, its last of the hour (the history's
  `seconds_into_step`), so an enclosure's tiles land together and clicks land one by one, as they did. Until
  2026-11-10 each hour's changes were spread over the hour in an order of their own: Germany took China with 107
  enclosures in 15 minutes of the battle of 2026-11-07, up to 3,294 tiles at once, and the clip showed dots raining
  over Czechia's flag everywhere at once. **Its camera stays out over the place**
  (`sagaCameraOf`), where the painted flags switching is what a viewer sees, closing in a little over the clip:
  framed on a country's landmasses of a quarter of its biggest one or more, so French Guiana does not pull it off
  France, or on the whole continent. **Its clock is part calendar** (`blendedPaceOf`): 40% of the play goes evenly
  over the days, so a week held reads as a week going by, and the rest over the tiles that changed, so the battle
  that rewrote the map takes its seconds. Each change is reached over the 5 minutes before it, so the clock runs into
  an enclosure of a thousand tiles and lands it, and never stands still on it. It plays 11s and its call; it names nobody, since the cast holds 12 hours only.
- **A holding's clip plays its flag's fighting for the place**, all over it, with the counter as the flag's share
  of it (`holdingStoryOf`, `inHolding`), and opens on all it holds there.
- **`round.ts` tells a day of the season** from the turn and its round (`--season`, `--race`): **"FRANCE WINS DAY 5"**, or **"FRANCE WINS THE
  FINAL BATTLE"**, with where it leaves the winner in the season ("Leads the season with 86 points"). Only the run
  whose window holds the cutoff finds it, and the job tells it once, by its key. It plays the 3 hours before
  the cutoff, the winner's takes where it took the most (`frontOf`; anyone's when it took none), counts its tiles
  (the podium's points say who won: a day is won by the ground held and the ground gained before its cutoff), and ends pulled back over all
  the winner holds, then on the podium, the places that scored with their points, then "WHO WINS DAY 6?". The ending
  lasts 4s instead of 2.5, to read it. **Never its losses, never two places at once**: until 2026-11-09 it played every
  change to or from the flag, all over the world, and "IRELAND LEADS THE SEASON BY 53 POINTS" opened on Sweden taking
  Irish land, then flew back and forth over the Atlantic between Europe and the USA, 5 seconds of open sea.
- **`callup.ts` calls up each country that can still win the season** (`--race` and `--season`), after the day the
  gamemaster debriefed last, told by the same run as the day: a country contends when winning every day left and the Final
  Battle, the leader second each time, brings it level. By pure points, 25 countries could still win on day 15, the
  UK 288 points behind; with this rule two did. A leader nobody can catch is no call-up. **It speaks the country's
  language** (`src/clip/callUp.ts`): CLDR's likely language for the country (`Intl.Locale.maximize`), when the clip
  has words for it (English, French, Spanish, Portuguese, Italian, German, Dutch, Polish, Romanian, Turkish,
  Hungarian), else English. The words never put a country's name where a language would decline it ("POLSKA: 14
  PUNKTÓW STRATY", not "behind Algeria" in Polish), names come from CLDR in that language, numbers and plurals from
  `Intl`. The Final Battle's time is the one most of the country's zones read, with the zone named when they
  disagree ("18:00 BRT"). It plays as a day does, and ends on the leader's row and the country's, "YOUR COUNTRY
  NEEDS YOU" in its language, and the Final Battle's time. **It has no counter**: it tells the season's points, which
  its end shows, and a country's tiles in the few hours before say nothing of them. Ireland, leading by 53, lost 3,600
  tiles in the hours before day 8's cutoff, and the counter fell in red under "IRELAND LEADS THE SEASON". **Luckiest Guy draws Latin-1 only**: a clip with any
  other letter ("Ł", "Ț", "İ") is set in Rubik Black, never in two fonts.
- **`score.ts` ranks the fronts**: the tiles taken from another flag, over the square root of the hours, times the
  countries they were taken in (up to 4). A short war over several countries beats a long filling of one. It orders
  the findings and caps them; the editor reads it as one number among the others.
- **`solidity.ts` measures graffiti.** For each tile the attacker took and holds at the end, the share of its 6
  neighbours it holds too: about 1 for land taken, 0.56 for names written across Canada. It is a fact of each
  flag of a front, which the editor is told plays badly; nothing is skipped for it.
- **A flag taking land across the world is on a tour of it** (`tour.ts`, for a `tour` of the findings): told over
  the whole globe as **"PORTUGAL IS TAKING OVER THE WORLD"**, its call "Fight back", with no flag. **A stop is framed
  on the landmasses whose painted flag switched to the flag** (`flippedTo`), and only what it took on them counts as a
  visit, since that is all the tour's zoom shows: on 2026-10-27 "BRAZIL IS TAKING OVER THE WORLD" spent half its length
  over France, where Brazil had taken 223 tiles under other countries' big flags, while the pieces it had switched were
  Peru and Guyana, and a player saw flashes and no Brazil. A tour with no such landmass fails the render. Among the
  visits, each continent (Asia's parts) with 5% of them is a stop, four at most, in the order it got there (a fifth of
  it taken).
  Each stop is framed where it took the most there (Angola, not all of Africa from Guinea-Bissau to Mozambique, which
  only the whole globe frames). The camera opens at the first stop, twice as close as that framing but never past
  where the painted flags start to blend into the tiles (`flagsZoomOf`): the flags changing hands are what a tour
  shows, and they change from the first second. At each stop it follows the flag's fighting there as it happens, as a
  clip follows its front, then flies to the next, rising a little over a long way (1.6 times out at most), never out
  to the globe and back in, which was brutal. It pulls back out to the globe over all of them at the end; 1.2s a
  flight and 2.6s a stop. Up close, a big country's painted flag is blurred: the flag atlas is the game's. The counter
  counts the flag across the world.
- **The editor picks when the camera comes back out of the tiles** (the pick's `look`): **flags** comes back out
  halfway, so the painted flags change on screen, for a steamroll; **dive** comes back out at the end, for a fight
  seen tile by tile. `--flags` and `--dive` override it. A day won and a call-up, which no editor tells, dive; a tour
  has no look. **`look.ts` only measures what the editor reads**: from far, a landmass's painted flag only changes
  when its biggest holder does (`flipsOf`, over the borders blob, read 8 times along the changes, so a landmass taken
  and taken back counts too), and `flippedTo` keeps the ones that switched to a flag, big enough to read. Until
  2026-10-28 `lookOf` chose it: **flags** for a front too wide to frame closer than zoom 3 where 2 landmasses or
  more, 2,000 tiles in all, changed their biggest holder. A rule on two numbers met fronts it was not written for, and
  the zoom was a judgment too: the overview is never closer than a continent, so any front can pull back to it.
- **`camera.ts` opens down in the tiles**: the first frame is where the most tiles change hands, past the zoom the
  painted flags are gone at (`tilesZoomOf`), so the fight is seen tile by tile from the first second. Until
  2026-10-28 a clip opened on the map with its painted flags, held 0.3s and dived in 0.7s: a second with nothing
  moving up close, while 70 to 90% of TikTok viewers left before the end. It follows the densest fighting, and comes
  back out as the look says to the overview: the middle of the front's changes, zoomed until 95% of them fit but
  never closer than a continent (`overviewOf`), the map with its painted flags. **Every clip ends pulled back out**,
  and holds there 1s before the call to act while the last tiles change hands: close-ups are for the middle, and
  the end shows the rest of the map as it is now. **It never sits still**: where the
  fighting crosses less than 0.4 screens a second, it breathes, out to where the painted flags show and back into
  the tiles every 3s. **A bomb holds nothing still**: neither the camera nor the replay's clock stops for it, as five
  bombs in a row on Portugal froze a clip of Portugal taking Europe. It goes off while the map goes on changing, and
  the camera goes there only as the tiles it clears pull it, like any others. `--plan` counts the bombs on the front
  (`inSightOf`): not one in Alaska for a story told on the USA while the fighting is in Florida. The globe is
  always drawn with the painted flags on, so the zoom alone hands them over to the tiles, as in the game.
- **`pace.ts` spends the clip on what happens and nothing else**: the replay's clock jumps over every quiet
  stretch, so the map moves from the first frame to the last. **A clip is as long as its camera has somewhere to
  go**: 6s for a fight in one place, however many hours it lasted (room for the close-ups and the pull back out), and 1.2s more for every screen the fighting
  crosses up close (`screensOf`, on the camera's smoothed path), up to 15s. A bomb adds nothing. The last 2.5s are the call to act, and nothing runs past 22s but
  a war report, which lasts as long as its voice (above).
  So a front runs 8.5 to 17.5s (10 to 19 with a day's 4s podium) and a tour 6.5 to 19, by its stops; only `--seconds`
  reaches 22.

**A carousel is 7 photos, not a clip** (2026-11-20, `src/clip/carousel.ts`; the root's [The video
lab](../../../docs/video-lab.md), "Photos, not a video"): the same page, the same globe and the same letters, still.

- **The photos** (`photosOf`): the cover, its hook in big gold words over the globe; the ranks from the 5th to the 1st,
  each its rank, its flag, its name as people say it ("THE UK"), its numbers and the editor's line under them; and the
  logo with `clickplanet.lol` last. No address before the last photo: the clip's mark is not drawn.
- **The numbers are the list's** (`numbersOf`): the tiles taken and lost of `fight-the-most`, a line each ("TOOK
  1,887", "LOST 3,946"), ranked by their sum, which is not shown; the distance of `far-from-home` ("16,000 KM"); the
  share of the world of `biggest-empires` ("12%"); a share never more than it is, to a tenth of a point under a tenth (`percentOf`). The
  editor writes the words, never a number.
- **The ranks are the list's first 5, in its order**, or the page refuses the pick: the job checked it first.
- **The camera** (`aimedTilesOf`, `framingOf`): the map at the window's end (`ReplayBackend.cut` past it), the cover
  over the whole globe at the middle of the 5 places, each rank aimed at its place (the flag's tiles on the entry's country,
  those it fought for there for `fight-the-most`), framed a little
  wider (0.7 of its zoom) and never closer than where the painted flags give way to tiles, and the whole globe last,
  at the 1st. Each photo is drawn 8 frames of the virtual clock before it is taken.
- **The files**: `render.mjs` takes each photo as a JPEG of quality 92 at 1080×1920 (`clip-<n>-1.jpg` to
  `clip-<n>-7.jpg`), then their slideshow as `clip-<n>.mp4`, 3 s a photo (`scripts/slideshow.mjs`, the teasers'
  ffmpeg, which their renderer shares), and names the photos in the `Clip` (`photos`, beside its `list`). A carousel
  goes to TikTok alone since 2026-12-01 (the backend's [The clips job](../../backend/docs/clips-job.md), "The lab"): the
  slideshow is no longer YouTube's post, but stays the post's video, which the publishing module asks of every post. Its record is
  `format: carousel` with its section (`carouselRecordOf`: the list, the codes of its ranks, 7 photos, 3 s each) and
  no `globe`. 20 s on a laptop from a replay of 12 hours, the most of it the page reading the replay.

**`scripts/clip/render.mjs` is the recorder**: it starts Vite, serves the replay at `/__clip/replay.json`, opens
headless Chrome at 540×960 at 2×, waits for `window.clip.record()`, then for each frame calls `window.clip.frame(i)`,
takes a screenshot and pipes it to ffmpeg (libx264, `yuv420p`). It needs ffmpeg and Chrome (`CHROME_PATH`, which
the workflow sets: the default is the macOS path).

**The screenshot is nearly all of a clip's time, so several browsers take them in turn** (`--recorders`, one for
every 3 cores, 4 at most). The globe draws a frame in 6ms; Chrome takes 0.3s to encode it as a 2.4MB PNG, on one
core. Each recorder is a Chrome of its own that plays every frame, so all hold the same map, and takes the picture
of its own only: frames 0, 4, 8 from the first, 1, 5, 9 from the second. They reach ffmpeg in order, and they are
the frames one recorder would take, since the page's clock and dice are the recorder's (above). On 12 cores a 12s
clip takes 40s instead of 90s, and a fifth recorder adds nothing. Each one holds the whole replay, 1.8GB for 72
hours. The 14s before the first frame are the page reading the replay and measuring it, once per clip.
