# Arbitration (`internal/arbitration/`)

**One module calls Claude for every game module that has a judge, and records each call.** Today two tasks use it:
the flags sent (`flag_submission`) and the reports the chat reads (`chat_report`).

## Why one module

- **The call is the same work for each judge**: the model, its settings, the cap, the API's errors, the cost and the
  record. Before, each judge did it alone, and only its own way. One module does it once.
- **The record is the base for what comes next**: eval sets made of real cases, a runner that replays them against a
  new model or prompt, and a gate that stops a change that judges worse. None of these is built. They need every call
  kept the same way for every task, with exactly what was sent.

## Upstream of the game modules

- **Flags and chat call arbitration (`arbitration.v1.InternalService/Arbitrate`); arbitration calls no module.** It
  imports no game module and has no word about flags or reports. `cmd/api/modules_test.go` holds this.
- **The task is the one word arbitration knows about a caller**: a closed set, named once in the proto (`Task`), the
  Postgres enum `task`, and `arbitration.tasks` in the config. A new task is a migration, an enum value and a config
  entry.
- **Three things stay in the game module**, as they change for the game's reasons:
  - the case: what is gathered and how it is rendered (text, pictures, links to pictures);
  - the policy: the instructions file and the answer schema;
  - the effect: what an answer does. Arbitration never reads the answer. It gives back the model's text.

## The call

- **What reaches the API is exactly what the game module sends**, with the task's settings: model, effort, max tokens,
  timeout and retries. Each judge's test compares the body the fake API receives with the body the judge sent before
  arbitration (`testdata/sent_body.json`), and `cmd/api/config_test.go` pins production's task settings to the ones that
  test uses. **A change of a task's settings changes what the model reads**: change the test with it, on purpose.
- **Why no answer is an outcome, not a guess**:
  - no key: nothing is sent, and the game module does what it did with no judge (the operator decides);
  - capped: the task's calls of the last hour are spent (`callsPerHour`, 0 for no cap). The cap is taken before the
    call, so a refused call spends one, as the chat's own cap did;
  - rejected: a 4xx the same request gets again, never retried;
  - unavailable: a timeout, a 429 or a 5xx, answered `Unavailable` so the caller's bus or runner tries again.
- **A refusal and an answer cut short are answers**: the API answered, so the call is recorded.
- **A model needs a price** (`calls/price.go`): the boot refuses a task whose model has none, so every row has a cost.

## The record

- **One row per call the API answered, the same columns for every task** (`calls`): task, subject, model, effort, max
  tokens, the instructions and the schema, the content (pictures included), the API's whole answer, the stop reason,
  the tokens, the dollars, when it was asked and answered, live or backfilled. Enough to send the same request again.
- **An instruction and a schema are kept once, by their SHA-256** (`texts`): every call of a task sends the same
  ones.
- **No time limit.** The record is the eval sets' source, and an old case is still a case.
- **No account id and no network address.** The subject is the game module's id of the case (a submission, a report):
  it is the one link to a person. What the content says about people is what the game module rendered, unchanged:
  the chat's labels (`REPORTED`, `REPORTER`, `P1`) and the players' words, or the name a player typed for a flag and
  its picture.
- **`EraseCall` removes a call's content and answer for good**, for a takedown or a person's request. The row, its
  facts, its instructions and its schema stay, with `erased_at`.
- **A game module keeps its own judgement rows**: what the answer did is the game's fact. Its own count of calls and
  spend went: the record has them.

## Calls from before the record

- **Each game module has a `BackfillJudgeCalls` admin command**: the module renders each case it judged as it would
  send it now, and arbitration records it (`RecordPast`). It has a dry run, never calls the model, and is safe to run
  twice: a subject with any call recorded is skipped, and a backfilled row's id comes from its task and subject.
- **A backfilled row never passes for an exact record**: `origin` is `backfilled`, and it has no model, effort,
  instructions, tokens or cost. Its content is today's rendering of the case, and its answer is what the module's
  judgement row kept, not the model's words.

## Reading the record

- **`ListCalls` (a subject's calls) and `GetCall` (one call) are connector tools.** `GetCall` shows a picture as its
  media type, size and SHA-256: the connector answers text alone.
- **`GetCallPicture` gives a picture's bytes**, hidden from the connector. Call it on the console's listener.
