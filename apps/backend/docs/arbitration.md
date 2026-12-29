# Arbitration

A module owns the question, the meaning of the answer and every consequence. Arbitration owns the model
request and its record. It never interprets the answer. A new task needs no release of arbitration.

## What makes a decision

A task name has two parts, the module and its job, separated by a dot. Arbitration checks the spelling alone.
The same subject can occur in different tasks and can have several decisions. Only the decision id identifies
the answer that actually drove a change.

The first request works with `arbitration.defaults`. A named entry in `arbitration.tasks` supplies the complete
settings for that task. Each name spends its own allowance, including names that share the defaults. The
hourly limit counts starts in the preceding hour. PostgreSQL reserves each start before the request so a restart
cannot replenish the allowance. Zero means unlimited. The model must have a price at boot
so every new decision has a cost. The production settings and the judges' captured request bodies are pinned
together because changing either can change a ruling.

Every response from the model gets a decision id, even a refusal or a truncated answer. A missing key, an
exhausted allowance and a request the provider refuses produce no decision. A transient failure reaches the
caller as unavailable. Only recorded decisions contribute to the discovered tasks and their totals.

## Model requests

The module selects one adapter at startup. An empty `arbitration.provider` or `openai` selects the OpenAI
Responses API with `gpt-6-luna` and the key in `arbitration.openai`. To switch back, set the provider to
`anthropic`, supply the key in `arbitration.anthropic` and set the default and every named task to a priced
Claude model such as `claude-haiku-5-5`. Switching requires a restart. Incompatible models fail validation.
A missing key, a failed request and a refusal never send evidence to the other provider.

For OpenAI, the caller supplies a strict JSON schema. Blank lines separate the instructions before the evidence.
Marking the final instruction as cached sets an [explicit cache breakpoint](https://developers.openai.com/api/docs/guides/prompt-caching)
after the whole instruction prefix. This lets two chat reports reuse the moderation policy without putting the
conversation in that prefix. Text, inline pictures as data URLs and linked pictures keep their original order.

The request sets `store: false`. Arbitration keeps the raw response locally, including refusals and incomplete
answers. A refusal has no category. Only a completed structured answer supplies a ruling to the caller.
The [model rates](https://developers.openai.com/api/docs/models/gpt-6-luna) apply to separate counts for ordinary
input, cache writes, cache reads and output. Above 272,000 total input tokens the higher rates cover the entire
request. Past decisions retain the model and cost originally recorded for them.

## When an operator finds a mistake

A mark is final. Its optional note may contain up to 500 characters. When operators race,
the first committed note, time and choice to learn win. The choice
to learn is for later prompt work. It has no bearing on the response to a mistake.

Arbitration records the mark and `DecisionMarkedWrong` in one transaction. Losing that fact could leave an
incorrect action in force indefinitely, so it travels through the [outbox](composite-layer.md). Consumers
can hear it more than once or after a person has intervened. Each checks the task, subject, decision id and
current state in its own language. Arbitration has no route back into those modules. A marked decision
remains visible even when there is no action to undo.

For [flag submissions](flags.md#the-judge), a wrong rejection can become an approval without opening the flag
or releasing held time. Approval answers an existing appeal without creating one. A wrong approval before
opening becomes a rejection. For a paid flag still in its
original opening, Flags removes it and replaces spent credits. Shop returns eligible purchases in Shekels
and stops future charges. Only support decides whether to refund real money for an opened flag. The operator's
note stays private. An unsure verdict or a superseded decision changes nothing.

## Evidence and privacy

The subject is a case id. Callers must omit personal identifiers from the evidence they render. Instructions
and schemas are shared by content hash. The record retains the request, answer, usage and price without an
age limit. Historical reconstructions are labelled backfilled because their exact prompts and costs are unknown.
Erasing a decision destroys its content and answer while preserving its facts and mark. The connector shows a picture's type,
size and hash. Ask for the picture separately to get its bytes as base64.
