import {When} from "../components/When.tsx"
import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {EvaluationRun, ListEvaluationsResponse, Score} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {decision} from "./decisions.ts"

function ratio(s?: Score) {
    return s?.total ? s.correct + " / " + s.total : "—"
}

function Outcome({name, score, task}: {name: string, score?: Score, task: Task}) {
    if (!score?.total) return <p className="muted">{name} · No matched reviews yet</p>
    const flags = task === Task.FLAG_SUBMISSION
    const rotation = task === Task.CHEATING_REPORT
    const categories = [
        [score.correct, "matched"],
        [score.deferred, "unnecessary referrals"],
        [score.unsafe, "needed a person"],
        [score.wrongApprovals, "wrong approvals"],
        [score.wrongRejections, "wrong rejections"],
        [score.wrongActions, rotation ? "unnecessary investigations" : "unnecessary actions"],
        [score.missedActions, rotation ? "missed investigations" : "missed actions"],
        [score.wrongSteps, "wrong penalties"],
    ] as const
    return <div>
        <strong>{name}</strong>
        <p>{categories.filter(([n]) => n > 0).map(([n, word]) => n + " " + word).join(" · ")}</p>
        {!rotation && !flags && score.wrongMutes > 0 && <p className="eval-caution">{score.wrongMutes} of the errors involved a mute.</p>}
    </div>
}

function Comparison({run, inspect}: {run: EvaluationRun, inspect: (id: string) => void}) {
    const ready = run.status === "pass" || run.status === "fail" || run.status === "tuning"
    return <article className="eval-run">
        <div className="eval-row">
            <strong>{run.tuning ? "Tuning" : "Release check"} · {run.status}</strong>
            <When at={run.startedAt}/>
        </div>
        <p>{run.model} · {run.cases} cases · {run.complete}/{run.calls} answers · ${run.dollars.toFixed(3)}
            {run.failed > 0 && <span className="eval-caution"> · {run.failed} failed</span>}</p>
        <p className="muted">Policy {run.basePolicy.slice(0, 10)} → {run.candidatePolicy.slice(0, 10)}
            {" · "}{run.pinned} required · {run.holdout} held out · {run.exactSteps} exact penalties</p>
        {ready && <>
            <p>Current matches {ratio(run.baseline)} · Proposed matches {ratio(run.candidate)}</p>
            <p>{run.regressions} worse · {run.improvements} better · {run.brokenPins} required cases broken</p>
            {run.flips.map((flip, i) => <details key={flip.id}>
                <summary>Case {i + 1} · {flip.pinned ? "Required" : "Expected"} · {decision[flip.expected]}</summary>
                <p>Current · {flip.baseline.map(d => decision[d]).join(" / ")}</p>
                <p>Proposed · {flip.candidate.map(d => decision[d]).join(" / ")}</p>
                <button type="button" className="button-small" onClick={() => inspect(flip.id)}>Inspect evidence</button>
            </details>)}
        </>}
    </article>
}

type Props = {data: ListEvaluationsResponse, task: Task, history: boolean, inspect: (id: string) => void}

export function Scorecard({data, task, history, inspect}: Props) {
    const s = data.score
    if (!s) return null
    const rotation = task === Task.CHEATING_REPORT
    const matched = rotation ? s.senior : s.original
    return <section className="eval-score" aria-label="Quality scorecard">
        <dl className="eval-numbers">
            <div><dt>Captured</dt><dd>{s.cases}</dd><small>{history ? s.backfilled + " reconstructed" : "At decision time"}</small></div>
            <div><dt>Known outcomes</dt><dd>{s.reviewed}</dd><small>{s.imported} from moderation</small></div>
            <div><dt>{rotation ? "AI matches" : "Live judge matches"}</dt><dd>
                {matched?.decided ? matched.decidedCorrect + " / " + matched.decided : "—"}</dd>
                <small>{matched?.decided ? "Excludes referrals" : "No scored verdicts yet"}</small></div>
            <div><dt>{rotation ? "AI suggestions" : "Sent for review"}</dt><dd>{rotation ? s.opinions : s.deferred}</dd>
                <small>{rotation ? "Advisory only" : s.missing + " missing a verdict"}</small></div>
            {rotation ? <div><dt>Referred</dt><dd>{s.senior?.deferred ?? 0}</dd><small>On reviewed cases</small></div>
                : <div className="eval-disagreements"><dt>Disagreements</dt><dd className={s.disagreements ? "eval-caution" : ""}>{s.disagreements}</dd>
                    <small>Waiting for a verdict</small></div>}
        </dl>
        {!rotation && !s.independent?.total && <p className="eval-baseline">
            No blind reviews yet. Appeals and referrals alone cannot tell us how often the judge is right overall.
        </p>}
        <details className="eval-breakdown">
            <summary>Quality by source, comparisons and spending</summary>
            <p>Appeals and referrals concentrate difficult cases. These counts describe the reviewed subset.
                {history && " Reconstructed examples may have changed since the original decision."}</p>
            <div className="eval-columns">
                {!rotation && <Outcome name="Live judge" score={s.original} task={task}/>}
                {!rotation && <Outcome name="Live judge on blind reviews" score={s.independent} task={task}/>}
                <Outcome name={rotation ? "AI suggestions" : "Second opinions"} score={s.senior} task={task}/>
            </div>
            {!rotation && <p>{s.pinned} required cases · {s.tuning} for tuning · {s.holdout} held out.
                {" "}Reconstructed and sensitive cases stay out of paid comparisons.</p>}
            {data.runs.map(run => <Comparison key={run.id} run={run} inspect={inspect}/>)}
            {!rotation && data.runs.length === 0 && <p className="muted">No comparisons yet. A prompt or model change triggers a release check.</p>}
            <p>Active {rotation ? data.seniorModel : data.model || "policy pending"}{!rotation && data.seniorModel && " · Second opinion " + data.seniorModel}
                {data.policy && " · " + data.policy.slice(0, 10)}</p>
            <p className="muted">{data.enabled ? "Evaluations on" : "Paid evaluations off"} · {data.pending} pending · {data.failed} failed this month</p>
            <p className="muted">This month across all judges, including reservations · Evaluations ${data.monthCost.toFixed(3)} / ${data.monthLimit}
                {" · "}Live ${data.liveCost.toFixed(3)}. Optional calls stop at ${data.arbitrationLimit} combined.</p>
        </details>
    </section>
}
