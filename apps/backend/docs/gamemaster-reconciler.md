# The gamemaster as a reconciler

**Each second the gamemaster compares what the game wants (the plan and the clock) with what the modules answered,
and calls only to close the gap** (the user, 2026-11-10). Before, each step sent a command once and waited for a fact
that could never come: an arena battle whose round never opened in scoring stalled every round, day and season after
it, and a season with no break could wipe the map before its Final Battle was scored.

**Each call is a Connect RPC that answers at once, and its answer is kept in the gamemaster's postgres right after the
call** (2026-11-11). Rejected: commands on Redis Streams, answered by events through the receiver's outbox. The
reconciler already sent each close again until answered, so the broker added no durability, only places where an
answer was lost (the relay, the stream, a subscriber that buries an event after 8 tries). A buried `ArenaClosed` held
every round, day, season and reset after it.

## The rules

- **A call is made until its receiver answers it**: a close until its answer is kept in postgres, an open or a refusal
  once per process, in memory.
- **A call with no answer is made again a minute later**: any error but a refusal for good.
- **No call goes before the ones ahead of it are answered.** A step calls in the plan's order and stops at the first
  call not answered. A round opens after its book; a book closes after its rounds.
- **Every wait is on the answer to a close, and every receiver answers every close.** So nothing waits for ever: a round
  scoring never opened is answered missed, and an arena planet never opened closes all the same. An arena opened is not
  the answer to a close: it is what an arena battle's round waits for before it opens.
- **A refusal for good** (`FailedPrecondition`, `InvalidArgument`) is a definite answer: logged at Error, not made
  again in this process, and the calls after it go on. A refused open holds nothing back: its round is missed at its
  end. A close or a reset is refused only for a bad id or time.
- **Every receiver keeps what it did by its id**, so a call made again answers the same.

| What | Wanted | Kept in |
|---|---|---|
| each module's rule set | the turn's set; for all but the antibot, a battle's once it is judged and its arena opened | memory (a set kept that cannot play is called again each minute) |
| a scoring book | open while its season runs, closed once it ended | `closed_books`, `missed_books` |
| a scoring round | open while it runs, scored once it ended | `scored_rounds`, `missed_rounds` |
| a planet arena | open while its battle runs and the round before it is answered; closed once the battle's round is answered | `opened_arenas`, `closed_arenas` |
| an arena's end | the battle's end, while the arena is open | `opened_arenas.ends_at` |
| a map reset | once a season after season 0 runs, the book before it is answered and no arena waits | `reset_seasons` |

## A call cut by its timeout

**A call that times out may still run on its receiver.** So:

- The gamemaster sends no call that depends on an earlier one until that one has a definite answer.
- **Scoring never lets an open land after a close it answered missed** (one lock per id, see
  [Scoring](scoring.md#the-calls)).
- **Planet's swaps of the map run detached from the request** (`context.WithoutCancel`): `OpenArena`, `CloseArena`
  and `ResetMap` never stop halfway when the caller gives up. The next call finds the work done and answers it.

## The two stalls it ends

- **An arena battle whose round never opened in scoring** (judged in its last second, or the open refused and the
  server down at its end): `CloseRound` answers missed, `CloseArena` closes an arena that never opened with the map left
  as it is, and the day after opens. About 2 seconds.
- **A season with no break, or a restart across its start**: the reset waits for scoring's answer to the book before,
  and that book closes only after its last round is answered. So the finale is scored on the map it was fought on, and
  only then does planet wipe it.

## Boot and downtime

- **A boot calls the opens due now, the closes not answered yet, the reset if it is due and not kept, and the turn.**
- **After downtime, what ended meanwhile gets its close**, and a round that never opened comes back missed. A battle that
  started and ended while the server was down was never judged, so it has no arena.
