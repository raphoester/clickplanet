# The video lab

The lab runs new video formats beside the clips, on the game's own TikTok and YouTube. Each post is marked with its
experiment, and a format is kept only when its numbers beat the clips' of the same days. How it runs in code: the
backend's [The clips job](../apps/backend/docs/clips-job.md), "The lab", and the frontend's
[Clips](../apps/frontend/docs/clips.md).

## Why a lab

- **Every tweak of the one format came out flat** (its length, its sound, its editor). TikTok stopped every clip at its
  first audience, 600 to 770 views. When every tweak is flat, the format is the ceiling, so the lab tries other formats.
- **Players, not views**: a video that does not look like a game one can join now brings views and no players. Every
  format shows the game, and gives a reason to come in now.

## The owner's rules

- **Nothing to film**: the pipeline makes every format from the game's own data, with no person in it.
- **The lab runs on the two accounts the game has.** 94% of the clips' TikTok views come from the For You feed and 3%
  from followers, so a second account would buy nothing measured, for $6 a month and a phone number of its own. Ask
  again when a kept format deserves an account of its own. Instagram Reels ($6 a month) is the owner's call.
- **TikTok's 3 posts a day stay 3**: at 10 to 13 a day of one format, its views fell from about 600 to about 15.
- **TikTok decides, YouTube screens.** TikTok is where the audience and the buzz are; YouTube's volume shows early which
  experiment holds nobody.
- **Experiments run in parallel, 2 or 3 at once**, each against the control's posts of the same days. No baseline week.
- **Views decide, not arrivals.** `/t` and `/y` tell a platform, never an experiment. Arrivals by platform are a guard:
  a platform whose arrivals fall while the lab holds its slots says so. Arrivals before 2026-11-20 are not by platform.

## How an experiment runs

- **An experiment is a brief of the clips job**, and in time a format, under a name. A commit turns one on or off;
  `CLIPS_LAB=off` (a repository variable) turns the whole lab off with no commit.
- **The coin is the arm**, never a choice made from the story, so the arms compare fair.
- **Every post records its experiment** (`post.experiment`, `control` for the rest), and its format in `clip.format`.
- **A new variant of a running format is a new experiment** (`war-report-phased` beside `war-report`), so the running
  one's reading stays clean.
- **Each experiment runs 10 days from the day it is on, then gets the owner's verdict**: keep (the format joins the
  control's mix), again (10 more days with one thing changed) or drop (its name moves to `Off`, its brief stays). It is
  judgment, not a threshold, as with the editor.
- **The readout gives the numbers**: the backoffice's Lab page ([Clip stats and the
  Lab](../apps/backoffice/docs/lab.md)), each post read by day 7.
  - **A breakout is a keep on sight**, even one: 3,000 views on TikTok or 10,000 on YouTube at 7 days.
  - **Else the signs, against the control of the same days**: on TikTok the share held at 2 s, the share that watched
    to the end, and comments, shares and follows per 1,000 views; on YouTube the views and likes per 1,000.
  - **A carousel has no hold at 2 s**: its signs are the average watch, the share to the end and the saves per 1,000.

## What was decided

- **Far invasion ("WHY IS HUNGARY IN INDONESIA?") is dropped.** It is the control's video with a question as its hook:
  it matched the control on YouTube and did worse on TikTok.
- **The carousel is kept, on TikTok alone.** As a slideshow on YouTube it stayed under the control's median. On TikTok
  its photos were watched longer and saved more. A carousel drawn at a pick TikTok will not post goes to the control.
- **Call to arms is off until it posts at its country's evening.** TikTok's hours (14:00 to 20:00 UTC) are Europe's
  evening, not Brazil's or Indonesia's, so it needs hours per country.
- **Keep the war report in phases.** It broke out on TikTok. The original report has been removed from the draw
  and the bench. Its posts keep their old label in the Lab and their lines in the episode history.
- **The carousel's lists**: a list of the countries that do not hold their own land was dropped (on this map most are
  held by another flag, so it is no news). Fight-the-most ranks by tiles taken alone: a tile lost is no fight.

## The war report

- **A voice tells one story's next chapter**, an episode of a series that runs all season, ending on what may come next.
- **The voice is Kokoro, for nothing**: open weights and code under Apache 2.0, run in the render job. A paid voice only
  if every one of Kokoro's sounded made by a machine to the owner. The owner picked Adam (`am_adam`) by ear, at 1.15
  times Kokoro's pace with short pauses.
- **Every word said is on screen**, in place of the headline.
- **Several episodes a day, not one**: the owner kept it so over a cap of one a day, so more posts read in its 10 days.
  The writer is told the episodes and the day, so two in a day go on from each other.
- **What the writer may say is its instructions'** (`script_prompt/instructions.md`, `tones/`, `script_prompt/phases.md`): this doc
  does not repeat them.

## The war report in phases

- **Why**: a clip plays all of a front at once, every flag moving and every bomb going off, so a stranger sees motion
  and no story, and the voice says one thing while the map shows another. Phases make a front fought back and forth
  tellable, and such fronts are often the best stories: a comeback, a third flag coming in.
- **The generator finds the phases, never the writer** (`phasesOf`).
- **The writer is told no direction, so it says none**: it once copied "came in from the west" from an example, under an
  arrow from the north.
- **The bench chose the phases over the war report, 3 stories of 3**, and its arrows were redesigned with the owner until
  kept (the frontend's [Clips](../apps/frontend/docs/clips.md), "A war report in phases").

## The bench

**A voice that sounds written by a machine loses the viewer in a second.** So a change of tone, model or voice is tried
on the bench, on real stories, and compared by the owner, before it posts. Nothing on the bench posts.

- **A manual round uses the signed-in coding session** to save API credits.
  1. Take a clips run's `findings` artifact (kept 30 days).
  2. Choose fronts as the editor would. Use the phases measured for each front in the findings.
  3. Build each prompt with the writer's own code (`editor_prompt.FactsOf`, `script_prompt.PromptOf`), in a throwaway
     test.
  4. Have a subagent of each model compared write each script from its one prompt alone.
  5. Write `bench.json` with `display.Bench`, and voice it with `scripts/clip/voice/voice.mjs`.
- **The workflow `narration-bench.yml` checks the job's writers through the API.** Luna chooses the fronts. Compare
  GPT-6 Luna and GPT-6.1 Terra on those same fronts using `luna,terra`. For selection and narration together,
  [replay a comparison](../apps/backend/docs/clips-job.md#replaying-a-comparison)
  with a fixed history. These comparisons consume API credits and do not publish.
- **The owner compares blind on a page**, on a phone too: each story's variants in a random order with no label, each
  with its audio and words, rated and the best picked. Reveal the labels after rating. The next round
  changes one thing.
- **The tones are briefs** (`narration/tones/<name>.md`), as the experiments are.

## Not built yet

In the owner's order:

1. **POV**: the play screen, not the cinematic globe, driven by the replay, with a drawn finger tapping. The biggest
   build of the list.
2. **Rankings**: the carousel's lists as a video, the globe flying from the 5th to the 1st.
3. **Call to arms' hours**: its country's evening, then it is on again.
4. **Satisfying**: 6 to 7 s, no headline, close on the busiest moment, ending on the payoff so it plays again.
5. **Instagram Reels**, if the owner takes it: `instagram` in the calendar and the snapshot, and `clickplanet.lol/i` in
   the arrivals.
6. **AI-made video**: a 2 s AI-made hook, then the real map. It is paid by the second, more than every other AI call,
   and TikTok labels it. One experiment, once the others have read, with a cap the owner sets.

## What it costs

- **All AI calls of the project fit in the owner's ceiling of $10 a month**: the editor, the war report's writer
  (Sonnet, about $0.03 a script), and the bench while a tone is tuned.
- **Rendering and the voice cost nothing**: Actions are free for a public repository, and Kokoro runs in the job.
