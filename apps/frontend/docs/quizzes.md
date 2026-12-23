# Quizzes

The page's side of the backend's [Quizzes](../../backend/docs/quizzes-module.md), in `src/app/quiz/`.

- **It never touches `globe.ts`**: a quiz is DOM at the top of the screen, so `useQuizMaster` listens to the quizzes'
  stream itself, not through the globe as a flying box does.
- **The page never knows an answer before it gives one**: the bank is the server's (see
  [The quiz bank](../../../docs/quiz-bank.md)). The banner brings a token and a deadline, `openQuiz` the question and its
  choices, and `answerQuiz` is the first thing that says which was right.
- **One state machine**: `idle → offered → opening → asking → answering → answered → idle`. Anything that goes wrong falls
  back to `idle`: a quiz nobody can answer leaves nothing behind. **The token rides in the state**, so one quiz is never
  answered with another's token while a banner and a question change places.
- **A banner arrives only into an empty screen**: a stale one mid-question would take the clock from under a player
  reaching for a choice.
- **The banner gives nothing away**, not even the subject (the backend says why). What makes it worth pressing is the
  charge behind it. The reel shows the enabled, unlocked kinds after a "?" and skips unlimited kinds.
  It does not know the draw weights. The server picks the reward after a right answer.
- **A banner on a page nobody watches rests its prize reel on the "?"**: paused where it stood, the reel could stop
  between two faces and show an empty box.
- **The reward comes from planet's stream a moment after the answer**: the first grant after it (`charges_granted`) is
  the bonus won; with none in 2.5 s the result says only that the answer was right. A mission paid at the same moment
  can be taken for the reward: rare and harmless, since both are charges the player holds.

## The countdown

- **A fast device clock can erase a whole question.** The page uses `performance.now()` for both timers.
  For banners it estimates server time from the least delayed stream message, so a buffered offer can expire in transit.
  For questions it uses the time left on the server's original deadline, allowing half the measured round trip for
  delivery. A second open gets only the remaining time. Only an older server requires the device's wall clock.
- **One CSS animation on `transform`**, started part way in with a negative `animation-delay`: it runs on the compositor
  and costs nothing beside the WebGL globe, where a `width` transition would lay out the page every frame. An animation,
  not a transition, so a pressed choice pauses it where the answer was given.
- **Under `prefers-reduced-motion` the countdown stays**: it is information, not decoration.

## Leaving ends the question

**While a question is open, the window losing the focus or the tab hiding answers it at once as out of time**, so the
token is spent before another window can read it. Players said (2026-11-12) they answered with their phone's assistant:
Gemini or Circle to Search, drawn over the page, reads the question and says the answer inside the 8 s.

- **The focus moving inside the page does not count** (an element's blur never reaches the window's listener).
- **It is the page's rule, not the server's**: a changed page or a second phone goes round it. It stops the
  press-and-hold on the same phone, which is what players did. An honest player loses a question to a call, which
  costs nothing.
- **The result waits for the player to be back** before its timer runs, so it can be read.

## The answers

**The choices are in Rubik, not the display face**: Luckiest Guy has capitals only, and a question on how a name is
spelled needs its case.

## The result

- **It shows which choice was right whether or not it was pressed**: a wrong answer costs nothing, so the answer is the
  one thing to give back. The choices are list items, not buttons: none can be pressed.
- **It goes by itself, and its close button takes it sooner**: on a phone it covers the top of the globe.

## The band at the top

**The quiz and the news lines share the band at the top, and the news gives way**: the quiz publishes its measured
bottom edge (`--quiz-bottom`), and every news line sits under it. A fixed drop put the news over the answers of a
question on two lines. The sign-in nudge never opens over a quiz.

## Sounds

- **Three sounds, one switch**: one feature making three noises inside ten seconds is one line in Settings.
- **`quizWrong` is gentle on purpose**: a wrong answer costs nothing, and a sound that punished a guess would make a free
  guess feel expensive.
