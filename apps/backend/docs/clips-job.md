# The clips job (`cmd/clips`)

Every 2 hours from 06:17 to 22:17 UTC, `.github/workflows/clips.yml` makes the best clips of the last hours and posts
them on TikTok and YouTube Shorts. The generator needs a browser, so it stays in the frontend (its
[Clips](../../frontend/docs/clips.md)). Everything else is here: the fetch, the editor, the words of each post, the
posting and the retries. The two meet in files of `proto/clips/v1/clips.proto`: `Findings` (what the generator
measured), `Pick` (the story to render) and `Clip` (what it rendered).

## The run

- **The job reaches production only over ssh, with the `ssh` program, not an SSH library.** The program brings the
  agent, config and known hosts of whoever runs it, a laptop or the workflow. `--` ends ssh's options, so a host that
  starts with a dash is never read as `-oProxyCommand=…`. The adapter formats every body itself, so nothing a shell
  reads goes between its single quotes (a round id holds only letters, digits, dashes and slashes).
- **Before fetching, wait up to 90 seconds for clashes to finish.** The job uses the deploy's count of locking,
  locked and playing clashes. A timeout or a failed check lets the job proceed. A fresh clash can still start.
  Reserve the rest of the workflow's ten minutes for compiling, reading and uploading.
- **Join large reads on the runner.** Use the binary Connect streams `StreamReplay`, `StreamCast` and
  `StreamMapHistory` over the backend container's loopback ports. Each ssh invocation runs a fixed `nc` command.
  Keep its input open until the HTTP response ends. Closing it after the request cancels the handler, and
  waiting for the process to exit before closing it can hang. Only a missing procedure before the first message
  falls back to the old calls. A broken stream never yields a file. See [The ledger's reads](planet-module.md#the-ledgers-reads)
  and [The cast](clip-appearances.md#the-cast-and-the-appearances).
- **On an older backend, slice the replay.** Encoding 1.3 million replay events
  at once added over a GiB of Go heap in a local test. Two hours added about 55 MiB. Ask oldest first before
  retention moves, one slice at a time with a short pause. Each slice includes its start and excludes its end.
  Keep the first opening and count an arena spanning a cut once. A reset or board switch can refuse the early
  slices. Only a later answer that explicitly moves the start forward proves those slices were outside the replay.
- **On an older backend, history has at most three slices.** Each query reads from the last reset to reconstruct its opening.
  More cuts would multiply that work. Keep the delta at each shared hour unless a new board starts there, and add
  hits by era and tile. A cast needs one call because each call creates its own id and numbers players afresh.
- **Check each answer before keeping the file.** A failed slice must never leave the generator a partial replay.
- **The replay covers 72 hours, but stories are searched in the last 12.** 72 hours is all the ledger keeps, and the
  carousel's fight-the-most list counts 3 days. A clip is news, so the generator searches the last 12 hours only.
- **Only the replay is required.** A turn, round, cast, flag list or history the backend does not answer is a warning:
  the run tells no round, names nobody or tells no saga. A turn with no debrief writes `{}` as the round, so the round
  of an earlier run is never told again.
- **A run's files are public** (artifacts of a public repo). The cast holds numbers and names, never an account id. The
  model's story reaches the render job through the environment, never inside the script. API errors omit request
  headers, response bodies and upload URLs. An upload URL is a credential for an hour.
- **Each key lives in a job that runs no npm.** The VPS key is in `fetch`, `choose` and `schedule`. Only `choose`
  receives `OPENAI_API_KEY` in the scheduled workflow. No job that installs the frontend's dependencies holds a key.
- **Repository variables switch parts off with no commit**: `CLIPS_PLATFORMS` (`tiktok` alone turns YouTube off; unset
  is every platform) and `CLIPS_LAB` (`off` is the control alone).
- **The replay, the history and the cast hold nothing a revert forgot** ([A revert erases the takes it
  forgot](revert-erasure.md)): revert a drawing, and the next run cannot show it.
- **The owner's $10 monthly budget covers the whole project.** The log and summary estimate each call's cost from
  the model's rates and usage. The OpenAI production key has a $10 monthly spending limit shared with the backend
  and manual evaluations. A 429 can indicate that limit even when the organization still has credits. Check both
  the key's spend and the organization's balance before retrying.

## Editor and writer

The job uses **GPT-6 Luna** for both selection and narration. It sends a single Responses API request per task with
medium reasoning effort, strict structured output and `store: false`. The renderer resolves fighters by number, so
these prompts omit player names. The backend screens names separately for the [cast](clip-appearances.md).

The CLI and all three workflows load only `OPENAI_API_KEY`. Missing credentials, refusals and API errors never route
prompts to another account. Inspect the next `choose` log for a call to `gpt-6-luna`, then `schedule` for the platforms
and slots. A successful workflow can still have produced no AI clips. A run with nothing to decide exercises no
model. Look for an Actions warning and the summary if the editor or writer failed.

The original Claude adapters and their instructions remain in `posts/claude_editor` and `narration/claude_writer`.
The injection point is `clips.AI` in `clips/providers.go`. Empty or `openai` selects Luna. A future return to Claude
requires wiring `Provider` to `anthropic` and injecting its configuration there. This selects Haiku for editing and
Sonnet for narration. Claude's original prompts include screened player names. A comparison involving an OpenAI
writer shares only player numbers with the writers. A repository variable or a leftover Anthropic key alone has
no effect. Run the three replay cases and listen to a narration before a provider change.

## Replaying a comparison

The manual narration bench can also run the three replay cases and two backend checks by enabling
`check_pipeline`. The latter use a synthetic picture and fictional names through the same adapters as production.
The standalone clips eval offers these checks with `check_judges`. Neither workflow can schedule a post.

The ordinary Go tests use fake APIs. Only a deliberate `clips eval` or `clips bench` run spends API credits on a
comparison. Neither command contacts the production backend or publishes. From `apps/backend` run

```sh
cases=cmd/clips/internal/clips/testdata
go run ./cmd/clips eval -findings "$cases/findings.json" -history "$cases/history.json" \
  -models luna,terra -count 1 -experiment war-report-phased
```

Omit `-experiment` for the control or pass `carousel` for ranks. The default is Luna alone. `terra` selects GPT-6.1 Terra.
The manual [clips eval workflow](../../../.github/workflows/clips-eval.yml) runs all three cases on the synthetic
fixture and saves the JSON even on failure. For a real replay use a run's `findings.json` artifact. Time is fixed to
`until`. Supply the history known at that moment as a JSON array of `posts.Telling` with RFC 3339 timestamps,
including earlier scripts in `said`. An omitted history is empty. The history from Zernio is never fetched for eval.

Each model gets the same available slots and experiment. The production checks apply, including the narrator's
phase order and word limit. The report keeps accepted stories and scripts, skipped reasons, each model's errors,
estimated USD and total latency. `validPicks` excludes seasonal picks. After reporting all models the command
exits nonzero on a model failure, zero accepted AI picks with an open offer, or loss of the requested experiment.
An experiment needs an available model slot. This is a diagnostic for the supplied case. A quiet run can legitimately
tell no story. Review editorial choices by hand and use the [video lab](../../../docs/video-lab.md) for audience results.

## The editor

- **The generator measures, the model judges, and the job checks that it is true.** The findings hold every front,
  tour, place and saga with their numbers and no decision. The selected editor makes the run's stories
  from them and writes every word. The job checks each story against the findings (`Findings.Check`), skips one that
  does not hold with why, and goes on with the next.
- **No rule chooses a story. A check asks only whether a story is true, never whether it is good.** Until 2026-10-26
  thresholds chose (one country at 90%, a key told in the last 3 days, a flag in 2 of the last 6 posts). The evening
  France and Turkey fought the biggest battle in weeks, they skipped it as "told already" and posted "BRITTANY IS
  INVADING AUSTRALIA". Every rule met a case it was not written for. The model reads the same facts and the same last
  posts, and its instructions say what each old rule was for. Do not add a threshold on taste.
- **A saga is a chapter, not a fact told once.** The editor reads the season's posts with what each told, and only it
  can tell a new chapter from a repeat. The owner refused a check that told a reign at most twice.
- **The seasonal stories are the one key check left**: a day won or a call-up is keyed by its day, and the same key in
  a post of the last 3 days is not told first again.
- **Taste lives in `posts/editor_prompt/instructions.md`, never in code.** Change that file to change the model's taste. The
  record's `generator` names the commit, so the versions can be told apart. Keep each lesson to one line with its example.
- **One call a run, and only when there is something to decide** (`Offer.Open`). A quiet run asks nothing.
- **No answer means the run tells its seasonal stories alone.** No key, an API error, a refusal, an answer cut short or
  not JSON never fails the run: the reason goes to the log and the summary. There is no other fallback; the next run
  sees the same stories.
- **`max_output_tokens` includes reasoning.** The editor has 16,000 tokens and the writer 8,000. Each request has
  a two-minute timeout.
- **Watch the prompt's size as a season grows.** The season's posts and paths can bring it to about 75,000 tokens in
  four weeks. The estimate separates ordinary input, cache reads, cache writes and output. It includes the premium
  above 272,000 input tokens for [Luna](https://developers.openai.com/api/docs/models/gpt-6-luna) and
  [Terra](https://developers.openai.com/api/docs/models/gpt-6.1-terra).
- **The editor and writer share one client** built in `clips/providers.go`. With no key the editor reports which
  key is missing on the first open offer. No story reaches the writer.
- **Which names a clip may show is not the editor's call.** The cast holds only the names the judge let through ([The
  players a clip names](clip-appearances.md)). The editor names fighters by number, and a check holds them to the
  story's sides. A name is never in the words the model writes, and the log never prints one.
- **`clips edit` tries the editor by hand on saved findings.** With `-prompt` it estimates the prompt size locally
  without calling any model. `-experiment <name>` tries a brief.

## What was told

- **What was told is Zernio's post list, not a table of ours.** Each post keeps its story key and countries in its
  `metadata`, and `choose` reads 4 weeks of posts from the publishing module. So a post cancelled in the dashboard
  still counts as told, and a post made by hand (no key) counts for nothing.
- **A history or a room that cannot be read fails the run**, rather than tell a story twice or post over the cap.
- **Each post keeps a record of what it was** (`record`, one `clips.v1.PostRecord` as protojson in its metadata),
  which the daily snapshot sets beside its numbers ([The posts' numbers](post-stats.md)). **It records and decides
  nothing.** It is additive only: a change that is not is a new message under a new name, and `schema` names the
  message. A post made before a field has none, and none is filled in after.

## When a clip goes out

- **TikTok takes a run's best clip alone; YouTube takes every clip.** The budgets and the hours are the publishing
  module's calendar, with why each number ([Publishing](publishing.md), "The calendar"). The job only names the
  platforms of each post (`Plan.PlatformsOf`).
- **`choose` makes as many clips as the platform with the most room takes** (`GetRoom`), so a clip nobody has room for
  is never rendered. It counts no hours: a clip's time is known only once it is rendered, so a clip out of every
  platform's hours is held, and its story stays untold for a later run. No run starts at night.
- **Known effect, not handled**: YouTube's budget is spent as the news comes. A busy morning can fill the day, and the
  posting hours then follow yesterday's.
- **No review.** A post goes out 5 minutes ahead at the soonest. A 4-hour review cost the story's freshness, and nobody
  used it.
- **Each try plans the slot again** (`Sender.Send`), so a wait never sends a post at a time already past or crowded.
- **The sender tries again only on "not now"**: a `*BusyError` (Zernio's rate limit, a server error, no answer, or an
  ssh that fails while the backend restarts for a deploy). It waits 1, 5 then 15 minutes, or the service's own wait
  when longer. A slot taken since it was planned (`ErrTaken`) is planned again at once, 3 times at most. Any other
  error is "no".
- **Platforms are independent**: a platform that refuses does not stop the others, and a clip refused does not stop
  the next. A refused clip is in the `Report`, not an error; `schedule` exits 1 on it.
- **A post a platform refuses at its time is seen by the next run**: `log_history` warns with why.

## Posting through the publishing module

- **The server holds the Zernio key and the calendar; the job holds neither** (`posts/ssh_publishing`). The clips and
  the battle teasers keep one calendar ([Publishing](publishing.md)).
- **The video goes straight to Zernio's storage**: the server signs an upload link, the job `PUT`s the file, and no byte
  passes through the server. One upload a run per video, however many tries its post takes.
- **The idempotency key is the SHA-256 of the video**, so a run made again, or a try after a timeout, is the same post
  on Zernio.
- **The module answers a post's outcome in the body, not as an error**: busybox's `wget` in the backend's container
  prints nothing of a refused call, so a Connect error would reach the job as a bare `HTTP/1.1 400 Bad Request`.
- **An ssh that fails to plan or to post is busy** (the backend may be restarting). One that fails to read the room or
  the history fails the run.
- **After posting, the job tells the backend who each post names** (`KeepAppearance`, [The players a clip
  names](clip-appearances.md)). A refusal is a warning: the clip is out already.

## The lab

The lab runs experiments beside the clips (why, and how a verdict is made: the root's [The video
lab](../../../docs/video-lab.md)).

- **An experiment is an embedded brief** (`experiments/briefs/<name>.md`), prose for the editor. `experiments.On`
  lists the ones on. `Off` keeps the ones that ran, whose briefs stay so their posts can still be read. A commit turns
  one on or off.
- **A coin per run, rolled before the editor reads anything** (`Lab.Slot`): the run's first pick is the lab's 2 times
  in 3, else its second, and the experiment is even among those on. The coin is the arm, never a choice made from the
  story, so the arms compare fair. A slot the seasonal stories take moves to the first they leave.
- **The editor writes the lab's story apart**, to its brief, with a `hook` and a `language`, and it is checked as every
  story is. A lab story that does not hold gives its pick to the control's next story, and the log and the summary say
  so. **The control speaks English and opens on no hook.**
- **Every post records its experiment** (`post.experiment` in its record, `control` for the rest), which the snapshot
  and the readout compare by.
- **A carousel goes to TikTok alone, and no lab pick is lost to it.** `choose` asks the calendar whether TikTok takes a
  post now (`Plan.LabSlot`); a carousel drawn at a pick TikTok will not post gives that pick to the control. Known
  effect, not handled: the calendar is asked before the render, so a run chosen just before 20:00 UTC and rendered
  after it holds its carousel.
- **A carousel is checked against its list** (`Findings.carouselTellable`): its ranks are the list's first 5 in order,
  and the list's numbers never grow from the 1st to the 5th (a list is ranked by the number its photos show). A line
  holds no digit: the photo draws the generator's number. A list whose 5 are the 5 of its last post is skipped.
- **The slideshow stays a carousel's video**: the publishing module asks every post for one.

### The war report

- **A narrated experiment's script is written in `choose`, after the editor** (`narration.Narrator`). The writer uses
  the storyteller tone, the story's facts, the season's day and the episodes. Sonnet won the original bench.
- **The episodes are what the voice said in the last 10 war reports posted**, read back from each post's record. Not a
  store of the job's: what Zernio holds is what was told, so a report never posted is no episode, and the series costs
  no read more.
- **Every script must tell all phases of its front in order** (`posts.PhasedScriptOf`). The limit is 80 words,
  the most a 30 s clip says at Adam's pace.
- **A writer that fails, refuses or writes what cannot be voiced gives no voice**: the run is edited again without the
  lab's story, and the control takes the pick. The run never fails for it.
- **Only a globe replay can carry narration** (`LabOf`).
- **`clips bench` compares writers on the same fronts.** Luna selects the fronts. Every requested model writes each
  in each tone, without episode history. Use `-models luna,terra` for a comparison or omit it for Luna alone.
  A `validationWarning` records a script the production checks would reject.
  The owner can still listen to it. An editor failure or a round without any scripts stops the voice job.
  `narration-bench.yml` runs it, then Kokoro's voice in a job that holds no key. How a round runs: the root's [The video
  lab](../../../docs/video-lab.md), "The bench".

### Tried before the lab, and dropped

Their posts keep their arm in `record.clip.variants`, now `reserved`. Do not bring one back without a new reason.

- **Short clips** (8.5 s): too short a format, stopped by judgment.
- **A trending TikTok sound** over a muted anthem: the same views, completion and hold as the anthem, and the sound's
  page brought no views. The library's chart is music nobody searches for, and some tracks did not fit the game.
- **Hand-written rules as the editor**: the model does better (above, "The editor").

## Zernio

- **Zernio, not upload-post**: its free tier has TikTok and the whole API, posts are unlimited, and the first two
  accounts are free. Each account past those is $6 a month, so no Instagram for now.
- **The client is generated, not Zernio's official Go SDK** (`shared/cpzernio`, oapi-codegen from Zernio's vendored
  OpenAPI document). The SDK refuses any answer with a field it does not know (`DisallowUnknownFields`), and Zernio
  changes its API several times a day: on a fake, its `CreatePost` failed after the post was made. Ours ignores unknown
  fields, and tests pin it.
- **Only the operations named in `oapi-codegen.yaml` are in the client.** To add a call: name it there, run
  `make zernio-spec` if the document must be fetched again, then `make zernio`.
