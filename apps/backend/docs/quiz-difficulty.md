# How hard each quiz question is (`internal/quizzes/internal/ratings/`)

**Every quiz question has a rating, and every counted answer moves it**, so the draw can offer questions that fit (see
[The draw](#the-draw)).

**A question's starting guess, its prior, matters more than the update rule**: the bank holds about 7,200 questions and
production sees about a thousand answers a day, so a question is answered about once a week. Each question carries a
prior (see [Priors](#priors)).

## The model

- **The chance of a right answer is `P = 1/3 + 2/3 · σ(s − d)`**, `d` the question's rating and `s` the player's. The
  1/3 is a lucky guess among three choices, so a question nobody knows sits near 33%.
- **A rating, not a raw share right**: once the draw matches levels, a share right is biased by who was asked.
- **Players are not rated yet: every player is `s = 0`.** The answer log keeps what player ratings will need.
- **A rating stays between the chances 0.34 and 0.99**: a third or 1 would be infinitely hard or easy.
- **Each answer moves the chance a step `w` toward what happened, and the rating is read back off it**:

  ```
  P' = P + w · (y − P)            y: 1 right, 0 wrong; P' clamped to [0.34, 0.99]
  d' = −logit((3 · P' − 1) / 2)
  w  = max(1 / (n + 10), 1/200)   n: the answers counted, this one included
  ```

  The step is taken exactly on the chance scale, not linearly on `d`, so a question near either end does not overshoot
  to the other on one surprise. With players at 0 it is a running mean with the prior worth 10 answers, then, from the
  190th answer, it follows the last 200 or so: a question whose players or wording changed follows them.

## What counts

- **Counted**: an answer right or wrong; the page's timeout; an answer past the deadline (wrong, even the right choice);
  a caller with no account, with no account kept.
- **Not counted**: a banner never opened (the player never saw the question); a question opened then left to lapse
  ("did not know" cannot be told from "left"); an answer more than 10 s late (a page that late was left); a call the
  freeze or the session check refused.
- **An answer that lands up to 10 s after its question lapsed is counted wrong**, while the player still gets `NotFound`.
  The page's timeout reaches the server a trip after the deadline, and seconds later from a slow clock: without this,
  timeouts were lost in proportion to the players' latency, and the questions read easier than they are.

## The answer path

- **The answer's row and the question's new rating commit in one transaction, then the copy in memory moves**: an answer
  that did not commit moves nothing.
- **A question's answers are counted one at a time** (64 stripes by question), so two never move it from the same rating.
- **The count runs on a context the caller's leaving cannot cut** (5 s at most): the answer is spent.
- **A count that fails costs the player nothing**: the answer stands, is told and is paid; the question is one answer
  short.
- **No difficulty reaches the page**: not on the banner, the question or the answer.

## The tables

- **`quizzes.quiz_answers` is the source of truth, never edited and never pruned**: kept so the ratings can be computed
  again with a better model, the players' among them. About a thousand rows a day.
- **`quizzes.quiz_questions` holds the running totals**, read once at boot into `ratings.Book`. **The draw never
  touches postgres.**
- **A forgotten account is blanked on its answers**; the answers stay, and so do the ratings they moved.

## Priors

- **A question may carry `prior`, the share of players expected to get it right** (a third to 1). The field is optional,
  so the bank's `format` stays 1 and every build reads a bank with or without it.
- **A question with no prior starts at 0.6.** A prior under 0 or over 1 refuses the boot.
- **A prior changed later moves only the questions never answered**: correcting the priors as a whole is a replay of the
  log (see [Not built yet](#not-built-yet)).
- How the priors are made: [The quiz bank](../../../docs/quiz-bank.md#the-priors).

## The draw

**The draw weighs a question by its rating, inside the pool the lean picked, never across subjects.** `width` 0 is off:
the draw of before, with no floor and no exploring.

- **A bell around `target`**, the chance aimed at (0.7 in `default`): `exp(−((d − d_target) / width)² / 2)`.
- **A question measured under `floor`, once `floorAfter` answers moved it, is never drawn.** Measured is its rating, not
  its raw share. A prior alone never leaves a question out: it only weighs less, so a wrong prior is corrected by its
  answers.
- **`explore` is the share of draws that ignore how hard a question is** (0.1), so every question keeps being asked and
  measured. An exploring draw never asks a question under the floor either.
- **A pool with nothing left to draw is left out, and the lean draws again among the rest**, so the other pools keep
  their weights to each other. A bank with nothing to draw anywhere is drawn flat, the floor ignored: a quiz is still
  asked.

## The operator's list

**`ListQuizQuestions` reads memory, never postgres**: the bank and the book the draw reads. It is the one reader besides
the registry that the seam test lets read the answers, so it is on the admin listener alone.

## Not built yet

- **Correcting the priors from the log**: fit how far each kind of question's priors were off (by template, by subject,
  by the generator's score), correct them, and replay `quiz_answers` into `quiz_questions`.
- **Player ratings, seeded by a replay** of the log in order, with the players' step (`n0 = 5`, floor 1/50), then both
  moving live.
- **Aiming the draw part of the way toward a player's level**, so an expert still wins more than a beginner.
