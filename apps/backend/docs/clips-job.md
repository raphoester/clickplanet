# The clips job (`cmd/clips`)

**Every 2 hours from 06:17 to 22:17 UTC a workflow makes the best clips of the last 12 hours and posts them on TikTok and YouTube Shorts**
(`.github/workflows/clips.yml`; the frontend's [Clips](../../frontend/docs/clips.md) has the four jobs and how a clip is made). The
frontend's generator needs a browser, so it stays there. **Everything else is here**: the fetch of the replay,
which clips, the words of each post, the calls to the server that posts them, the retries and the run's summary. The two
meet in files: the replay, the turn and the round this job saves for the generator, `clips.v1.Findings`, which the
generator writes as JSON, `clips.v1.Pick`, the story this job hands it back to render, and `clips.v1.Clip`, what it
rendered (`proto/clips/v1/clips.proto`).

```
clips fetch -out <replay.json> [-race <race.json>] [-season <season.json>] [-cast <cast.json>] [-history <history.json>] [-flag-list <flag-list.json>] [-ssh <user@host>] [-hours 72] [-until <2026-10-12T12:00:00Z>]
clips choose -findings <findings.json> [-count 2] [-platforms tiktok,youtube] [-lab on|off] [-ssh <user@host>] [-summary <file>]
clips schedule -clips <folder> [-platforms tiktok,youtube] [-ssh <user@host>] [-summary <file>]
clips edit -findings <findings.json> [-count 2] [-experiment <name>] [-prompt]
```

- **`fetch` saves a replay**: it asks the production backend's operator tool for one
  ([`GetReplay`](admin.md#getreplay)), over SSH, and writes the answer as it came. `CLICKPLANET_SSH` stands in for `-ssh`.
  With no `-hours` it is 72: the ledger keeps that much in memory, and a replay cannot reach further back. The replay,
  the cast and the history are the world's map: an arena battle is skipped, and the replay lists its stretch in
  `asides` (see [Arena battles](arenas.md#the-ledgers-readers)).
  **With `-season` it saves the gamemaster's turn too** ([`GetTurn`](gamemaster.md)): the timeline, whose battle
  that `ends_season` is the finale the generator calls each country that can still win up to, in its own language,
  "POLSKA: 14 PUNKTÓW STRATY", and the last debrief, the moment scoring scored last (a day, a battle or the season's
  end) with the ids to read its numbers by. **With `-race`, which needs `-season`, it saves that moment's round**
  ([`ScoringService/GetRound`](scoring.md) by the debrief's `round_id`, the finale's for a season's end): its podium
  and the season's scores after it, from which the generator tells "FRANCE WINS DAY 5". A turn with no debrief, or a
  season's end with no finale round, writes `{}` as the round, so a round of an earlier run is never told again.
  **With `-cast` it saves the replay's cast too** ([`MakeCast`](clip-appearances.md), for the replay's own window):
  each player who took tiles in it under a number of this run, with its name, and their takes, never an account id,
  since the file is a public artifact. The generator ranks each story's fighters from it. **A turn, a round or a cast
  the backend does not answer is a warning, not a failure**: the run still has its replay, and tells no round, or
  names nobody. No file is written then. The flags keep their names, `-race` and `-season`, for the workflow.
  **With `-flag-list` it saves every flag the game lists** ([`ListFlags`](flags.md), on the public listener, as the
  turn): the renderer's `--flag-list` names a flag sold since the page's build and draws it from its picture, where
  without it the flag is blank and named by its code. A list the backend does not answer is a warning too.
  **With `-history`, which needs `-season`, it saves the map every hour since the season started**
  ([`GetMapHistory`](planet-module.md), on the internal listener, `127.0.0.1:8082` in the container: the job is the
  operator's, over ssh, as for the others), from the turn's `timeline.current.starts_at` to the end of the replay's
  window, step `3600s`. The generator tells each place's saga from it: who held a tenth of it and who held over half
  of it, from when to when, and each ruling flag's land on each continent every 12 hours (the frontend's
  [Clips](../../frontend/docs/clips.md), "`sagas`" and "`paths`"). **The 12 hours cannot see a war of days**: on
  2026-11-10 the season's map showed Czechia holding China 5 days and losing it in the battle hour of 2026-11-07,
  Brazil holding South America 9 days, Palau taking Russia whole, and none of it was in a clip; China was in none at
  all. Between two seasons, or when the backend does not answer it, there is no history, a warning, and the run
  tells no saga. It reads the ledger from the season's reset alone, about 1.4 million events after 9 days, and
  answers about 60 MB of JSON, which the artifact zips. **The replay, the history and the cast hold nothing a revert
  forgot** (since 2026-11-23, [A revert erases the takes it forgot](revert-erasure.md)): revert a drawing, and the
  next run cannot show it.
  **It is cheap enough to run 9 times a day**: on 2026-10-24 the 12 hours of the noon run were 40,820 events, the
  three files 0.8 MB zipped, and the whole step, ssh, `go run`'s build and the race and the season included, 17s. The
  ledger answers from memory. 12 hours and not 2: the editor sees a story whole, and reads the last posts to tell it
  once; the generator searches its last 12 hours anyway (`newsSince`). **Since 2026-11-20 the workflow fetches 72
  hours** (`-hours 72`), as much as the ledger keeps, for the carousel's fight-the-most list, which counts 3 days (below,
  "The carousel"); the clips' stories are still searched in the last 12. On `earth-2` the replay of 12 hours of
  2026-11-20 was 39 MB: 29 MB the map it opens on, which 72 hours do not grow, and 10 MB its 75,000 events, so 72
  hours are about 90 MB, which the artifact zips.
- **`choose` prints the stories to render**, as a JSON array on the standard output, each with its number in the
  run and the story as the generator's `--story` takes it
  (`[{"pick":1,"story":{"front":3,"kind":"battle",…,"headline":"FRANCE VS TURKEY"}}]`,
  or `[]` on a quiet run or a full day): the workflow makes one render job of each. The log goes to the standard
  error, with each story of the editor's skipped and why, and each one chosen with its key. It needs
  the backend over ssh (`-ssh` or `CLICKPLANET_SSH`), whose [publishing module](publishing.md) says what was told and how much
  room each platform has left, and `ANTHROPIC_API_KEY`, the editor's.
  `-platforms` is `schedule`'s, so it counts the room of the platforms the clips will go to. `-summary` adds how the
  editor's call went, and what it cost, to that file (the workflow's step summary). Its standard output stays the
  picks alone.
- **`edit` tries the editor by hand on saved findings**, outside any run: `-count` clips (2), what was
  told read from the backend's publishing module when `CLICKPLANET_SSH` is set and nothing told otherwise. It prints the instructions and the
  run's JSON as the model would get them, their size (counted by the API's free `count_tokens` with a key, else
  guessed at 4 characters a token), then what the model chose, each story as `--story` takes it, each one skipped
  with why, and what it cost. **`-prompt` stops after the prompt and asks the model nothing.**
- **`schedule` sends every clip of the folder** (`clip-<n>.json` with its `clip-<n>.mp4` beside it) to the backend's
  [publishing module](publishing.md), over ssh, which posts it **as one post on every platform that takes it**
  (`-platforms`, default all: `tiktok,youtube`): room left in its day, its hours, on TikTok the run's best clip
  alone (below, "What each platform takes"), and a carousel on TikTok alone (below, "The lab"), and adds a table to the summary: a row for each clip on each platform, its time, and
  whether it is scheduled there, or one row for a clip held because every platform has posted its day or is out of
  its hours. It exits 1 when a platform did not take a clip, when the folder holds none, or when the summary cannot
  be written. **Platforms are
  independent**: a platform that refuses does not stop the others, and a clip refused does not stop the next one.
  **Then it tells the backend who each post names** ([`KeepAppearance`](clip-appearances.md), over ssh as `fetch`
  asks, `-ssh` or `CLICKPLANET_SSH`), the platforms that took it with it, so the game tells each player
  (`keep_appearances_usecase`, from `Report.Appearances`). The body goes on ssh's standard input: it holds the model's
  headline. One the backend refuses, or a run with no ssh host, is a warning (`log_keep_appearances`, counts and the
  post, never a name): the clip is out already.
  The workflow passes the repository variable `CLIPS_PLATFORMS` (Settings → Variables), so `tiktok` alone turns
  YouTube off with no commit; unset is every platform.
- **The posts' numbers are the server's**: the publishing module takes a snapshot a day of every post, the clips'
  among them, and keeps it beside what each post was (see [The posts' numbers](post-stats.md)). Until 2026-11-10 the
  job's `clips stats` took it, in a workflow of its own (`clips-stats.yml`), and sent it to the clips module over ssh.
- **`cmd/clips` is three stages, and `run` only names them**: parse, work, display (see [A command's `run` is a
  table of contents](command-run.md)). `main.go` holds no stage.
  - **`flags.Parse`** (`cmd/clips/internal/flags`) answers one typed `flags.Config`: the command, its files, and
    the job's `clips.Config` with `CLICKPLANET_SSH` and `ANTHROPIC_API_KEY` read into it, and `-platforms` checked by
    the domain (`clips.PlatformsOf`: each known, each once). No flag pointer leaves it.
    Flags and not `cpconfigs`: the job has a few settings and two secrets, and a workflow passes them on the
    command line.
  - **The work returns values and prints nothing**: `clips.Fetch`, `clips.Choose` (the stories, and how the editor's
    call went), `clips.Edit` (the editor's trial) and `clips.Schedule` (the `Report`), in
    `cmd/clips/internal/clips/job.go`, which wires the objects as a `module.go` does.
    A clip or a platform the service refused is in the report, not in the error: the error is for a run that
    could not be made at all.
  - **The display owns the output and says how it went** (`cmd/clips/internal/display`): `display.Picks`
    writes the array (the story is protojson of a `clips.v1.Pick`, through `clips.StoryJSON`), `display.Editorial` adds how the editor's call went to the summary,
    `display.Trial` prints `edit`'s, `display.Report` writes the table, to the summary file when one is named, and answers
    whether every clip is scheduled on each of its platforms. It does not turn that into an error: `schedule` in `main.go` decides, and
    exits 1 on `errUnsent`.
  - **The dispatch acts on `fetch`, `choose`, `schedule` and `edit`, and on nothing else**: any other command is
    `errUnknownCommand`, and nothing is fetched, printed, posted or kept.

**No experiment runs on the clips since 2026-11-05, and the code that ran them went on 2026-11-10.** `choose`
flipped a coin per experiment for each clip, the arm went with it to the generator (`--variants`) and into its record
(`ClipRecord.variants`, now `reserved`), and `schedule` checked it before posting: the arm was a coin, not a choice made
from the story, so the posts' numbers compared fair. The posts of then keep their arm in their record, which the
backoffice's table shows as `meta.record.clip.variants.*`.

- **`length` ran from 2026-10-24 to 2026-10-28**: `as-chosen`, the control, against `short`, the shortest a story of
  its kind plays (8.5s for a front, 10 with a day's podium). It was stopped by judgment, not on the numbers: an 8.5s
  clip is too short a format. Its posts keep their arm in their record. The teaser rolled when posting is an
  experiment of its own, at random and recorded (`teaser`), and the arms do not touch it.
- **`sound` ran from 2026-10-25 to 2026-11-05, per clip, even, on TikTok alone**: `anthem`, the control, against
  `trending`, a track of the top of TikTok's Commercial Music Library chart attached when the clip was posted, the
  anthem muted under it, and `fell-back`, a clip drawn for a track that went out with its anthem. **Stopped on the
  numbers**: from 2026-10-28 to 2026-11-04, 5 `anthem` and 10 `trending` TikToks had the same views (median 618 and
  595), completion (16%) and hold at 3s (51%), and the sound's page brought none of their views: the library's chart is
  music nobody searches for. Some of its tracks did not fit the game either (a horn of half a second, 1940s jazz).
  Its posts keep their arm in their record, the track in `post.sound` and the arm they went out in in
  `post.variants`, both fields now `reserved` in `clips.v1.PostFacts`; the code that attached a track went with it.
- **`editor` ran from 2026-10-24 to 2026-10-26, per run, even**: `rules`, the control, the run as before, against
  `model`, Claude Haiku choosing among the stories the rules let through and writing their headlines, and `fell-back`,
  a run drawn for the model that the rules made. **Stopped with the model the editor of every run**, on the owner's
  judgment that it does better, not on the numbers. The posts of those three days keep their arm in their record,
  which the analysis still reads.

**The lab, since 2026-11-20: one pick of a run may be an experiment's** (`posts/lab.go`, `posts/experiments/`; why,
and what each experiment tries, in the root's [The video lab](../../../docs/video-lab.md)). The clips as they are are
its control, and every post says which it is.

- **An experiment is a brief, embedded** (`experiments/briefs/<name>.md`): prose for the editor, of what to tell and
  how. `experiments.On` names the ones on, `Off` the ones that ran, whose briefs stay so what their posts were written
  to can be read; a test holds each name to a brief and each brief to a name. A commit turns one on or off. **`choose
  -lab off`** is the control alone, whatever is on: the workflow passes the repository variable `CLIPS_LAB` (Settings →
  Variables), as it does `CLIPS_PLATFORMS`, so the lab stops with no commit; unset is on.
- **A coin per run, before the editor reads anything** (`Lab.Slot`): the run's first pick is the lab's 2 times in 3,
  else its second, and the experiment is even among those on. TikTok takes the first pick alone, so 2 of its 3 posts a
  day are the lab's; YouTube takes both, so half of its posts were the control's until 2026-12-01 (below). A slot past
  the run's clips is none (a run of one clip rolls 2 for none), and one the seasonal stories take moves to the first
  they leave, or is none (`Findings.Offer`). The coin is the arm, never a choice made from the story: the arms compare
  fair, as the experiments of October did.
- **A carousel goes to TikTok alone, since 2026-12-01** (the owner's verdict: the root's [The video
  lab](../../../docs/video-lab.md), the lab's log). `Plan.PlatformsOf` gives a carousel TikTok alone, so the run's
  first pick alone, and YouTube posts none. **No lab pick is lost to it**: when the coin's slot, moved past the
  seasonal stories, is a carousel's, `choose` asks the publishing module's calendar whether TikTok takes a post now
  (`Plan.LabSlot`, with `PlanPost` as `schedule` asks it), and the slot is none when TikTok does not, so the control's
  next story takes the pick, as it takes a story's that does not hold: the second pick, which TikTok never takes, and
  the first out of TikTok's hours, on a day it posted, or on a run without TikTok. On a run whose carousel TikTok takes,
  YouTube posts the run's other pick alone. A slot of a clip of the globe asks nothing: its clip goes out on whichever
  platform takes it once rendered. A calendar that cannot be read fails the run, as a room that cannot be read does.
  **Known effect, not handled**: the calendar is asked before the render, so a run that chooses minutes before 20:00
  UTC and is rendered after it holds its carousel, and posts the other pick alone; GitHub starts a run 20 to 40
  minutes late, so only an 18:17 run started over an hour late does it.
- **The editor writes the lab's story apart**: the prompt's `lab` gives the experiment, its brief and its pick, and
  the answer's `lab`, beside `stories`, holds one story written to it, with two fields of its own: `hook`, big words
  over the clip's opening, and `language`, the code of the language its words are in. The instructions' "The lab"
  says the brief wins where it says otherwise than they do, and that an empty `lab` loses nothing.
- **Checked as every story is** (`Findings.tellable`), and more: its hook drawn as a headline is and never the
  headline, its language two or three letters (none is English). **The control speaks English and opens on no hook**:
  a story of `stories` that has either loses it.
- **At its slot, or the control's**: a lab story that holds takes its pick, and its key and headline go before the
  control's; one that does not is skipped with why (`the lab's call-to-arms: …`), and the control's next story takes
  the pick. A run with fewer stories than its slot tells it right after its last. The log says which
  (`the lab's experiment is told this run`, or `… had no story that holds, and its pick is the control's`), and so does
  the summary (`**Lab:** far-invasion at pick 1.`).
- **The experiment rides with the clip**: `Pick.experiment`, `hook` and `language` (English left out) go to the
  generator, which hands the experiment back in `Clip.experiment`, and the post keeps it in its record's
  `post.experiment`, `control` for every other (`PostSnapshot.Experiment`). The snapshot of the posts' numbers keeps it
  beside them, and the readout compares by it. A lab clip is a post like any other: its platforms, its words, its
  slot are the plan's and the calendar's.
- **`clips edit -experiment <name>`** tries a brief by hand at the run's first pick, an experiment on or off.
- **What it costs**: a brief of about 1,500 characters (about 400 tokens) in the prompt, one story more in the
  answer, and the thinking they take: from 2026-11-20 to 23 the one run with no lab answered in 3,926 tokens, the runs
  with one in 5,800 to 8,000 and more (below, "Claude Haiku 5.5"). About $0.0018 a run, $0.50 a month at 9 runs a day.

**The carousel, since 2026-11-20: an experiment drawn as photos, not a clip** (`posts/carousel.go`; why and what it
shows in the root's [The video lab](../../../docs/video-lab.md), "Photos, not a video").

- **An experiment has a format** (`Experiment.Format`): `globe-replay`, the clips', or `carousel`, named in
  `experiments.formats`. The carousel is an experiment of the lab like the others: its brief (`briefs/carousel.md`), its
  coin and its slot, `post.experiment` on its posts.
- **Its facts are the findings' three `lists`**, which the generator ranks (the frontend's
  [Clips](../../frontend/docs/clips.md), "`lists`"): `fight-the-most`, `far-from-home` and `biggest-empires`, 5
  entries each at most, the top first. The prompt holds them only when the run's lab is a carousel
  (`lists`, beside `lab.format`), and each carousel of `told` with its `list` and its `ranks`. The schema asks the lab's
  story as a carousel's: `list`, `hook`, the cover, and `ranks`, each a `code` and a `line`.
- **Checked against its list** (`Findings.carouselTellable`): a list of the three with 5 entries at least, its ranks the
  list's first 5 in its order, **its numbers never growing from the 1st to the 5th** (`Lists.measuresOf`: the km, the
  share, the tiles taken, the tiles lost left out since 2026-11-23; a far-from-home ranked by a measure its photos did not show went out 2026-11-23,
  12,300 · 13,200 · 10,000 · 15,600 · 9,700 KM), each line drawn as a headline is in 40 letters with no digit (the photo draws the list's
  number beside it), the cover drawn in 90, TikTok's title over photos. **A list whose 5 are the 5 of its last post**, in
  any order, is skipped with why (`the 5 of fight-the-most are the 5 of its last post`), and the control's next story takes
  the pick. That is the one rule of the design: a cover that says again a cover of the week is not refused. Its key is
  the list's 1st, `the world` and the angle `list`.
- **The pick carries `list`, `hook` and `ranks`** to the generator, which draws 7 photos and their slideshow, and
  writes the photos' files and the list in its `Clip` (`photos`, `list`); `Folder.Rendered` refuses a carousel with a
  photo missing beside it, or named out of its folder. Its record is `format: carousel` with a section of its own
  (`carousel`: the list, the codes of its ranks, its photos and the seconds of each).
- **The post keeps its list** (`carouselList`, at the top of its metadata, and the codes in its record, read back by
  `metadata.CarouselOf` for the next runs) and no `callToAction`, as it has none. Its words are below, "The words of
  each platform". **`schedule` posts a carousel on TikTok alone** (above, "The lab"): it uploads each photo once a run,
  as a JPEG, and gives them as TikTok's media in their order (publishing's `tiktok_photo_urls`, as promo's teasers
  do). **The slideshow is still the post's video**: the publishing module asks every post for one, and Zernio takes it
  as the post's media. Until 2026-12-01 it was the post on YouTube too.

**The war report, since 2026-11-25: an experiment a voice tells** (`narration/narrator.go`, `briefs/war-report.md`; why,
and what it is, in the root's [The video lab](../../../docs/video-lab.md), "The formats").

- **A narrated experiment** (`Experiment.Narrated`, named in `experiments.narrated`): a clip of the globe whose story
  the editor writes to its brief as any lab story's, then given what its voice says. A voice over a carousel is refused
  (`LabOf`).
- **The writer writes it in `choose`, after the editor** (`choose_clips_usecase.EditNarrated`): when the run's lab story
  is told and its experiment is narrated, `narration.Narrator` asks `claude_writer`, the bench's writer, for one script:
  the tone `storyteller` on Sonnet 5.5 (`narration.ReportTone`, `ReportModel`: the owner's sign-off of 2026-11-25), the
  story's facts as the editor read them (`claude_editor.FactsOf`, each side's `players` among them: "ten Turks against
  one Bulgarian"), the findings' `day` (the gamemaster's day in progress, which the generator reads from the turn
  `fetch -season` saves) and the episodes. Effort `high`, and a refusal served again by Anthropic's fallback, as on the
  bench.
- **History and memes are the writer's to use, now and then** (2026-11-26, the owner, after a school class of Turkish
  players took the Balkans from one Bulgarian): when the map repeats a real conquest, one sentence may call back to it
  ("About six hundred years ago, the Ottomans rolled through the Balkans"), and a country meme years old and still used
  may set the angle or the title, a swear with stars in the title alone, since Kokoro reads every letter of a line.
  Either side the joke fits, the winner too; never a war going on now, a joke about victims, the Nazis, a player's name,
  "Serbia Strong" or "Remove Kebab"; never two episodes in a row. It is all in `claude_writer/instructions.md`, and no
  code judges a joke: the bench only shows a star in a line (`Script.Tells`, "a star").
- **The episodes are what the voice said in the last 10 war reports posted, oldest first** (`narration.EpisodesOf`):
  each post's record keeps its clip's `narration.lines`, and the history `choose` reads for the editor gives them back
  (`metadata.SaidOf`, `Telling.Said`). There and not in a store of the job's: what Zernio holds is what was told, as
  for every story, so a war report never rendered or never posted is no episode, and the series costs no read more.
- **Checked before it is rendered** (`posts.ScriptOf`): its title in capitals, 86 letters at most (YouTube's title with
  the brand), each line on one line, one at least, and 80 words at most, the most a clip of 30 s says at Adam's 3.3
  words a second, 0.4 s before the voice and 2.9 s after it. **A writer that fails, refuses or writes what cannot be
  voiced gives no voice**: the run is edited again without the lab's story, so the control's next story takes its
  pick, and the lab's story is skipped with why (`the lab's war-report has no voice: …`), as a story that does not
  hold is. The run never fails for it.
- **The pick carries the script** (`Pick.script`: its title and its lines) to the render job, which says it before the
  clip is made (the frontend's [Clips](../../frontend/docs/clips.md), "A war report"). The generator writes its title as
  the clip's one teaser, named `writer`, so the caption opens on it and YouTube's title is it with the brand, and keeps
  what the voice said in the clip's record (`narration`: the lines, the voice, its pace and its seconds). The post is a
  lab post like any other, `experiment: war-report` in its record.
- **What it says**: the log has the writer's call (`the war report's writer wrote its voice`, or `… gave no voice,
  and the lab's pick is the control's`, with its tokens, its cost and why) and the story's `title` and `said`; the
  summary a line, `**Writer:** …`, with its cost.
- **What it costs**: one call a war report, about $0.03 on Sonnet at $2 and $10 a million tokens in and out
  (`claude_writer.SpendOf`), half of round 1's Opus scripts. Up to 3 a day, about $3 a month.
- **`clips edit -experiment war-report`** tries the editor and the writer by hand on saved findings: the script is in
  the story it prints.

**The war report in phases, since 2026-12-02: the war report told phase by phase, an experiment of its own**
(`war-report-phased`, `briefs/war-report-phased.md`; why, in the root's [The video lab](../../../docs/video-lab.md),
"The war report in phases"). Everything is the war report's but what follows.

- **Each front of the findings has its phases** (`Front.phases`, `posts.FrontPhase`): its stretches in time where one
  flag did most of the taking in one country, 4 at most, cut by the generator from the whole front (the frontend's
  [Clips](../../frontend/docs/clips.md), "A war report in phases"). The editor is not shown them.
- **The experiment is narrated and phased** (`posts.Experiment.Phased`, which `LabOf` refuses on an experiment no voice
  tells). Its brief asks for a front, and welcomes one fought back and forth, which the war report's keeps out.
- **The writer is told the story's front's phases** (`narration.Request.Phases`): after the story, as JSON, each with
  its number, its times in UTC, its leader, what it took, from whom, where, what it lost and who else took; after the
  tone, the phases' rules (`claude_writer/phases.md`). Its lines are objects, `{"phase": 1, "text": "..."}`. A story of
  no front with phases asks no writer (`narration.ErrNoPhases`).
- **The script tells every phase, in order** (`posts.PhasedScriptOf`): the first line phase 1, the last the front's
  last, each line the one before's phase or the next; empty lines dropped with their phase; else it cannot be voiced,
  and the pick goes to the control, as any script that cannot be voiced.
- **The pick carries the phase of each line** (`Script.phases`), and the render job passes them as `--phases 1,1,2,3`
  with the voice. The post records `experiment: war-report-phased`.

**`clips bench` is the war report's bench, since 2026-11-20** (`cmd/clips/internal/narration/`; why and how a round goes, in the
root's [The video lab](../../../docs/video-lab.md), "The war report's bench"). It posts nothing and asks no backend: a
run's findings, and `ANTHROPIC_API_KEY`.

- **The editor chooses the moment's stories** (`choose_clips_usecase.Edit` with `-stories` slots, the day won left out:
  a writer never words one), told at the findings' own time, as a run would have been.
- **The writer writes each in each tone with each model** (`narration/claude_writer`): its instructions
  (`instructions.md`, embedded, cached) hold what every tone keeps, then the tone's brief (`narration/tones/<name>.md`),
  then the story the editor chose and **its facts alone, as the editor read them** (`claude_editor.FactsOf`: its front,
  tour, place or saga with each side's `players` and `fighters`, the run's names, a saga's paths for its two flags), the season's day (`-day`) and the episodes
  before (none on the bench). It answers a title, the lines in the order said, and a note on its angle, by structured
  output, at effort `high` on every model so they compare on their writing; on Sonnet and Opus a refusal is served again
  by Anthropic's fallback (`fallbacks: "default"`). A script that fails is an entry with why; the round goes on.
- **The models**: Haiku 5.5, Sonnet 5.5 and Opus 5.5 (`-models haiku,sonnet,opus`, default opus), priced each at its
  rate (`claude_writer.SpendOf`).
- **`-out` is the round** (`display.Bench`): each story the editor chose, and each script with its id
  (`1-deadpan-opus`), its lines and what they say together, its words, its length at Adam's pace (about 200 words a minute, at 1.15 times Kokoro's),
  the turns in it that give a machine away ("history repeats itself" among them since 2026-11-26) and the signs a voice
  reads badly (`Script.Tells`: a dash, a digit, more than one exclamation mark, a star), and what it cost. It refuses none: whether it sounds like a person is the owner's ear to say.
- **The workflow** is `narration-bench.yml`, started by hand: the findings of a clips run (kept 30 days), `clips bench`
  in a job that runs no npm, then Kokoro's voice in one that holds no key (the frontend's
  [Clips](../../frontend/docs/clips.md), "The bench's voice").

**The editor: a model makes the run's stories from the findings, and writes every word of them** (`posts/editor.go`,
`posts/findings.go`, `posts/claude_editor/`; it picked and worded within hand-written rules from 2026-10-24, and
makes the stories since 2026-10-27). The renderer and its camera are as they were.

- **The generator measures, the editor judges, and the job checks that it is true.** The findings are everything the
  generator found, nothing decided: every front with who held and took what where, every flag taking across the
  world, every place and its holder, and the season's stories (the frontend's [Clips](../../frontend/docs/clips.md),
  "`--findings`"). `Findings.Offer` is what the editor is offered: all of it, how many clips the run makes (the
  budgets' count), the seasonal stories told first (`First`, a day won not told in the last 3 days, by its number),
  how many of the last 6 posts showed each flag, and **the posts of the season** (`Told`: from the history's start,
  4 weeks at most, the last 3 days when the run has no history), each with what its clip told when its record kept
  it (`TellingFacts`, read back by `metadata.FactsOf`: its kind, sides, place, line, the stretch it played and the
  key's flag's share of the place at its start and end). **A saga is a chapter, not a fact told once**: Brazil ruling
  South America for a week, then turning north, then losing half of it and taking it back are three posts, and the
  editor writes each from what the viewers already saw. On 2026-11-10 the owner turned down a check that told a reign
  at most twice: a flag's story crosses places and goes back and forth, and only the model can tell a new chapter
  from a repeat. **It keeps nothing from the editor.** `Findings.Edited` is the run as the editor tells it: the seasonal stories first, then the
  editor's stories in its order, each one **checked against the findings** (`Findings.Check`), with a headline that
  can be drawn and was not a headline of the last week or of this run, a teaser at least, a call that can be drawn,
  one story a key in the run, up to the count;
  every other is skipped with why (`Choice.Skipped`), in the log and `edit`'s output, and the run goes on with the
  next. The run's clips go out in that order (`Ranked`, by pick), and each post's `runPosition` records it.
- **A check is whether a story is true, never whether it is good**: a story of a front names a kind a front tells, an
  attacker that took tiles on it and in the place it names, flags it took from that lost tiles there, a rival only in
  a battle and one each side took from; a place of countries of the front, as many as it names, or a continent of theirs; a
  comeback by a flag at home there, a kickout by a flag that held the country when the front opened, a rout of a flag
  that held it then, a team only for a continent's flags on their own continent. A tour is by a flag that switched a
  landmass's painted flag somewhere (`FlippedByContinent`), since its camera shows nothing else from far: "BRAZIL IS
  TAKING OVER THE WORLD" of 2026-10-27 switched none, and showed flashes under Europe's flags. A place and a seasonal
  story only have to exist. A saga is told from a time of its history (`checkSaga`), about a flag that held a tenth of
  it after that time (a contender), against another or none, with no kind, look, place, team, flags taken from or
  fighters of its own: the generator plays it whole. A front and a place have a look the camera knows, `flags` or `dive` (`checkLook`). A
  headline is upper case once written (`headlineFrom`), 60 letters at most, starting with a letter or a digit (so
  `--story` never reads as a flag), only letters of any script, digits and `! ? ' ’ % : , . & -`.
  A teaser is upper case too (`teasersFrom`); one that says the headline, says another teaser again, or is over 86
  letters (the YouTube title keeps the brand after it) is left out, and a story with none left is skipped. The call is
  drawn as the headline is, in 30 letters at most, and the line, when there is one, in 60, as written. The call's
  flags are flags of the findings (`names`) or a continent's own, and the anthem one the generator has (`anthems`),
  or the story does not hold (`checkDrawn`).
  **Taste is the model's**: which front is a story, how fresh is fresh, how a feed varies, what a country is called
  are the instructions' to say, never a threshold here.
- **Why no rule chooses.** Until 2026-10-26 the generator decided what a front was a story of from thresholds (one
  country at 90%, at war at 25%, main share at 35%, a rout at half of 300 tiles), and this job skipped a key told in
  the last 3 days and held back a flag in 2 of the last 6 posts, counting the countries each post showed. That evening
  France and Turkey fought the biggest battle in weeks, France took all of India, and a Slovenian player swept three
  countries; the run of 20:28 posted "BRITTANY IS INVADING AUSTRALIA" and "SLOVAKIA IS SWALLOWING ANTARCTICA".
  "TURKEY VS FRANCE" was skipped as told already: "TURKEY KICKS ALGERIA OUT OF IRAN" of the day before had the same
  key, Turkey in the Middle East. "FRANCE VS TURKEY" and "FRANCE IS KICKING ALGERIA OUT OF INDIA" were passed over
  because France, fighting everywhere, was a bystander country in 3 of the last 6 posts. The rules were built for the
  week Palau was in half the clips, and locked out the dominant flag of the day exactly when it mattered. A rule is
  an if on a number, and every one met a case it was not written for; the model reads the same facts and the same
  last posts, and is told what each of those rules was for.
- **The seasonal stories are the one key check left**: a day won, or a country called up after it, is keyed by the
  day (`Round`), and the same key in a post of the last 3 days is the same story, so it is not told first again. The
  generator finds the day in every run whose window holds its cutoff, up to 6 of them.
- **One call a run, and only when there is something to decide** (`Offer.Open`: room left after the seasonal
  stories, and a front, a tour or a place found). A quiet run asks nothing.
- **No answer is a run of its seasonal stories alone**: no key, an API error, a refusal, an answer cut short or not
  JSON (`choose_clips_usecase.Edit`). The run is never failed for it, and the reason goes to the log (a warning, `the
  editor gave no answer, and the run is its seasonal stories alone`) and the summary. There is no other fallback: a
  run with no answer and no day won posts nothing, and the next run, 2 hours on, sees the same stories.
- **What it is sent** (`claude_editor.PromptOf`): the instructions, then the run's findings as compact JSON: `now`,
  `slots`, `toldFirst`, the `window`, `names`, `continents`, `anthems`, each front numbered from 1 with its stretch in hours, its
  countries and its flags (each with its `players` and `fighters`), each tour and each place numbered the same, each saga numbered the same with each reign
  numbered in it, its `days` held and its `conquestHours`, and its `contenders`; `paths`, each ruling flag's land at
  one list of times (`at`), in percent of each continent and of `the world`, a continent it never held 1% of left out;
  `told`, the season's posts with what each told (an older post with the countries it `shown`); and `shownLately`.
  On the season's first 9 days the prompt is about 34,000 tokens before the posts told, the sagas 74,000 characters
  of it and the paths 17,000. A post told is about 90 tokens, so 4 weeks of them (about 300) and longer paths should
  keep it near 75,000, under the 100,000 a call is billed 5 times over past: watch the run's tokens as a season grows. **The instructions are `claude_editor/instructions.md`, embedded**: prose on what the facts mean,
  what makes a story worth telling and a headline good, from the lessons of this section and of the frontend's.
  **Tuning that file is how the model's taste is shaped**; a change ships with the next commit, and the record's
  `generator` names the commit, so the analysis can tell the versions apart. **Cut before you add**: Haiku follows a
  short file better than a long one, so a lesson is one line with its example, and an old story goes once its rule is
  said. On 2026-11-09 the file went from 20,200 characters to 12,200: its dated stories went, and so did "the odd pair
  is the hook" and every "X VS Y FOR Z", which had made every battle "BULGARIA VS GERMANY FOR SAUDI ARABIA" and
  "BRAZIL VS HUNGARY FOR ITS OWN LAND", headlines a stranger to the game cannot read. It says instead that the viewer
  has never heard of the game, and that a headline says who does what to which place, the place on screen: "IRELAND
  TAKES NORTH AMERICA FROM BRAZIL" played Ireland taking Honduras and Guatemala, of a continent it already held.
  On 2026-11-10 "FRANCE TAKES ALGERIA FROM BULGARIA" told France ending with 41% of Algeria, under Bulgaria's painted
  flag: "true whole" was too vague for the model, which also had TAKES in its list of simple verbs with no condition.
  The file now splits the verbs: one of who has the place needs its flag to hold most of it when the clip ends, and
  with less the headline says what the flag did (INVADES, STORMS). The same day "BULGARIA STORMS EUROPE FROM GERMANY"
  told Bulgaria taking four Balkan countries whole, as a counter of 1,588 of Europe's 40,225 tiles: the model named the
  continent the facts measure by (`flippedByContinent`) and gave STORMS a FROM. The file now says the facts'
  continents are not names for a headline, takes that clip as its example in place of Ireland's, and gives each verb
  its shape.
- **What it answers** (`answerSchema`): `why`, then `stories`, best first, then `lab`, the lab's story when the run
  has one (above, "The lab"), each with its `front`, `tour`, `place` or
  `saga` (the others 0), for a saga its `since` (when its clip starts, a time; empty for the others), `attacker` and
  `rival`, and for a front its `kind`, `attacker`,
  `rival`, `takenFrom`, `countries` or `continent`, `team`,
  for every story its `headline`, `teasers`, `line`, `call`, `callFlags`, `anthem` and `fighters`, and for a front or
  a place its `look`: `flags`, the camera back out of the tiles halfway so the painted flags switch on screen, for a
  steamroll, or `dive`, back out at the end, for a fight seen tile by tile; empty for a tour and a saga, whose cameras
  stay out.
  It reads each flag's and each place's `flippedByContinent` for it: the tiles of the landmasses whose painted flag
  switched to it. A seasonal story is not its to answer: one it does is skipped.
- **Every editorial choice is the model's, never a rule's** (2026-10-28): the headline, the teasers, the line, the
  call and its flags, the anthem, the look. Until then the generator wrote all but the headline from branches on the
  story, and the caption opened with one of its two teasers per kind: every rout outside the loser's home could be
  "GENERATIONAL DOWNFALL OF X", so a YouTube Short of China losing Finland, most of the little it held, was titled
  "GENERATIONAL DOWNFALL OF CHINA". The look was a threshold on the landmasses that switched (the frontend's
  [Clips](../../frontend/docs/clips.md)). The model writes them from the same facts; the `Pick` carries them to the
  render, which draws them, plays the look, and puts the teasers in the `Clip`. Only a day won and a call-up keep the
  generator's own, since no editor writes them: their own words, and a dive. From 2026-11-12 to 2026-11-26 the editor
  left `anthem` empty on 2 of 120 clips whose anthems we had, and a YouTube Short gets no other sound: the
  instructions now say every story has one, the attacker's for two flags at war, and no code fills it in. Since
  2026-11-26 one teaser of a story may call back to a real conquest the map repeats or to a country meme ("TURKEY
  TAKES THE BALKANS LIKE THE OTTOMANS DID"), with the war report's limits (above, "The war report"), and most runs have
  none; the headline stays plain. A teaser is never drawn, so its stars pass.
- **The editor chooses the players a clip names** (2026-10-28): each flag of a front, each tour and each place's
  holder comes with its top fighters of the cast (`Fighter`: number, name, tiles taken; the frontend's
  [Clips](../../frontend/docs/clips.md)) and, since 2026-11-26, how many players of the cast took for it there
  (`players`; a guest is in no cast, so there may be more), and each story answers the numbers to name (`Story.Fighters`, the generator's
  `Pick.fighters`). The count is a fact for the words ("ten Turks against one Bulgarian"), never a name, and no check
  reads it. **A check holds them to the story's sides** (`checkFighters`: a fighter of its attacker, its rival
  or a flag it took from, of a tour's flag or of a place's holder, each once; none for a seasonal story), never to
  taste. **Which names may be shown is not the editor's call**: the cast holds none that TikTok and YouTube forbid,
  since a judge of its own screens them first ([The names a post may show](clip-name-verdicts.md)). Until 2026-11-09
  the editor's instructions asked it to leave such names out, and it named an Irish player called after the IRA. A
  name is never in the words it writes, and the log never prints one.
- **Claude Haiku 5.5** (`claude-haiku-5-5`), through Anthropic's Go SDK: adaptive thinking at effort `medium`,
  `max_tokens` 16,000, the answer held to the schema by structured outputs, 2 minutes and one retry. **A refusal is the
  end of it**: Haiku has no fallback model on the server, so `stop_reason: "refusal"` (with its category) is no answer
  like any other failure.
- **The cap holds the thinking too.** It was 8,000 until 2026-11-23: from 2026-11-20 10:00 to 2026-11-23 08:30 UTC, 17
  of 27 runs stopped on `max_tokens` at 8,000, and posted no story (on 2026-11-22, none on TikTok and 5 on YouTube).
  The lab's story made the answer longer: the one run with no lab used 3,926 tokens, the runs with one that held 5,800
  to 7,900. Its words are short, a `why` of a sentence or two and 3 or 4 stories: the rest is thinking, which is left
  as it is. Those calls ran at about 200 tokens a second, so 16,000 is about 80 seconds, inside the 2 minutes. A cap
  past about 22,000 needs a longer timeout.
- **What it costs, said every run**: the call's tokens (in, written to the cache, read from it, out) and their price
  at $0.10 and $0.50 a million in and out (5 times both past 100K tokens of prompt, a cache write 1.25 times the
  input, a read 0.1 times) go to the log and the summary (`posts.Spend`, `claude_editor.SpendOf`). From 2026-11-20
  to 23 a call was 35,000 to 55,000 tokens in and up to 8,000 out, about $0.0095: 9 runs a day is about $2.60 a month.
  The cap of 16,000 adds at most 8,000 tokens out, $0.004 a run, $1.10 a month, where the owner's ceiling for all AI
  calls is $10.
- **The instructions are marked for caching** (`cache_control` on the system prompt), as the owner asked. **No run
  reads it back today**: a cache entry lives 5 minutes (an hour at most) and runs are 2 hours apart, so each call
  writes it again, about $0.00004 more a call. It pays once a call follows another within minutes (`clips edit`
  tried twice, or more calls a run).
- **The key is a secret of the `choose` job alone** (`ANTHROPIC_API_KEY`), the editor's and the war report's writer's,
  which runs no npm, as the VPS's key.
  An error never carries the request (`cpanthropic.Redacted`): the SDK's error dumps its headers, and the logs of a
  public repo are public. **The story is the model's text**: the render job passes it through the environment,
  never into the script.
- **The client is built in `job.go` and handed to the editor and the war report's writer** (`writersOf`), as `job.go`
  builds every other dependency: `cpanthropic.NewClient` makes it from `Config.Anthropic`, and `claude_editor.New(client,
  model)` and `claude_writer.New(client)` never make one of their own. The editor keeps only what is its own on each
  request: 2 minutes and one retry. **No key is an editor and a writer of their own, chosen there**:
  `claude_editor.Unkeyed` and `claude_writer.Unkeyed` send nothing and answer `cpanthropic.ErrNoKey`, so every run says
  why.
- **Tests never call the API**: the use case runs a fake `Editor`, and `claude_editor` a client pointed at a fake
  Messages API on `httptest` (`cpanthropic.Config.BaseURL`), which pins the request whole: the cached instructions,
  the schema, the prompt.

**`cmd/clips/internal/replays/` is the fetch**, a concept of its own beside `posts`:

- **`Request.Window(now)`** is which stretch: `Span` back from `Until`, or from now when no end is asked for. A
  span of nothing or less is refused before anything is asked of the backend.
- **`ssh_replay_source` runs the `ssh` program**, as the operator does by hand (`deploy/vps/README.md`, "Get a
  replay for a clip"): `ssh -- <host> "cd … && docker compose exec -T backend wget … GetReplay"`. Not an SSH
  library: the program brings the agent, the config and the known hosts of whoever runs it, a laptop or the
  workflow. **`--` ends ssh's options**, so a host that starts with a dash is a host and never
  `-oProxyCommand=…`. The body is two times the adapter formats itself, so nothing a shell reads goes between
  its single quotes.
- **What comes back is checked before it is kept**: it has to read as a `planet.v1.GetReplayResponse` with its
  window, unknown fields dropped. A 502 page or an empty answer fails the fetch here, not three jobs later in a
  browser. The file holds the answer byte for byte, never a re-encoding: the generator reads the backend's JSON.
- **An ssh that fails says what it complained of** (`Permission denied (publickey)`), from its standard error.
  In the workflow the host is a secret, which Actions masks in the log.
- **The turn and the round are asked the same way, of the public listener** (`127.0.0.1:8080` in the container),
  and checked the same: the turn has to read as a `gamemaster.v1.GetTurnResponse` (`{}` for a body), the round as a
  `scoring.v1.GetRoundResponse` of the round asked (`{"roundId":…}`). A round id holds only letters, digits, dashes
  and slashes (`replays.RoundIDOf`), so nothing a shell reads goes between the single quotes. `fetch_turn_usecase`
  keeps the turn, and `log_fetch_turn` logs the moment debriefed ("0.20", "0.battle.2"; a season's end as its `finale_battle`, "0.battle.3", or "0.finale" with none) and the finale,
  or warns that the turn is left out: `clips.Fetch` goes on without it, and without the round. `fetch_round_usecase`
  and `log_fetch_round` do the same for the round.
- Its test runs a fake `ssh`, a shell script that keeps its arguments. No test runs the real one.

**`cmd/clips/internal/posts/` is the domain of the rest**, with no file, no HTTP and no clock of its own:

- **`Findings`, `Story` and `Choice`** are above: what the generator found, what the editor made of it, and the run.
  `generator_output.FindingsFile` reads the generator's `clips.v1.Findings` (`protojson`, unknown fields dropped, so
  the generator can add one first), and refuses a seasonal story with no day; `generator_output.StoryJSON` writes a
  story as `clips.v1.Pick` for the generator.
- **2 a run, every 2 hours, within a daily budget per platform** (2026-10-24, from 6 a run twice a day). A story's
  stretch ended 10 to 20 hours before its post then: up to 12 hours waiting for the run, 4 for the review, and up to
  10 more for the sixth clip's turn. Now a story waits for the next run (an hour on average, plus GitHub starting a
  scheduled run 20 to 40 minutes late, as the runs of Oct 22–24 did), its render (10 to 35 minutes) and 5 minutes of
  lead: **2 to 3 hours**, and an hour more for the second clip of a run. Replayed over Oct 14–17, a 12-hour window held 5
  to 11 stories of different keys, so 2 every 2 hours is not short of stories; a quiet run posts nothing.
  - **What each platform takes is the publishing module's calendar** (`calendar.Default`, see
    [Publishing](publishing.md)), which every job that posts keeps; the job decides only that TikTok takes a run's
    best clip alone (`bestOnly` in `job.go`, `posts.Plan.BestOnly`), and that a carousel goes to TikTok alone. **YouTube: 12 posts in a trailing 24 hours, from
    07:00 to 23:00 UTC, every clip of a run.** **TikTok: 3, the best clip of a run alone, from 14:00 to 20:00 UTC**:
    after school across Europe, 16:00 to 22:00 in Paris in winter, 15:00 to 21:00 in London, 17:00 to 23:00 in
    Istanbul.
  - **Why no YouTube post at night** (2026-10-30): until then YouTube took a post at any hour, and many went out
    between 23:00 and 07:00 UTC, while Europe sleeps. The owner holds that a Short posted then does worse; it is not
    measured. 07:00 to 23:00 UTC is 08:00 to 00:00 in Paris in winter.
  - **Why 12 on YouTube** (2026-10-28): it was 8 from 2026-10-24, on the belief that a channel uploads about 10 a day.
    YouTube publishes no daily number. The channel took 11 on 2026-10-21 and refused none, and its views per clip
    stayed about 1,000 at 5 to 11 a day (Oct 18–26). At 8, every run past the 8th of a trailing day logged `every
    platform has posted its day already` and posted nothing: YouTube went from 9 to 11 a day to 5 to 7, about 5,000
    views a day fewer, while new players come from them. An upload YouTube refuses fails its target, and the next
    run's history says so (`a post of the last week was refused`).
  - **Why so few on TikTok** (2026-10-28): until then it took 14, every clip, at any hour. Its views per clip fell
    from about 600 to about 15 on 2026-10-19, the day the job reached 10 to 13 posts a day there, and stayed there.
    The Zernio posts of Oct 13–17, at about 4 a day, had 285 to 636, so posting through Zernio is not the cause, and
    YouTube kept about 1,000 a clip at the same pace. TikTok viewers bring more players too: the day of 2.4k TikTok
    views (Oct 24) brought 53 new players, a normal day of 12k YouTube views about 28.
  - **So a day is 3 TikTok posts at most**: the best of the runs of 14:17, 16:17 and 18:17, out at about 15:00, 17:00
    and 19:00. The trailing day makes it 2 on some days, as a post of yesterday at 15:05 still counts at 14:58. A post
    made by hand takes one of the 3. TikTok itself holds a video over 15 a trailing day, and Zernio moves it to when
    the oldest leaves the window rather than refuse it.
  - **A platform out of its hours is left out of the post, never waited for** (the module's `PlanPost`): the clip
    goes out on the others at once. A platform left out no longer holds the post back, so its time is found again
    without it: a TikTok post by hand at 19:30 does not push a YouTube post to 20:30. The hours are UTC, so they move
    an hour against Europe's clocks in summer.
  - **What counts is Zernio's post list, as the publishing module reads it**: every post on the platform in the
    trailing day, **made by hand or not**, and every one still to go out, at the platform's own time. **A room that
    cannot be read fails the run**, rather than post over the cap. **A new post counts in every trailing day that
    holds it**: its own, and the one that ends with each post still to come within a day after it, so a post today
    never takes the room of one scheduled for tomorrow. How, in [Publishing](publishing.md), "The calendar".
  - **Known effect, not handled**: YouTube's budget is spent as the news comes, so a busy morning can fill the day, and once
    it is full a slot frees when yesterday's post leaves the window, so the posting hours follow yesterday's. The run
    of 2026-10-26 16:31 had the war of the day in its findings and no room. The run that gets the slot still tells
    the freshest story it has.
  - **`choose` makes as many clips as the platform with the most room takes** (`Plan.Clips`, of the module's
    `GetRoom`), so a clip goes to
    every platform that still has room, and a clip nobody has room for is never rendered. A platform that takes the
    best alone takes one. It counts no hours: a clip's time is known once it is rendered, so a run on TikTok alone out
    of its hours renders a clip and holds it. **No run is started at night** (the workflow's cron, 06:17 to 22:17
    UTC), as no platform posts then. The run of 06:17 can still be rendered before 07:00, and the second clip of
    22:17 goes out after 23:00: both are held. `schedule` asks the module
    for each clip's slot, which leaves a full platform out of the post; a clip with no platform left is held (`Report.WithHeld`), and so is a
    carousel past a run's first place, which no platform takes, with no calendar asked: in the
    report, not a failure, and its story untold for a later run. Between the two only a post made by hand can fill a day.
  - **A full day says so**: `choose` logs `every platform has posted its day already` rather than that no story was
    told (`Choice.Room`).
- **What was told is Zernio's post list, not a table of ours**: each post keeps its key and its story's countries in
  its `metadata` (`posts/metadata`: `storyFlag`, `storyContinent`, `storyCountries`, and `storyAngle` and
  `storyRound` when it has them, never published; a post with none is of what a flag did), which the publishing module
  keeps on Zernio as the job gives it, and `choose` asks the module for the posts of the last 4 weeks (`ListPosts`,
  `ToldSince`, `ssh_publishing.Told`; a headline is checked against the last week of them, and the editor reads the
  season's), on every platform: one Zernio post is one clip, whatever accounts it goes to, and
  the key is on the post (the module reads from the day of `since`, so the domain filters to the hour). So a clip cancelled in the dashboard still
  counts as told, nothing can disagree with what Zernio holds, and a post made by hand, with no key, counts for
  nothing. **A history that cannot be read fails the run**, rather than tell a story twice.
- **Each post also keeps what it was, to be set beside its numbers**, under one key of its Zernio `metadata`,
  `record` (`posts/metadata`): the publishing module's daily snapshot keeps it beside the post's TikTok and YouTube
  analytics (see [The posts' numbers](post-stats.md)), to learn what makes a clip do well. **It records and
  decides nothing**: the dice are rolled in the same order as before, so the captions, the times and the order are what they were, and the tests pin the metadata whole (`metadata_test.go`).
  - **It is one document, a `clips.v1.PostRecord` as protojson writes it**, not keys of Zernio's top level: its
    shape is the proto's and it grows there, with nothing to move in Zernio. `schema` names the message it is,
    `clips.v1.PostRecord`; a change that is not additive is a new message under a new name, so a reader always knows
    what it holds. `clip` is what the generator wrote (`clips.v1.ClipRecord`: its format, its commit, what every
    format has, its format's own section; the frontend's [Clips](../../frontend/docs/clips.md)), kept as written
    (`posts.ClipRecord`, which the job never reads); absent for a clip written before the generator kept one. `post`
    is what this job made of the clip: `teaser`, the name of the teaser rolled (`editor` for the model's,
    `takes-the-day` for the generator's own; `unnamed` for a clip whose teasers have none), `callToAction`, `scheduledAt` (the slot the publishing module planned: the dashboard can move
    the post, this does not move), and `runPosition` and `runSize`, its place in its run from 1 and how many it has. **How fresh a
    story was** is `scheduledAt` minus the clip's `globe.storyEndedAt`, when the stretch it plays ends, which the
    generator writes.
  - **Every code in it is a word that says what it means; a number is a quantity.** The flat columns of a table are
    the reader's to make, not the document's.
  - The story's key, its countries and the call to act stay where they were, as keys of their own: `choose` reads
    them from a week of posts already out. A record that is not a `ClipRecord` fails the post before its video is
    uploaded. Zernio's `metadata` takes any JSON object and states no size, but for three keys of its own
    (`usageCounted`, `usageRefunded`, `hidden`). Posts made before the record have none, and none is filled in after.
- **`Plan` is what a run asks**: the platforms of each clip (`PlatformsOf`: all of them, but TikTok, which takes the
  best alone, for the first only, and TikTok alone for a carousel), the lab's slot a carousel keeps (`LabSlot`, above,
  "The lab"), and how many clips a run makes (`Clips`). It rolls each post's words too (`Plan.Post`: `Dice`,
  `SystemDice`), so no post exists without them. **When it goes out is the publishing module's** (2026-11-09):
  `schedule` plans each clip once the one before it is sent, best first (`Ranked`), and the module's `PlanPost` gives
  its slot (`Post.At`): **on every platform with room left in its day, as soon as it can**, the 5-minute lead on, on a
  whole minute, and **an hour from every post on each of its platforms, before it or after it**,
  whoever made it (see [Publishing](publishing.md)). The post just sent is in the module's calendar, so a wait that
  moved a post later moves the next one too, and a clip refused takes no place, so the next one goes in it. **A
  platform is a `Platform`** (`tiktok`, `youtube`), and `PlatformsOf` is the only way from a name to one: each known,
  each once.
  - **Why an hour between two posts on a platform.** Without one, a run 2 hours after the last would post on top of
    the second clip of that run, which goes out an hour after its first, and two clips minutes apart split the first
    hour of reach that both TikTok and YouTube judge a Short on, among the same followers. An hour lets each have
    its first hour alone. It still fits the cadence: a run's 2 clips go out an hour apart, both before the next run
    renders, so nothing queues from run to run. 2 hours would push the second clip of every run past the next run's
    first, and 12 posts at most a day was already more than the budget.
  - **A post scheduled ahead is a reservation** (2026-11-09). Until then a post went a `Spacing` after the latest
    post of the feed, and the feed holds the posts still to come: one scheduled by hand for tomorrow at 18:00 held a
    clip rendered today at 14:52 until tomorrow at 19:00, on both platforms, and every clip after it too. Every post
    still to come also counted against today's cap, however far ahead it was. A battle's teaser, scheduled a day
    ahead, would have done both. Now a post goes before one scheduled ahead when the gap keeps the spacing on both
    sides and the trailing days around it leave room (the publishing module's `calendar_test.go`,
    `TestAPostScheduledAheadHoldsBackNoSlotBeforeIt`).
  - **Timing**: the run of 12:17 UTC, started by GitHub at 12:34 and rendered at 12:53, posts its first clip at
    12:58 and its second at 13:58; the run of 14:17, rendered at 14:52, posts at 14:58, an hour after 13:58, then at 15:58.
- **The words of each platform are written here**, from what the generator gives (its teasers, the countries with
  their hashtags, the continent's, the music's credit), since the platform is the job's business. One teaser and
  one call per post, the same on every platform. **TikTok's caption** (`caption.go`):
  ```
  ITALY RETAKES ITS LAND FROM PORTUGAL | CLICKPLANET
  Play for free 👉 https://clickplanet.lol/t
  #clickplanet #rplace #wplace #pixelwar #map #geographygame #conquestgame #videogame #clickergame #viral #europe #italy #portugal #portugaltiktok🇵🇹
  ```
  **A clip that names players says them on the line after its teaser** (`fightersLine`), each with its side's flag
  emoji: `⚔️ Top fighters: BraveFox42 🇫🇷, Ankara55 🇹🇷`, so a player searching their name finds the clip; YouTube's
  description opens with it. A clip that names nobody has no such line.
  A teaser and a call to act are picked at random, the call from `callsToAction`, and **the call's id is kept in
  the post's metadata** (`callToAction`), so the calls can be compared on the posts' numbers. A caption
  link cannot be clicked on TikTok, so a call is compared by how its posts do, not by visits. The music's credit,
  when its licence asks for one, comes before the tags. Then the game's tags, the continent's, each country's, and
  one TikTok community tag for the flag the clip is about (`#usatiktok🇺🇸`; an ISO private-use code such as `xk`
  has no flag emoji).
- **A carousel's words are a question, the address once and the tags**, with no call to play (`carouselQuestion`): its
  cover is TikTok's title over the photos. Since it goes to TikTok alone (2026-12-01) it has no YouTube words of its
  own.
  ```
  THE 5 COUNTRIES THAT FIGHT THE MOST                           (TikTok's title)
  Where is your country? 👇
  https://clickplanet.lol/t
  #clickplanet #rplace #wplace #pixelwar #map #geographygame #conquestgame #videogame #clickergame #viral #turkey #bulgaria #ireland #uk #canada #turkeytiktok🇹🇷
  ```
- **YouTube's words** (`youtube.go`) are a title, a description and tags, within YouTube's limits:
  ```
  ITALY RETAKES ITS LAND FROM PORTUGAL | CLICKPLANET

  Play for free 👉 https://clickplanet.lol/y
  #clickplanet #rplace #wplace #pixelwar #map #geographygame #conquestgame #videogame #clickergame #viral #europe #italy #portugal
  ```
  The title is the teaser and the brand, 100 characters at most: the teaser alone when both do not fit, cut with
  `…` when it does not either. The description is the call, the music's credit and the hashtags, **60 at most**:
  past that YouTube ignores every hashtag of the video. The tags are the same words with no `#`, the first that fit
  in 500 characters with a comma between two, as YouTube counts them. **No `#Shorts`**: a vertical video of 3
  minutes or less is a Short by itself. No TikTok community tag either. **The link is `/y`**, so an account
  made by a browser that came by it is counted as YouTube's (see [Arrivals](arrivals.md)); **TikTok's is `/t`**:
  nobody can click it there, so it is one letter to type. Descriptions posted before Nov 20 2026 say `?s=yt`, which
  still counts.
- **No review, and nothing sent for a time already past** (2026-10-24). The review was 4 hours to cancel a clip in
  the dashboard before its time, and nobody did, so it went, and its `-review` flag on 2026-11-10. **A post goes out 5 minutes
  ahead** at the soonest, not now: the publishing module's lead (see [Publishing](publishing.md)). **Each try plans
  the slot again** (`Sender.Send`), so a wait never sends a post at a time already past or crowded: later, never
  sooner. `Sender.Send` answers the post as it was sent, at its slot, which the report reads, or that it was held.
- **`Sender` tries again only when the module is busy or the slot was taken**: an adapter answers a `*BusyError` for
  "not now" (Zernio's rate limit, a server error, no answer, or an ssh that fails while the backend restarts) and
  any other error for "no" (a refused caption, a wrong key). `Backoff` waits 1, 5 then 15 minutes, or as long as the
  service said when that is longer; a service that asks for longer than the longest wait fails the post at once. **A
  slot taken** (`ErrTaken`: another post took its room or its spacing since it was planned) is planned again at once,
  3 times in a row at most. `Pause` is the wait, so a test takes no time (`RecordedPause` moves the fixed clock
  instead).
- **`Planner` is the module's calendar and `Service` its post, one try**: `Slot(ctx, platforms)` and
  `Schedule(ctx, post) (Scheduled, error)`, at the post's slot, on each of its platforms that takes it, and a post
  scheduled twice is one post there. `Scheduled` is the post's id and each platform it is not on, with why
  (`Refused`); the error is a post made on no platform.
- `Clip` and `Post` have no getter: an adapter reads `TakeSnapshot()`, and a `ClipSnapshot` the generator left a
  part out of does not `Restore()`. `Report` is what became of each clip on each platform, for the display and the
  log; `Complete()` is whether every one is a post on all its platforms.

**`posts/ssh_publishing/` is the one package of the job that posts** (2026-11-09): the server's
[publishing module](publishing.md), asked over ssh on the console listener as `fetch` asks for a replay, its body on
ssh's standard input. Until then the job held the Zernio key and its own copy of the calendar; the server holds both
now, so the clips and the battle teasers to come keep one calendar, and the posting service's details (its targets,
its settings, the one connected account of each platform, what is busy) are the module's.

- **Its calls**: `GetRoom` for `choose`'s count, `ListPosts` for what was told, and for each clip
  `CreateMediaUpload` once, then `PlanPost` and `SchedulePost` on each try.
- **The video goes straight to Zernio's storage**: `CreateMediaUpload` answers a link the server signs with the key,
  and the job `PUT`s the file there, with no key; no byte of it passes through the server. **Once a run per video**,
  however many times its post is tried (`Service.upload`).
- **`Idempotency-Key` is the SHA-256 of the video**, so a run made again, or a try after a timeout, is the same post
  on Zernio and not a second one. Zernio matches on the key alone, so a try at another slot is still the same post.
- **What became of a post is the module's answer**, not an error: `scheduled` with each platform that refused it,
  `busy` with Zernio's wait (`*BusyError`), `taken` (`posts.ErrTaken`) or `failed` with why. **busybox's `wget` in the
  backend's container prints nothing of a call it refuses**: a Connect error reaches the job as `server returned
  error: HTTP/1.1 400 Bad Request`, which is why the module answers a post's outcomes in the body.
- **An ssh that fails to plan or to post is busy**: the backend may be restarting for a deploy, so the sender waits.
  One that fails to read the room or the history fails the run, rather than post over the cap or tell a story twice.
- **An error never carries the upload's URL**: the address is a credential for an hour, and Go's `url.Error` prints
  it, so the adapter keeps the cause and drops the address; a test pins it.
- **A post a platform refuses at its time is seen by the next run**, about 2 hours after its own ended: the history
  `choose` reads holds each post's state and each platform's error, and `log_history` logs every post of the last
  week, a refused one as a warning with why (`a post of the last week was refused … failure="tiktok: …"`).
- Its tests run a fake `ssh`, a shell script that keeps its arguments and its standard input and answers each call in
  turn, and the storage on `httptest`.

**Zernio was chosen 2026-10-12 over upload-post**: its free tier has TikTok and the whole API, posts are unlimited,
and the first two accounts are free. **No Instagram for now** (2026-10-17): a third account is 6 USD a month.

- **The HTTP client is generated, not written, and lives in `shared/cpzernio`** with all that makes it, for the
  server's publishing module, its posts and its snapshot's `stats/zernio_source`: `client.gen.go`, by oapi-codegen (pinned in the
  `Makefile`) from Zernio's own OpenAPI document, vendored beside it as `openapi.json`. `make zernio-spec` fetches the
  document Zernio builds its SDKs from, `make zernio` generates. `oapi-codegen.yaml` names the operations called
  (`include-operation-ids`): four to post, and `getAnalytics`, `getYouTubeVideoRetention` and
  `listTikTokCommercialMusic` for the snapshot. So the client holds those and the types they reach, not the 631 paths
  of the document; `overlay.yaml` drops its webhooks. **An operation not named there is not in the client**: a new
  call is a line there and `make zernio`.
- **Not Zernio's official Go SDK** (`github.com/zernio-dev/zernio-go`, looked at on 2026-10-13, v0.1.969). It is
  alive: a bot regenerates it from the same document several times a day, and its one maintainer fixed a
  critical bug in a day. But **it refuses any answer with a field it does not know** (`DisallowUnknownFields` in
  the generated models), and Zernio ships its API several times a day. Run against a fake: `ListAccounts` fails
  on one added field, and `CreatePost` fails on the 201 of the document's own example, **after the post was
  made**, the bug its issue 4 reported in August. A pinned version breaks when the API grows; ours ignores what
  it does not know, and tests pin that (`…FieldsAddedLater…`). It is also 36 MB of Go in one package.

**What became of each post is the publishing module's** since 2026-11-10: its snapshot a day of every post's numbers,
with the post's `record` beside them, in the server (see [The posts' numbers](post-stats.md)). The job reads none of
it, and holds no Zernio key.

`posts/generator_output/` reads the generator's files (`protojson`, unknown fields dropped, so the generator can
add one first), and both use cases log in a decorator
(`log_choose_clips`, `log_schedule_clips`), as do the service (`log_service`: each try the service did not take,
which is what explains a step that waited 20 minutes) and the history (`log_history`: how each post of the last week
went).
