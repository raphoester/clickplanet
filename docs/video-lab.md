# The video lab: new formats on the game's own accounts

**Designed 2026-11-20, with the owner. PR 1 is built (2026-11-20): the lab's frame in the clips job and its first two
experiments, far invasion and call to arms. PR 2 is built (2026-11-20): the owner's order, and the war report's bench. PR 3 is built (2026-11-20): the carousel,
a list of countries in photos, on from its merge. PR 6 is built (2026-11-23): the readout, the backoffice's Lab page. PR
4's renderer is built (2026-11-23): the war report's voice and subtitles in the clip. PR 4 is built (2026-11-25): the
war report, signed off by the owner after round 2 of its bench, written in the clips job, voiced in the render job and
posted, on from its merge. The first verdicts are the owner's of 2026-12-01: far invasion dropped, the carousel kept on
TikTok and off YouTube (the lab's log). The war report in phases is designed the same day, its renderer built for
round 5 of the bench.** The clips had one format, and the experiments of October only tuned it.
The lab runs other formats beside it, on the two accounts the game already has, two or three at once, each post marked
with the experiment it belongs to, and keeps a format only when its numbers beat the clips' of the same days. How the
frame works is the backend's [The clips job](../apps/backend/docs/clips-job.md), "The lab", and the hook the
frontend's [Clips](../apps/frontend/docs/clips.md). Each PR still to come turns its part of this doc into "how it works"
and updates the docs it makes stale: [Publishing](../apps/backend/docs/publishing.md), [The posts'
numbers](../apps/backend/docs/post-stats.md), [Arrivals](../apps/backend/docs/arrivals.md) and the backoffice's
[Clip stats](../apps/backoffice/docs/clip-stats.md).

## Why

From the snapshot of 2026-11-19 (4 weeks, 357 posts):

- **Every post was one format**, `globe-replay`, about 10 s: 104 on TikTok, 253 on YouTube.
- **TikTok has a ceiling.** Since the cap of 3 a day (2026-10-28) every post has 600 to 770 views, the best 1,204. That
  is the first audience TikTok tries a video on, and no post went past it. The clips hold 81% of viewers at 1 s, 64% at
  2 s, 52% at 3 s, and 16% watch to the end: TikTok stops there.
- **YouTube has a plateau**: a median of 935, and one post of 30,789 (Hungary in Indonesia, 2026-11-07).
- **What was tried only tuned the format**: its length, its sound, who edits it (the clips job's experiments, Oct 24 to
  Nov 5). Each came out flat. When every tweak is flat, the format is the ceiling.
- **The one lead is in the best posts**: 6 of the 7 best show a flag far from home. Hungary in Indonesia (30,789),
  Palestine in Antarctica (3,345), Bulgaria in South America (3,360), Canada, France and Colombia in Southeast Asia
  (3,807, 3,260, 3,378), and Poland in South Africa, TikTok's best (1,204). "Why is Hungary in Indonesia?" is read by a
  stranger in a second. Seven posts are a lead, not a finding.
- **Players, not views.** A video that does not look like a game one can join right now brings views and no players.
  Every format here shows the game, and gives a reason to come in now.

## What the owner decided

On 2026-11-20:

- **Experiment, at the highest rate that still reads.** Something of the lab goes out every day.
- **Nothing to film.** Every format is made by the pipeline from the game's own data, with no person in it.
- **A hobby, paid by the owner**: each Zernio account past the two free ones is $6 a month. The lab runs on the two
  accounts the game has, for nothing more.
- **TikTok matters most**: "this is where the buzz happens", and most of the audience. YouTube takes the volume.
- **Arrivals are told by platform since 2026-11-20** (#910: `clickplanet.lol/t` and `/y`). Until then an arrival with
  no tag was counted as YouTube's, so no conversion by platform before that day holds.

Then, the same day:

- **The experiments run in parallel, 2 or 3 at once**, not one wave after another.
- **Half of YouTube's posts stay the classic clips**, the control.
- **No baseline week**: the control of the same days is the baseline, and the lab starts as soon as it is built.
- **Views decide.** `/t` and `/y` tell a platform, never an experiment; the views, the hold and the completion of each
  post do. Arrivals by platform are a guard: a platform whose arrivals fall while the lab holds its slots says so.

## Words

- **Format**: what a video looks like, its renderer: `ClipRecord.format`, `globe-replay`, or `carousel` (photos on
  TikTok, not a video; built, PR 3).
- **Brief**: what the editor is asked to tell, and how, for an experiment's story: prose, embedded. Not "angle": the
  code's `Angle` is what a story key says a story tells of its flag.
- **Hook**: big words over a clip's opening, read alone before the headline: a lab story's alone.
- **Experiment**: a brief, and in time a format, under a name (`far-invasion`). Every post it makes carries the name.
- **Control**: the clips as they are, `globe-replay` with the editor's own instructions. Its posts carry `control`.
- **Breakout**: a post past its platform's line at 7 days: **3,000 views on TikTok** (2.5 times the best clip, 4 times
  the ceiling), **10,000 on YouTube** (one clip of 253 did it).

## Where the lab runs: the two accounts there are

- **No second TikTok account.** 94% of the clips' TikTok views come from the For You feed and 3% from followers: 28,472
  views made 17 follows. The account's followers carry almost nothing, so a video is judged on its own whichever
  account posts it. A second account would cost $6 a month and a phone number of its own (TikTok wants one phone
  number or one email per account, and an account made with an email alone draws more checks, by secondhand sources:
  TikTok's own help does not say). It would buy a clean name and nothing measured. **Asked again when a kept format
  deserves an account of its own.**
- **No second YouTube channel**, for the same $6.
- **TikTok's 3 a day stay 3.** At 10 to 13 a day of one format its views fell from about 600 to about 15 (2026-10-19,
  the clips job's "Why so few on TikTok").
- **One pick of each run is the lab's** (built, PR 1): the first 2 times in 3, else the second, by a coin rolled before
  the editor reads anything. TikTok takes a run's first pick alone, so **2 of its 3 posts a day are the lab's**;
  YouTube takes both, so **half of its posts were the control's** until 2026-12-01. A lab video goes out on both
  platforms when both have room: two readings of one video.
- **A carousel goes to TikTok alone since 2026-12-01** (the owner's verdict, the lab's log). The coin still draws it
  for half of the lab's picks, but a carousel drawn at a pick TikTok will not post (the second, or the first when
  TikTok is out of its hours or has posted its day) leaves that pick to the control's next story, so no pick is lost.
  On a run whose carousel TikTok posts, YouTube posts the run's other pick alone. So **about a quarter of YouTube's
  posts are the lab's**, all of them war reports, and TikTok's 3 are about a carousel, a war report and a clip of the
  control.
- **YouTube screens, TikTok decides.** With 2 experiments on, each gets about 2 YouTube posts a day and 1 TikTok post:
  20 and 10 in 10 days. YouTube shows early which experiment holds nobody; TikTok's numbers make the verdict, since the
  buzz and the audience are there. A third experiment makes it 13 and 7. **From 2026-12-01 the war report gets about 3
  YouTube posts a day and 1 TikTok post, and the carousel 1 TikTok post and none on YouTube.** TikTok took about 2
  clips a day, not 3, from 2026-11-20 to 12-01 (21 in 11 days), so each gets fewer there.
- **Instagram Reels is the one account worth its $6**: a third audience for every video, the clips' too. The owner's
  call, once the first experiments have read.

## How an experiment runs

- **The experiments are briefs of the clips job, embedded** (`posts/experiments/`), each named in `experiments.On`; a
  commit turns one on or off. **`CLIPS_LAB=off`**, a repository variable as `CLIPS_PLATFORMS` is, turns the whole lab
  off with no commit.
- **The coin is the arm**, never a choice made from the story, so the arms compare fair: the design of the length and
  sound experiments of October. The experiment is even among those on.
- **The editor writes the lab's story apart**, to the brief, with its hook and its language; a run with no story the
  brief can tell gives its pick to the control's next story, and the log and the summary say so.
- **Each post records its experiment**: `post.experiment` in its `clips.v1.PostRecord`, `control` for the rest. The
  format stays in `clip.format`, and a format's own measures will go in a section of its own beside `globe`.
- **Rolling, not in waves**: each experiment runs 10 days from the day it is on, then gets its verdict, and another
  takes its place. Two or three are on at any time.
- **The verdict is the owner's**: keep (the format joins the control's mix, at a share the owner sets), again (10 more
  days with one thing changed), or drop (its name moves to `Off`, its brief stays). It is judgement, not a threshold,
  as with the editor. **The readout gives the numbers**: the backoffice's Lab page (`#/lab`, see its
  [The Lab](../apps/backoffice/docs/lab.md)), each experiment on each platform against the control's posts of the
  same UTC days, each post read by day 7, and each day's arrivals by platform:
  - **A breakout is a keep on sight**, even one.
  - **Else the signs, against the control of the same days**: on TikTok the share held at 2 s (control 64%), the share
    that watched to the end (16%), comments per 1,000 views (1.3), shares and follows per 1,000 (about 0); on YouTube
    the views (median 935) and likes per 1,000 views (7.7).
  - **A carousel has no hold at 2 s**: its signs on TikTok are the average watch, the share to the end as TikTok
    counts it, and the saves per 1,000, beside the comments and shares, against the control's of the same days (on
    2026-11-20, the 43 clips since the cap: a median of 5.3 s and 15.3%, 1.5 saves per 1,000).
- **The lab's log**, at the end of this doc, keeps each experiment: when it ran, its numbers, its verdict.

## The order

**The owner ranked the experiments on 2026-11-20, and they are tested in that order**, two or three at once:

1. **The war report, narrated** (built, on). It went to production once the owner had compared its scripts and voices
   and signed one off, on 2026-11-25 (below, "The war report's bench").
2. **POV, the game itself.**
3. **Far invasion** (built, dropped 2026-12-01).
4. **Rankings.**
5. **Call to arms**, posted at the country's evening (built, off until its turn): the calendar's TikTok hours, 14:00
   to 20:00 UTC, are Europe's evening, not Brazil's or Indonesia's, so its turn needs hours per country.
6. **Satisfying.**

Far invasion and the carousel (below, "Photos, not a video"), on from the merge of PR 3, and the war report, on from
the merge of PR 4, ran together until 2026-12-01: the coin draws evenly among the experiments on, so the three shared
every lab slot. **Since 2026-12-01 two are on, the carousel and the war report**, until POV joins them: far invasion is
dropped, and the coin draws between the two, a carousel at a pick TikTok will not post going to the control (above,
"Where the lab runs"). **Since 2026-12-02 three are on**: the war report in phases (`war-report-phased`, below, "The
formats") joined them as an experiment of its own, so the war report runs on unchanged and its reading stays clean (the
owner's call); the coin draws among the three, so each has a third of the lab's slots, the war report a third where it
had a half. Call to arms ran from the merge of PR 1 to the merge of PR 2, the morning of 2026-11-20.

## The formats

- **The war report, narrated: "DAY 9 OF THE INTERNET FIGHTING OVER A WORLD MAP"** (built, on): about 20 s, a voice
  tells one story's new chapter, an episode of a series that runs all season, ending on what may come next. The editor
  chooses the story, as for any lab story, to its brief (`briefs/war-report.md`): one clear thread, a place one flag
  holds, a saga or an invasion that goes one way, never a front fought back and forth (round 1). A writer of its own
  writes what the voice says, from that story's facts alone, the tone, the season's day and the episodes before it, so
  the series goes on from where it was. The globe plays the story under the voice, the anthem
  at 16% beneath it, the voice from 0.4 s in. **The clip lasts as long as the voice**, its last words 0.4 s more, then
  its 2.5 s call: 45 to 65 words at 1.15 run 18.7 to 22.6 s in all (the ten scripts of 2026-11-23), past the clips'
  22 s when the voice needs it, 30 s at most (900 frames, 28 to 47 minutes at 1.9 to 3.1 s a frame, inside the render
  job's 60). The voice is
  **Kokoro** (open weights and code under Apache 2.0, its phonemizer too), run in Node with `kokoro-js`, for nothing; a
  paid voice only if every one of Kokoro's sounds made by a machine to the owner. **Every word said is on screen**
  (the owner, 2026-11-23, from two mockups): subtitles in chunks of up to 6 words, cut at the commas first, timed to the
  voice, in the game's display face, **in place of the headline** (layout A). **The post's title is the writer's**
  ("DAY 25: PALAU STILL RULES RUSSIA"), the caption's opening and YouTube's title with the brand.
  - **How it is made** (2026-11-25): the clips job's `choose` has the writer write the script of the lab's story when
    the coin draws the war report, the storyteller's tone on Sonnet 5.5, as the owner signed off; the render job says it
    with Kokoro's Adam at 1.15, then renders the clip with `--voice`; `schedule` posts it as any lab clip,
    `experiment: war-report` in its record. A story the writer gives no script that can be voiced leaves its pick to
    the control's next story, as a story that does not hold does. How each part works: the backend's [The clips
    job](../apps/backend/docs/clips-job.md), "The war report", and the frontend's [Clips](../apps/frontend/docs/clips.md),
    "A war report".
  - **The episodes are the scripts of the last 10 war reports posted**, read back from each post's record, where the
    generator keeps what the voice said (`clip.narration.lines`). `choose` already reads the season's posts from the
    publishing module for the editor, so the series costs no read and no table more, and it holds what was posted:
    Zernio's list is what was told, as for every story (a run whose clip was never rendered or never posted told
    nothing). 10 are about 600 words, two or three days of episodes.
  - **The day is the gamemaster's**: the generator writes the turn's day in progress into the findings (`day`), and the
    writer says it once, early. 0 between two seasons, and the writer says none.
  - **Up to 3 episodes a day, not one**: the coin draws the war report a third of the lab's slots while three
    experiments are on, up to 3 of the 9 runs a day, and every one is the next episode. The writer is told the episodes
    and the day, so two the same day go on from each other. **The owner kept it so on 2026-11-25**, over a cap of one
    a day: more posts read in the experiment's 10 days. With two experiments on since 2026-12-01 it is half of the
    lab's slots, up to 4 or 5 of the 9 runs.
- **The war report in phases** (designed 2026-12-01 with the owner, its renderer built for the bench the same day,
  round 5 won by the phases on 2026-12-02, its arrows redesigned that day and kept by the owner, on that day as the
  experiment `war-report-phased`): the war report's story told phase by phase, each sentence playing its own
  part of the map. **Why**: the clip plays all of a front at once, every flag moving and every bomb and bonus going off,
  so a stranger who does not know the game sees motion and no story; the voice helps, but says one thing while the map
  shows another. Round 1 found the same thing from the words' side: a front fought back and forth was confusing in
  every tone, and the brief has kept such fronts out since. Phases make them tellable, and they are often the best
  stories: a comeback, a third flag coming in.
  - **The generator finds the phases, never the writer** (`phasesOf`, `domain/clip/phases.ts`): the front's changes in
    16 bins of as many changes each, each bin named by the flag that took the most in it and the country it took most
    in; a run of bins named alike is a phase; a phase under 12% of the changes joins its neighbour (the one with its
    leader first); 4 phases at most. Each phase says when, its leader, what it took and from whom, on whose ground,
    what it lost and who else took there. On the run of 2026-12-01 18:29: Saudi Arabia's comeback on Turkey in 3
    phases (its own land, then Syria and Jordan, then Iraq and into Turkey); Germany pushing Poland out, Italy hitting
    Germany in France, Germany back at Poland, 3; Turkey in Greece then Italy taking all of it, 2; Italy against Germany
    in Indonesia, 1, since Germany's takes back were too scattered to lead any bin.
  - **The writer tells every phase, in order, a sentence or two each**, each line naming the phase it tells; the first
    is the hook, the last the close. It is told no direction, so it says none (round 5's first scripts said "Italy came
    in from the west", copied from the instructions' own example, under an arrow that came from the north).
  - **Each phase plays while its lines are said** (`--phases`, the frontend's [Clips](../apps/frontend/docs/clips.md),
    "A war report in phases"): the replay's clock runs through the phase from the first word of its first line to the
    last of its last, and holds on the breath between two; the camera is framed on the tiles the leader took and
    closes in a little, flies to the next phase on the breath, and pulls back out to the whole front after the last
    word; for each push of the leader, 3 at most, a campaign map's arrow in the flag's own colour, one smooth curve
    from its first takes to its last over ground it holds, growing on the voice's clock (round 5's single arrow, from the leader's land to
    the heart of what it took, its flag at the tail, pointed the wrong way in Greece and hid the fighting); no bomb, spread or enclosure goes off on screen, their tiles change hands as
    clicks do. The subtitles, the counters, the anthem and the call are the war report's.
  - **Round 5 of the bench** (below, "The war report's bench") compared it with the war report as it posts, and the
    phases won. **It is an experiment of its own, `war-report-phased`** (2026-12-02), not the war report's new look:
    the owner keeps the war report as it runs so its 10 days read clean. How it is made: each front's phases are in
    the findings (`clips.v1.Front.phases`, cut from the whole front); its brief (`briefs/war-report-phased.md`) asks
    the editor for a front, and welcomes a front fought back and forth, which the war report's keeps out; the writer
    is the war report's (the storyteller's tone, Sonnet 5.5), told the front's phases after the story and the phases'
    rules after the tone (`claude_writer/phases.md`, round 5's), its lines each naming the phase they tell, checked to
    tell every phase in order (`posts.PhasedScriptOf`); the render job passes `--phases` from the pick's
    `script.phases`, and a clip in phases plays its whole front, not the story's sides alone, since its phases are the
    whole front's. A story of no front, or a script that skips a phase, leaves its pick to the control.
- **POV, the game itself: "POV: IT'S 3AM AND YOU'RE THE LAST BELGIAN"**: the play screen and not the cinematic globe,
  its bar and counters, a finger tapping, bombs going off. The play page driven by the replay in the recorder, and a
  drawn finger. The biggest build of the list.
- **Far invasion: "WHY IS HUNGARY IN INDONESIA?"** (built, dropped 2026-12-01: the lab's log): the lead of the best
  posts, made on purpose. A flag fighting
  on a continent that is not its own; the hook asks the question over the opening, and the headline answers it. The
  editor dropped "the odd pair is the hook" on 2026-11-09 for headlines a stranger could not read ("BULGARIA VS GERMANY
  FOR SAUDI ARABIA"); this brings the pair back as a question anyone reads. Far is the model's to judge, not a check's.
- **Rankings: "THE 5 COUNTRIES THE INTERNET ATTACKED MOST THIS WEEK"**: the globe flies from 5th to 1st, each with its
  rank and the tiles fought over. The carousel's lists as a video: the lists the findings hold by then, and the
  tour's camera with ranks drawn.
- **Call to arms, in the flag's language: "POLACY, GDZIE JESTEŚCIE?"** (built, off): a flag losing a place it held,
  told from its side to its own people: the hook, the headline, the teasers (so the YouTube title) and the call in its
  language, its anthem, the end card asking to defend it. The words in letters Luckiest Guy cannot draw are set in
  Rubik Black; the caption's call to play and its hashtags stay English.
- **Satisfying**: 6 to 7 s, no headline, close on the busiest moment of bombs, a virus spreading or an enclosure
  filling, ending on the payoff so it plays again; the address small in a corner. A camera that holds close, and an
  overlay with no words.

**Photos, not a video** (designed 2026-11-20, built the same day, PR 3, on from its merge, outside the order):

- **Carousel: "THE 5 COUNTRIES THAT FIGHT THE MOST"**. The best format of an app maker who grew on TikTok with
  no ads (an article on X, 2026-11-19): a photo carousel, a list people know, a question as the caption, and the name
  on the last photo alone. Two calls to act in the middle of his posts cut their views from about 2,000 to 500. The
  game had one carousel, the battle teaser of 2026-11-14: 684 views, as many as a clip, but watched 6.9 s on average
  against the clips' median of 5.3 s, 18.6% to the end against 15.3%, and saved 4.4 times per 1,000 views against 1.5.
  One post is a hint, not a finding.
  - **7 photos**, JPEGs of 1080×1920: the cover, its hook in big words over the globe; the 5 ranks from 5th to 1st,
    each the globe aimed at its place with its rank, its flag, its name and its numbers ("TOOK 1,887 · LOST 3,946 ·
    MOSTLY AGAINST TURKEY"); and the whole globe last, with `clickplanet.lol`. No address before the last photo.
  - **Three lists, and the editor picks one a post** to the brief, from what the generator counts into the findings:
    **fight the most in 3 days** (each flag ranked by the tiles it took from other flags in the replay; a tile lost is
    no fight, so the tiles it lost show on its photo but do not rank it), **farthest from home** (each flag's land outside its country, the farthest from it, from the size
    of a painted flag read from far) and **biggest empires** (each flag's share of the land now). The post keeps its list in its metadata
    (`carouselList`), so the lists can be compared later. A list whose 5 are the 5 of its last post is not told
    again, and the control's next story takes the pick.
  - **Its words**: the cover's hook is TikTok's title over the photos (90 characters, no hashtag); the caption opens
    with a question ("Where is your country? 👇"), then the address once, then the tags, with no "play now" line. In
    English. TikTok adds its music, as on the teasers.
  - **On TikTok alone since 2026-12-01** (the owner's verdict, the lab's log). Until then YouTube got the photos as a
    slideshow, 3 s a photo, as the teasers do, in the same post: a reading for nothing, though of a slideshow and not
    of the carousel. The teaser's had 606 views, under the clips' median of 935, and the carousel's 24 a median of 733
    against the clips' 1,166. A carousel now goes out at a run's first pick alone, the one TikTok takes; the coin's
    carousel at a pick TikTok will not post is the control's next story (above, "Where the lab runs"). The slideshow is
    still rendered: the publishing module asks every post for a video, and Zernio takes it as the post's media.
  - **Made from what is there**: the clip's page draws the stills (the map at the replay's end, the camera aimed at
    each place, the clip's look), the teasers' ffmpeg makes the slideshow, and `schedule` uploads the photos and gives
    them as TikTok's media (publishing's `tiktok_photo_urls`, as promo does). `clip.format` is `carousel`. How each
    part works is in the backend's [The clips job](../apps/backend/docs/clips-job.md), "The carousel", and the
    frontend's [Clips](../apps/frontend/docs/clips.md), "A carousel".
  - **The measures the build chose** (2026-11-20, as the design left them open):
    - **Far from home** is each flag's land on another country's ground, from its middle to the nearest ground of the
      flag's own country, along the globe, to the nearest 100 km. A holding counts from 100 tiles of `earth-1`, a
      painted flag read from far (`readableFlipTiles`); a speck under it is no land. Each flag is ranked by its
      farthest holding, by the distance the photo shows; a flag with no ground of its own has no home and is not
      ranked. Until 2026-11-23 the distance was weighed by the size, `tiles / (tiles + 100)`, and the photos showed
      the distance alone, so a post went out 12,300 · 13,200 · 10,000 · 15,600 · 9,700 KM: a list is ranked by the
      number its photos show.
    - **In 3 days** needs a replay of 3 days: the workflow fetches 72 hours since PR 3 (it fetched 12), as much as the
      ledger keeps. The clips' stories are still searched in its last 12 hours (`newsSince`).
    - **Each rank's numbers are the generator's**, from the list (the tiles taken and the tiles lost, a line each;
      the distance; the share of the world), so they are true; the editor's line under the name holds no digit. The 5 are
      the list's first 5, in its order, never the editor's pick.
    - **A rank is framed a little wider than its place** (0.7 of the zoom that frames it), and never closer than
      where the painted flags give way to tiles: the flag holding it reads, and its neighbours say where it is.

**Not built: AI-made video.** A 2 s AI-made hook, then the real map, is the one form of it that still shows the game.
It is paid by the second of video, more than every other AI call of the project, whose ceiling is $10 a month, and
TikTok labels AI-made content. One experiment of it, once the others have read, with a cap the owner sets.

## The war report's bench

**A voice that sounds written by a machine loses the viewer in a second** (the owner, 2026-11-20): the war report's
words are tuned on real stories, in several tones, and compared by the owner, before any of it is posted.

- **Nothing posts.** A bench run is a workflow started by hand (`narration-bench.yml`): it takes a clips run's
  findings, the editor chooses that moment's best stories as it would for a run, and **the writer writes each in each
  tone, with each model asked**; Kokoro voices each script in each voice asked. The run's artifact holds the scripts,
  what each cost, and the audio.
- **On real moments, with no access to production**: the findings are what each clips run measured, kept 30 days
  from 2026-11-20 (they were kept 1), so a round can be run again on any recent run, the same stories for every
  variant. The sagas start at the world's switch to `earth-2` (2026-11-18).
- **The tones are briefs** (`narration/tones/<name>.md`), as the experiments are, and the first five are: a war
  correspondent on the ground; a sports commentator calling it; a history documentary looking back; a storyteller
  telling a friend; and deadpan, the absurd said flat. **The writer's instructions hold what every tone keeps**: written
  for the ear, short sentences, words a teen knows, numbers as people say them, only what the facts say, and none of
  the turns that give a machine away ("in a stunning turn of events", "little did they know", "buckle up", "it's not
  just X, it's Y", "only time will tell", "history repeats itself", a sentence opened on "Honestly"). Since round 1
  they also hold **one thread** (one thing told as a story, not a list of facts), three countries at most, and 45 to 65
  words. Since 2026-11-26 they hold **history and memes, now and then** (the owner, after a school class of Turkish
  players took the Balkans from one Bulgarian): when the map repeats a real conquest, the heir's flag over about the same
  land going the same way, one sentence may call back to it ("About six hundred years ago, the Ottomans rolled through
  the Balkans"); a country meme years old and still used may set the angle or the title ("A CLASSIC FRENCH WIN"), a
  swear with stars in the title alone ("WHAT THE F*** IS A KILOMETER"), since the voice reads every letter of a line.
  The joke takes the side it fits, the winner too; old empires may be praised (Alexander, Genghis Khan, Rome, the
  Ottomans, Napoleon) and a land claim is fine; never a war going on now (Russia and Ukraine, Israel and Palestine), a
  joke about victims (a massacre, a genocide, a famine), the Nazis, a player's name, "Serbia Strong" or "Remove Kebab",
  and never two episodes in a row. Two or three examples show the shape, no list of memes. Songs and sounds are out: no
  route of the API attaches a chosen song. The editor's teasers may do the same; its headline stays plain. The facts
  give each side's **`players`**, how many players of the cast took for it there, so "ten Turks against one Bulgarian"
  is said from them. The bench counts each script's words, its length spoken, and any such turn it still has (a star
  in a line too); it refuses none.
- **The models**: Claude Haiku 5.5, the editor's ($0.10 and $0.50 a million tokens in and out), Sonnet 5.5 ($2 and
  $10) and Opus 5.5 ($4 and $20). A script is a small call, one story and its tone: about $0.05 on Opus, so one episode
  a day is under $2 a month on any of them, inside the $10 ceiling. Which writes like a person is the bench's to show.
- **A round runs in a Claude Code session, not through the API** (the owner, 2026-11-18: no API credits on work a
  session can do). The session takes a clips run's `findings` artifact, chooses the stories as the editor would, builds
  each prompt with the writer's own code (`claude_editor.FactsOf`, `claude_writer.PromptOf`, in a throwaway test), has
  each script written by a subagent of the model compared, from its one prompt alone, writes `bench.json` with
  `display.Bench`, and voices it with `voice.mjs`. The workflow ("narration bench") does the same through the API, and
  stays for the writer of the clips job. Its inputs: the clips run (empty is the latest that succeeded), the stories
  (3), the tones (every one), the models (opus), the voices (`am_adam`) and the season's day (0, none). Its artifact
  `bench`, kept 30 days, holds `bench.json` (each script, its words, its length, the turns that give a machine away,
  its cost) and an MP3 of each script in each voice.
- **The owner compares on a page**, on a phone as well: each story with its variants in a random order and no label,
  each with its audio and its words, rated 1 to 5 on "sounds like a person" and "I'd watch to the end", the best of
  each story picked, a note for any. The page keeps the ratings; Claude reads them, unblinds them, and says which
  tone, model and voice won and what the notes said. The next round changes one thing.
- **The voice is Kokoro's Adam (`am_adam`) by default**, a male American voice: the owner tried Kokoro's voices by hand
  on 2026-11-20 and Adam sounded the best, whatever its grade in Kokoro's table (F+). Another voice is a bench input.
  **At 1.15 times Kokoro's pace, with 0.33 s between two sentences** (the owner, 2026-11-23: Kokoro's own pace and its
  1.25 s between sentences were too slow, 1.5 times too fast; 1.15 picked from 1.1 to 1.25).
- **The rounds**: 1. the tones, on Opus, in Adam's voice, 3 stories: 15 scripts, about 8 minutes of listening, done
  2026-11-23 (the lab's log). 2. the best two tones, the storyteller and the commentator, on the three models, in
  Adam's voice, 3 stories: 18 scripts, done 2026-11-25 (the lab's log). 3. whole videos of the winner on new stories:
  ten previews on 2026-11-23, the clip renderer with the voice laid over it with ffmpeg, before the renderer played a
  voice (it does since the same day, `--voice`). **The owner signed one off on 2026-11-25: the storyteller, written by
  Sonnet 5.5, said by Adam at 1.15**, and the war report is an experiment of the lab since the merge of PR 4. The bench
  stays, to try a change of tone, model or voice before it posts. 4. history and memes, the writer's instructions of
  2026-11-26 against the ones before, on the winner, 3 stories: 9 scripts, run 2026-11-26 (the lab's log). 5. the war
  report in phases against the war report as it posts, 3 stories, by Sonnet in the storyteller's tone, said by Adam at
  1.15, whole videos compared blind: run 2026-12-01 (the lab's log).

## What it costs

| What | A month |
|---|---|
| Zernio | nothing more: the two accounts there are; Instagram is $6 if taken |
| Rendering | nothing: Actions are free for a public repository |
| The editor | a brief, one story more a run and the thinking they take: about $0.50, $1.60 at most |
| The war report's writer | about $0.03 a script on Sonnet, half of Opus's: up to 4 or 5 a day since 2026-12-01, about $4 |
| The voice | nothing: Kokoro, in the render job |
| The war report's bench | about $1 a round of 15 scripts on Opus, while it is tuned |
| The owner | nothing to film; the readout when wanted; a verdict per experiment, every 10 days or so |

## The PRs, in order

1. **The lab's frame, and far invasion and call to arms** (built 2026-11-20): the briefs, the coin, the lab's story
   in the editor's prompt and answer, its checks and its fallback to the control, the hook drawn over the opening,
   `experiment` from the pick to the post's record, `CLIPS_LAB`, `clips edit -experiment`. **The lab is on from its
   merge**: the workflow runs the job and the generator from the default branch, and the server keeps a post's
   metadata as it is given, so nothing is deployed.
2. **The owner's order and the war report's bench**: call to arms off, the findings kept 30 days, the writer, its
   tones, `clips bench`, Kokoro's voices, `narration-bench.yml`. Nothing it makes posts.
3. **The carousel** (built 2026-11-20), on from its merge: the lists in the findings, its brief, the stills and
   the slideshow, the photos to TikTok, `carouselList` in the post's metadata, the replay fetched 72 hours.
4. **The war report's rounds**, run from the bench and compared by the owner, then its renderer (the voice under the
   globe, its subtitles timed to it; built 2026-11-23) and its experiment, once signed off (built 2026-11-25, on from
   its merge): its brief, the writer in the clips job, the day in the findings, the episodes from the posts' records,
   the voice in the render job with Kokoro's model kept in the cache, the posting.
5. **POV.**
6. **The readout** (built 2026-11-23): auth's arrivals counted by source and by day (`auth.v1.AdminService/CountArrivals`,
   the one auth call Claude's connector makes too, `auth_count_arrivals`; see the backend's
   [Arrivals](../apps/backend/docs/arrivals.md#counting-them)); the backoffice's Lab page, each experiment on each
   platform against the control of the same days: posts, median and best views, breakouts, the signs above, and each
   day's arrivals by platform, counted on the page from the snapshot rows.
7. **Rankings.**
8. **Call to arms' hours**, its country's evening, then it is on again.
9. **Satisfying.**
10. **Instagram Reels**, if the owner takes it: $6 a month, `instagram` in the publishing calendar and the snapshot, and
   `clickplanet.lol/i` in the arrivals.

## The lab's log

- **The reading of 2026-12-01**, from the publishing snapshots: each experiment's posts since 2026-11-20, each read at
  7 days old or now if younger, against the control's posts of the same UTC days. No post broke out on either
  platform. TikTok took about 2 clips a day, not 3: 21 in 11 days.
- **far-invasion**: built 2026-11-20, on from the merge of PR 1. **Dropped on 2026-12-01 by the owner**, after 11 days.
  TikTok: 4 posts, a median of 163 views against 311 for 8 control posts, with no share, follow or save. YouTube: 16
  posts, a median of 1,067 against 1,166 for 57 control posts; on the posts older than 2 days, 1,226 against 1,239. It
  is the control's video with a question as its hook: it matches the control on YouTube and does worse on TikTok. Off
  from the merge of the verdicts, its brief kept.
- **call-to-arms**: built 2026-11-20, on from the merge of PR 1, off from the merge of PR 2, for the owner's order:
  its turn is fifth.
- **carousel**: designed and built 2026-11-20, on from the merge of PR 3. The same day, from the owner's review, the
  list of the countries that do not hold their own land went: on this map most countries are held by another flag, so
  it is no news, and the owner found it unappealing. Most attacked became fight the most, the headline the owner
  liked: the tiles a flag took plus the tiles it lost. On 2026-11-23 the owner ruled that a tile lost is no fight: the
  list ranks by the tiles taken alone, and the tiles lost stay on the photo. **Kept on TikTok and off YouTube from
  2026-12-01, by the owner.** YouTube, the slideshow: 24 posts, a median of 733 against 1,166; on the posts older than
  2 days, 916 against 1,239, and its best post (1,070) under the control's median. TikTok, the photos: 6 posts, a median
  of 402 against 311; watched 11.0 s on average against 5.9 s, and to the end 19.7% against 13.8%; per 1,000 views, 3.0
  saves against 1.5, 0.9 follows against 0.4, 3.0 comments against 4.9 and 1.7 shares against 2.3. From the merge of
  the verdicts a carousel goes to TikTok alone, and one the coin draws at a pick TikTok will not post is the control's.
- **war-report**: round 1 of the bench on 2026-11-23, in a session: 3 stories of clips run 45077041875 in the 5 tones,
  on Opus. **The storyteller won**, the best or among the best of every story (3.7 of 5 on "sounds like a person", 4.0
  on "I'd watch to the end"), the commentator second. **The story mattered more than the tone**: a front of two
  hours, fought back and forth (North Macedonia in Turkey and Greece), was confusing in every tone; a place one flag
  holds (Ireland's North America) was the best by far. The correspondent was "too factual, a series of uncorrelated
  facts". Then ten previews on the day's map, which gave the writer one thread, three countries and 45 to 65 words,
  Adam 1.15 times faster with short pauses, and the subtitles in place of the headline. Its renderer built the same
  day (`--voice`).
  Round 2 on 2026-11-25, in a session: the findings of clips run 45594061875 (until 2026-11-25T10:21Z, season 1 day 25),
  three stories: saga 5 (Palau rules Russia since the new map), front 4 (Egypt's comeback against Poland) and front 3
  (Mexico invades Afghanistan from Bulgaria), each in the storyteller's and the commentator's tones by Haiku, Sonnet and
  Opus 5.5, with the writer's instructions of round 1, said by Adam at 1.15: 18 scripts of 47 to 65 words, clips of 14
  to 21 s. The owner listened blind on a page, in sets of three, one tone a set, and picked the best of each: **Sonnet
  3, Opus 2, Haiku 1**; in the storyteller's sets Sonnet 2, Haiku 1, Opus 0; in the commentator's Opus 2, Sonnet 1. No
  notes. **Signed off the same day: the storyteller, written by Sonnet 5.5, said by Adam at 1.15.** On from the merge
  of PR 4.
  Round 4 on 2026-11-26, in a session: history and memes. The findings of clips run 45838101116 (until
  2026-11-26T14:21Z, season 1 day 26), made again by the generator with `players` and otherwise the same, three
  stories: front 1 (Turkey takes Bulgaria, Greece and Serbia, mostly from Bulgaria: 17 Turkish players against 3
  Bulgarian ones, one of whom took 2,512 of Bulgaria's 2,728 tiles), saga 12 (Germany rules Brazil since the new map)
  and saga 2 (Sweden rules Africa since 2026-11-21), each by Sonnet 5.5 in the storyteller's tone, said by Adam at
  1.15, once with the writer's instructions before that day and twice with the new ones: 9 scripts of 48 to 73 words,
  15 to 21 s. Both new Turkey scripts called back to the Ottomans in one sentence and said the players ("one Bulgarian
  fought them almost alone", "fewer than twenty Turkish players"); no Brazil or Sweden script called back to anything
  or used a meme. One script took the count as exact ("fewer than twenty", where a guest is not counted), so the
  instructions now say `players` is at least that many; one called the Bulgarian player "he". The owner listens blind on a page, one set of three a story; the verdict is to come.
  **Read on 2026-12-01, with no verdict**: its 10 days end 2026-12-05. YouTube: 6 posts, a median of 1,169 against
  1,006; the 5 posts older than 40 hours got 1,008 to 1,310 each. TikTok: 2 posts, one of 174 views (the same as that
  day's two control posts, 176 and 177), and one of 153 at 13 hours old. With far invasion off, it has half of the
  lab's slots from 2026-12-01.
  Round 5 on 2026-12-01, in a session: the war report in phases (above, "The formats"). The findings and the replay of
  clips run 46715392579 (until 2026-12-01T18:30Z, the season's day 3), three fronts chosen by hand for their turns: front 1
  (Saudi Arabia's comeback on Turkey, 3 phases), front 2 told in Germany and France (Germany pushes Poland out, Italy
  hits Germany in France, Germany goes back at Poland, 3) and front 12 (Turkey in Greece, then Italy takes all of it,
  2). Each story twice, by Sonnet 5.5 in the storyteller's tone with the writer's instructions, said by Adam at 1.15:
  the war report as it posts (54 to 68 words, clips of 19 to 23 s), and in phases, with the phases' rules and facts
  after the instructions (47 to 55 words, 17 to 18 s). Rendered on a laptop, a clip in about 2 minutes. The owner
  compared each pair on a page, A and B in a random order, and picked the one that made them understand what
  happened. The order hid nothing: the arrows show which clip is in phases.
  **Verdict on 2026-12-02: the phases, 3 stories of 3**; "the arrows format is better, we just need to fine tune it".
  The notes were all on the arrow: one thick arrow hid what changed under it and did not follow the front; in Greece
  it went north to south while Turkey pushed south to north (it came from Turkey's land nearest the takes, not from
  the way they went); Italy's last arrow was in the wrong place; the flag at the tail hid the arrow and was not
  needed; "maybe more smaller arrows to show multiple parts pushing at once". The arrows were redesigned the same day
  (above, "The formats") and the 3 stories rendered again with the same voices, for the owner's second look before the
  phases go to production. A first redesign, one arrow a push drawn through its takes' path as it grew, lost on every
  count: "the angled arrows read as glitchy and bugged", the head's thick outline hid the map; "more short lived
  arrows that each don't change their mind mid course. Curvature allowed, not angles". The second gave each push
  short fixed legs in turn, a smaller head and a thinner outline: "still doesn't feel smooth"; "each flag represented
  by a distinct color, the dominant color in their flag, a bit less saturated", "multiple arrows to move together in
  parallel". The third (one fixed way a push, straight arrows side by side growing with the takes, in the flag's
  softened colour): "still not smooth", "weird pauses", parallel arrows "completely useless", a triangle at birth not
  read as an arrow, "curvatures allowed", and a Saudi arrow crossing Turkey from one front to the other. The fourth:
  one curved campaign-map arrow a push, the push a run of touching takes, kept only over ground the flag holds,
  growing on the voice's clock from a small whole arrow. **Kept by the owner on 2026-12-02** ("on garde ça"): the
  phases go to production with these arrows, as the experiment `war-report-phased`, beside the war report.
