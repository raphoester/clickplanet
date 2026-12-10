# The quiz bank

`quiz/bank.json` is every question the quizzes can ask and the answer to each. The backend embeds a copy, and its
`quizzes` module alone reads it (see the backend's [Quizzes](../apps/backend/docs/quizzes-module.md)).

- **The frontend has no copy, on purpose**: the answers are in it, and a bank served to the page is a bank anyone can
  fetch from the network tab. The page gets one question and its three choices at a time from `OpenQuiz`, and which one
  is right never leaves the server.
- **Nothing about a question reaches the page before it is opened, `subject` included**, so a template author never has
  to think about it leaking.
- **The backend's copy is committed and byte-identical** (`apps/backend/generated/quiz/`), because each app's Docker
  build context is its own directory. The name never changes, so git shows a new bank as a change; `make check-quiz`
  (pre-push and the backend's CI) catches a stale copy.
- **One question per line**, so a diff is one line per question changed.

## Changing it

1. A new kind of question is a template in `apps/frontend/scripts/quiz/templates.mjs`; a one-off question is an entry
   in `apps/frontend/scripts/quiz/extra.json`.
2. `cd apps/frontend && npm run quiz:generate` rewrites `quiz/bank.json`.
3. `cd apps/backend && make quiz` copies it into `apps/backend/generated/quiz/`.
4. Commit the bank, the priors and the copy.

**The generator refuses a bank** where a question has no id, a repeated id, fewer than two wrong answers, or an answer
that is also one of its own wrong ones: the fault a derived bank makes quietly when two countries share a capital's
name.

## The derived half

**About 820 questions, regenerated and never corrected**: capitals, land borders, continents and populations, from the
same pinned Natural Earth snapshot `map/` is cut from (`NATURAL_EARTH_TAG`), and from the board's own borders. A wrong
answer is a generator to fix or a pin to move, not a line to edit.

- **A border is a border on the map being played**: two countries are neighbours when two of their tiles touch on the
  lattice, so the globe answers the question. France borders Brazil, because on this map it does.
- **`mostPeople` is built only where the answer wins by two times over**: population is the one derived fact that moves.
  Its wrong answers are the biggest countries under that line: "France or San Marino" asks nothing.
- **No capital or continent question about a country everybody knows**: one whose capital Natural Earth marks a world
  city (`worldcity`, about 40). Canberra, Ottawa and Brasília are good questions.
- **No answer that repeats a word of the question; no "Seven seas (open ocean)"; no continent only the question's own
  country is on.**
- **A template must be derivable from the pinned data and give at least two wrong answers**, or it is skipped.

## The hand-written half

**About 6,400 questions in `extra.json`**, for what no dataset here can answer: oceans, mountains, famous places and
people, inventions, old names, flags, history.

- **Nothing a newspaper could make wrong.** A fact that moves (who holds an office, which economy is biggest, a
  currency) is allowed only with its year in the question: "who *was* president of Portugal in 2020", never "who *is*".
  Then nothing has to be revisited when the news changes.
- **A question must not answer itself in eight seconds**: no answer that repeats a word of the question, no translation
  anyone can read ("what does Costa Rica mean"), no wrong answers so absurd that the right one is all that is left.
- **Each wrong answer is wrong in every reading**: the commonest fault is one that is also true at another date or under
  another name (a former capital, a co-founder, a war's other name).
- **Give every question a subject**: the ones with none share one pool, which the draw weighs as one country, so they
  are almost never asked.

## What the generator works out

- **`namesSubject`**: whether the question names its subject country, for both halves, so no author sets it. Only those
  questions lean toward the countries leading the map: "Sofia is the capital of which country?" does not name Bulgaria,
  since Bulgaria is the answer.
- **Five wrong answers per question; a round shows two**, so the same question is not the same three choices twice.

## The priors

**A question may carry `prior`, the share of players expected to get it right**: the backend starts its rating there
(see [Priors](../apps/backend/docs/quiz-difficulty.md#priors)).

- **`quiz/priors.json` holds one entry per question**: its id, the text and answer it was rated with, and the prior. The
  generator sets `prior` only when all three match, so a reworded question starts at 0.6 until it is rated again.
- **The priors were rated by hand**: subagents each read a tenth of the bank and judged each question for a teenager who
  has not studied its subject, against two anchors ("What is the capital of France?" about 0.95, an obscure Pacific
  island prince about 0.38). One shift on the rating scale moved the whole bank to a mean prior of 0.45, and each prior
  is clamped to 0.34 to 0.99. The shift is recorded in the file.
- **To rate new questions**: run `npm run quiz:generate`, read the new or changed questions and write a prior per id into
  `quiz/priors.json` the same way, run `npm run quiz:generate` again to write them into the bank, then `make quiz`.
