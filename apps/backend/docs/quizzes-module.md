# Quizzes (`internal/quizzes/`)

**A banner offers a question with three choices and a short clock. A right answer earns a charge, as a caught box
does; a wrong one, or no answer in time, costs nothing.** The quizzes module asks and pays nothing: it tells each
answer (`QuizAnswered`), and the bonuses module pays a right one (see [A right answer](bonuses.md#a-right-answer)). How
hard each question is: [How hard each quiz question is](quiz-difficulty.md). The page's side: the frontend's
[Quizzes](../../frontend/docs/quizzes.md).

## The short clock

**The short window is the feature; its number is not** (`answerWindow`, 8 s in `default`): it must stay short enough
that looking the answer up is not worth it. The rest makes it real:

- **Two calls**: `OpenQuiz` sends the question and stamps the deadline; `AnswerQuiz` checks against it. A banner can
  wait unopened for its whole life without burning a second.
- **The deadline is the server's**, checked when the answer lands: a page that holds its countdown open gains nothing.
- **Opening twice gives the same question and the same deadline**: a reload is no second window and no second question.
- **A device clock can be seconds off.** Each stream message carries the server's send time for banner expiry.
  Each opening reports the milliseconds left on the original deadline, including zero when it has passed.
- **An answer to a token never opened fails**: that page guessed among choices it was never sent.
- **Both calls are session-gated**: the caller that opened, which started the window, must be the one that answers.
- **The page forfeits a question the player leaves** (the frontend's rule). The server cannot see the focus, and reads
  the forfeit as a plain timeout.

## The answer never leaves the server early

- **The bank is embedded in the binary and never served to the browser** (see [The quiz bank](../../../docs/quiz-bank.md)).
  `OpenQuiz` sends the text and the choices, nothing else.
- **Only the registry, `module.go` and the operator's list read the bank** (`TestTheBankIsTheRegistrysAlone`): it holds
  the answers.
- **The banner carries a token and a deadline, nothing else, not even the subject.** It once carried the subject
  country, so the page could fly its flag, and that flag was the answer to 417 of the bank's 1014 questions (every
  "capital of" and every "most people"). A teaser checked against every template leaks again at the next template, so
  nothing goes on the banner. **The subject goes out only with a win, on every stream** (`quiz_won`), when there is
  nothing left to give away.
- **Each question holds five wrong answers, and a round shows two**, drawn at the offer, so "press the second one for
  Estonia" is worth nothing.
- **A wrong answer is no failed call: it says which choice was right**, the one thing given back. **A timeout is sent as
  a choice past the three**: read as wrong, and answered with the right one.

## The draw

- **The subject is weighed by the leaderboard**: `1 + leaderBias × (its share ÷ an even share)`, capped at 30 times.
  The floor of 1 keeps every country in the draw; the cap stops a quiz from asking about the top three alone. `leaderBias`
  0 is a flat draw.
- **The shares are planet's, asked every 10 s** (`GetTerritories`, kept by a runner), so there is no second leaderboard
  to keep in step, and a draw under the registry's lock reads only what was kept.
- **The lean reaches only a question that names its subject** (`namesSubject`, worked out by the generator). "Sofia is
  the capital of which country?" is answered by Bulgaria: leaned, "press the leader" answered it, and Bulgaria came up
  23 times as often as on a flat draw.
- **The draw can also weigh each question by how hard it is**, inside the pool the lean picked (see
  [The draw](quiz-difficulty.md#the-draw)).

## The module's edges

- **It speaks planet's and player's language alone, and nothing it speaks to hears it back**
  (`TestTheQuizzesSpeakPlanetsAndPlayersLanguageAlone`).
- **A quiz goes only to a caller with the quizzes' stream open**, active within `activeWithin` (planet's `ClickTried`).
  The boxes keep their own copy of a caller, free to drift apart.
- **`QuizAnswered` goes through an outbox**: a right answer told is a right answer paid, so a refusal from Redis must not
  lose it. A record that fails answers the call with an error, and the quiz is spent. The reward reaches the page about
  a second after the answer, on planet's stream.

### Why it left bonuses

**The player level needs a reward that depends on the level**, so the reward sits downstream of progression. Progression
hears the answers, so the offers could not hear progression without a cycle: the box and the quiz (activity) are
upstream of progression, the reward downstream. So the quizzes left `bonuses`, and the boxes after them. Rejected: a gate
in planet, levels in bonuses, and progression commanding the offers (events in disguise).

- **A box and a quiz no longer keep apart in time**: it was the only rule that tied them, and the owner dropped it
  rather than keep a link between two modules. The page can hold one back if both land at once.
- **A quiz is asked even when the hand is full**: the quizzes know no kind. A right answer drawn into a full stack pays
  nothing.

## Its rule sets

**The quizzes keep rule sets of their own** (`quizzes.rule_sets`, `quizzes.v1.Rules`), played by name by the gamemaster
beside planet's (see [The gamemaster](gamemaster.md)): `default` holds every value, another set only what it changes.
Promo cites them as `quizzes.<path>`.

- **`enabled` switches the feature with no restart**: the bank loads at every boot. Switched on, each caller's next quiz
  is a whole wait away, so a long-past wait is not a quiz for everyone at once.

## The freeze

**An opening and an answer are refused before the quiz is spent** (`FailedPrecondition` with a `FrozenRefusal`), while
the quizzes play a frozen set or planet answers frozen. A slot that comes due while frozen is lost, and a newcomer's
welcome quiz with it.
