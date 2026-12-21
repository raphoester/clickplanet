# Evaluating moderation decisions

The [backoffice](../../backoffice/docs/evaluations.md) shows what happened and records reviews. [Arbitration](arbitration.md)
owns evidence, queues, labels, splits, budgets and comparisons. A shadow call can only write an evaluation attempt.
There is no port to a live command, moderation store or outbox.

## Which outcomes count

The game modules periodically publish their deployed instructions and answer schema to
`arbitration.v1.InternalService/SyncEvaluations`. Each reads a bounded page of its own subjects, sends back
decisions and projects any completed trials with its own code. Repeating a sync is safe. Service restarts
resume from Postgres. A case is unique per task and subject, so retries do not add votes.

| Task | Primary decision | Imported reference | What a replay can assess |
| --- | --- | --- | --- |
| Flags | Verdict kept by flags | Answered appeal, a decision on an unsure submission or removal of the unchanged flag | Approve, reject or refer, including validation of a rejection |
| Chat | The applied judgement: nothing wrong, offence, severe or left open | Support outcome excluding automatic closures and protected escalations | Dismiss, offence, severe or refer. An imported “act” accepts either severity |
| Account rotation | Advisory only | A closed cheating report, with action treated as grounds to investigate | Whether investigation was warranted, never proof of cheating |

**A chat decision is how bad the message is, never the penalty.** The model says only that; the penalty comes from the
player's history by a fixed rule in chat (see [Chat](chat.md)). Grading the penalty would grade that rule, and would
ask a reviewer to do the game's job. Spam counts as an offence. A trial that names no message the live judge could
have removed is a referral.

An ordinary approval, a rejection left unchallenged, and agreement between two models provide **no reference**.
Expiry carries no signal. Removing an opened flag supplies an implicit rejection only while the name, picture,
crop and capital still match its submission. Restoring it retracts that signal.
Support returns only outcomes for named reports, excluding comments prefixed by `Claude judge:`. Imported decisions
can reflect earlier advice or an operator tool and are a selected sample. Subsequent corrections refresh the
imported outcome. If a report is later removed, its recorded outcome remains. An explicit review always wins.

The blind queue sends evidence without predictions or reasons. A signed-in operator can label, set aside or pin
a case. The server checks the displayed revision. Changing the verdict after seeing the answer counts as a
correction. The separate blind score counts first, unassisted labels. Disagreements are a useful way to find
errors and a biased way to estimate their frequency. The headline ratio excludes cases where the judge referred
the decision. The detailed totals also count referrals, unsafe decisions, wrong severities and messages wrongly called severe.

A flag or chat case points at its captured call. `EraseCall` also clears the local decision inputs, deletes
derived text, hides the review and invalidates affected trials. Reconstructed examples are opt-in for reading.
An imported “act” reference or an older prediction that recorded only a penalty matches either severity.
These matches establish agreement on taking action alone.

## Optional model work

`arbitration.evaluations` in the VPS configuration controls all paid evaluation work. Disabling it or removing
the API key stops that work. Reading and reviewing cases continues. The production defaults are in
[backend.yaml](../../../deploy/vps/backend.yaml).

- The second judge advises on a pending paid flag the first judge found uncertain, an ordinary chat doubt,
  or a new, open [account rotation case](antibot.md#a-cheating-report-freezes-its-evidence). Open cases take
  priority, up to two starts per rolling hour. They must be recent and unresolved. An appeal, a provider refusal,
  child safety, self-harm or an escalation after a day mute stays with a person.
- Starting at 02:00 UTC, sample up to one unlabelled automatic flag and one chat verdict per UTC day from
  the past seven days. The daily shuffle is stable across restarts. An audit stays hidden until reviewed.
- A one-time calibration samples up to three previously settled cases per task. For the two live judges it uses
  tuning cases only. An account rotation check uses a live freeze. Every subject gets at most one advisory
  attempt across these three routes. Their outcomes never label another model.
- One worker claims one call at a time. A transaction lock protects the reservation including in-flight work.
  Each reservation allows for uncached input, image and output tokens. After a response, the local price table
  converts measured usage to dollars. An uncertain charge retains its reservation. An interrupted or unreadable
  answer fails the trial. No automatic provider retries run on this path.
- Stop optional work at $2 in evaluation spend per UTC month, $1 per comparison, or $10 in combined arbitration
  spend for the month. These guardrails use the configured price table. They leave live moderation running and
  exclude other AI products. The day and calibration quotas are separate from the open-case rate limit.

## Changing a prompt or model

Run from `apps/backend` with `CLICKPLANET_SSH` set to the VPS login already used by the clips job.
The default preview is free. Only the two explicit comparison modes can incur charges.

```sh
go run ./cmd/eval -task flags
go run ./cmd/eval -task chat -mode tune -max-dollars 0.25
go run ./cmd/eval -task chat -mode gate -max-dollars 1
```

`-root` is a repository containing proposed settings. `-base` compares against a trusted checkout first and
verifies the deployment matches it. `-key` reuses a run for the same task, mode and pair of policies. A changed
budget under the same key is rejected. Without a key each invocation is a new request.

1. New eligible labels are shuffled inside their batch. The smaller set gets priority, then assignments alternate,
   starting with a held-out case. Later imports do not move earlier examples. A required pin leaves both sets.
   Unpinning returns it to tuning because its result was visible. Reconstructed, protected and missing verdicts
   have no paid split.
2. Freeze the current and proposed model, effort, token cap, instructions, schema and the references at start.
   At most 100 cases per run, oldest first with required cases first. More than 100 required cases blocks a run.
   Tuning spends one call per arm and case. A gate spends three per arm, tests pins and held-out examples,
   and needs a nonempty held-out set. The production decision code projects both arms. Changes to Go rules or
   schemas also need ordinary fixture tests. No proposed executable code runs against production evidence.
3. Require all three trials of every pin to match. No case may lose matches. Unsafe decisions fail the candidate,
   as does an increase in wrong approvals, wrong rejections, wrong or missed actions, wrong severities, messages wrongly called severe
   or unnecessary referrals. Partial results, erasures and budget stops cannot pass. A pass on a tiny set is
   weak evidence. Check the counts.
4. [The pull request check](../../../.github/workflows/check-judges.yml) builds the trusted base runner and reads
   only the proposed instruction files, moderation policy and judge settings as data. It skips unrelated changes.
   The comparison runs inside the backend via the private console. Only aggregate counts go into the job summary.
   No paid comparison can start from the browser or a connected AI. Only pinned and tuning flips are inspectable
   in the backoffice.
