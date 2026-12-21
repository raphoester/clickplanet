import {useCallback, useState} from "react"
import {CLIENTS, Decisions} from "../clients.ts"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {When} from "../components/When.tsx"
import {DecisionFacts, ListDecisionsResponse, Origin} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {wordsOf} from "../refusal.ts"
import {useCall} from "../useCall.ts"
import {Answer, Evidence, Formatted} from "./Evidence.tsx"
import {decisionLink, subjectLink, taskLink} from "./links.ts"
import {DecisionSource, WrongDecision} from "./WrongDecision.tsx"

type Props = {decisions: Decisions}

export function DecisionsView({opened, decisions = CLIENTS.decisions}: {opened: string, decisions?: Decisions}) {
    if (!opened) return <Tasks decisions={decisions}/>
    if (opened.startsWith("task/")) return <Task key={opened} taskName={opened.slice(5)} decisions={decisions}/>
    return <Decision key={opened} decisionId={opened} decisions={decisions}/>
}

const usd = new Intl.NumberFormat("en-US", {style: "currency", currency: "USD", maximumFractionDigits: 6})

function Tasks({decisions}: Props) {
    const read = useCallback((signal: AbortSignal) => decisions.listTasks({}, {signal}), [decisions])
    const [call, retry] = useCall(read)
    if (call.state === "loading") return <p className="muted">Loading…</p>
    if (call.state === "failed") return <FailureNotice failure={call} onRetry={retry}/>
    if (!call.value.tasks.length) return <p className="muted">No decisions yet.</p>
    return <section className="panel decision-tasks">
        <table className="table">
            <thead><tr><th>Task</th><th>Decisions</th><th>Marked wrong</th><th>Last decision</th><th>Cost</th></tr></thead>
            <tbody>{call.value.tasks.map(task => <tr key={task.taskName}>
                <td><a href={taskLink(task.taskName)}>{task.taskName}</a></td>
                <td data-label="Decisions">{task.decisions.toLocaleString()}</td>
                <td data-label="Marked wrong">{task.markedWrong.toLocaleString()}</td>
                <td data-label="Last decision"><When at={task.lastDecisionAt}/></td>
                <td data-label="Cost">{usd.format(task.dollars)}</td>
            </tr>)}</tbody>
        </table>
    </section>
}

function Task({decisions, taskName}: Props & {taskName: string}) {
    const [wrong, setWrong] = useState(false)
    return <div className="detail decision-page">
        <a href="#/decisions">← All tasks</a>
        <section className="panel">
            <div className="panel-head">
                <h2>{taskName}</h2>
                <label className="check">
                    <input type="checkbox" checked={wrong} onChange={event => setWrong(event.target.checked)}/>
                    Marked wrong only
                </label>
            </div>
            <List key={String(wrong)} decisions={decisions} taskName={taskName} wrong={wrong}/>
        </section>
    </div>
}

function List({decisions, taskName, wrong}: Props & {taskName: string, wrong: boolean}) {
    const page = useCallback((cursor: string, signal?: AbortSignal) =>
        decisions.listDecisions({taskName, markedWrongOnly: wrong, cursor, limit: 50}, {signal}),
    [decisions, taskName, wrong])
    const [call, retry] = useCall(useCallback((signal: AbortSignal) => page("", signal), [page]))
    const [more, setMore] = useState<ListDecisionsResponse[]>([])
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState("")
    if (call.state === "loading") return <p className="muted">Loading…</p>
    if (call.state === "failed") return <FailureNotice failure={call} onRetry={retry}/>
    if (!call.value.decisions.length) return <p className="muted">{wrong ? "None marked wrong." : "No decisions."}</p>
    const pages = [call.value, ...more]
    const cursor = pages.at(-1)?.nextCursor
    const loadMore = async () => {
        if (!cursor) return
        setLoading(true)
        setError("")
        try {
            const next = await page(cursor)
            setMore(previous => [...previous, next])
        } catch (error) {
            setError(wordsOf(error))
        } finally {
            setLoading(false)
        }
    }
    return <>
        <ol className="decision-list">
            {pages.flatMap(p => p.decisions).map(facts => <li key={facts.decisionId}>
                <a href={decisionLink(facts.decisionId)}>
                    <When at={facts.answeredAt ?? facts.askedAt}/>
                    <div className="decision-subject">
                        <strong>{facts.subject || "Decision"}</strong>
                        {facts.excerpt && <div dir="auto">{facts.excerpt}</div>}
                    </div>
                    <span className="muted">{modelOf(facts)}</span>
                    {facts.erasedAt && <span>Erased</span>}
                    {facts.mark && <span className="decision-wrong">Marked wrong</span>}
                </a>
            </li>)}
        </ol>
        {error && <p role="alert">{error}</p>}
        {cursor && <button className="button" type="button" disabled={loading} onClick={loadMore}>
            {loading ? "Loading…" : "Show more"}
        </button>}
    </>
}

function modelOf(facts: DecisionFacts) {
    if (facts.origin === Origin.BACKFILLED) return "Reconstructed"
    return [facts.model, usd.format(facts.dollars)].filter(Boolean).join(" · ")
}

function Decision({decisions, decisionId}: Props & {decisionId: string}) {
    const read = useCallback((signal: AbortSignal) => decisions.getDecision({decisionId}, {signal}), [decisions, decisionId])
    const [call, reload] = useCall(read)
    if (call.state === "loading") return <p className="muted">Loading…</p>
    if (call.state === "failed") return <FailureNotice failure={call} onRetry={reload}/>
    const decision = call.value
    const {facts, instructions, answerSchema, answer} = decision
    if (!facts) return <p>Decision unavailable.</p>
    const {taskName, subject, erasedAt} = facts
    const link = subjectLink(taskName, subject)
    return <article className="detail decision-page">
        <div className="panel-head">
            <a href={taskLink(taskName)}>← {taskName}</a>
            {link ? <a href={link}>{taskName === "flags.submission" ? "Flag submission" : "Report"} · {subject}</a> : <span>{subject}</span>}
        </div>
        <div className="decision-case">
            {!erasedAt && <section className="panel">
                <h2>Evidence</h2>
                <Evidence decision={decision} decisions={decisions}/>
            </section>}
            <section className="panel">
                {erasedAt ? <h2>Erased <When at={erasedAt}/></h2> : <>
                    <h2>Answer</h2>
                    {facts.stopReason === "refusal" ? <span>Model refused</span> : <>
                        {facts.stopReason === "max_tokens" && <span>Answer cut short</span>}
                        {answer ? <Answer decision={decision}/> : <span>{facts.stopReason || "No answer"}</span>}
                    </>}
                </>}
                <div className="muted decision-model">
                    <span>{modelOf(facts)}</span>
                    <When at={facts.answeredAt ?? facts.askedAt}/>
                </div>
                <DecisionSource decisions={decisions} onMarked={reload}>
                    <WrongDecision id={decisionId} facts={facts} showLink={false}/>
                </DecisionSource>
                {!!instructions.length && <details>
                    <summary>Instructions</summary>
                    {instructions.map(({text}, i) => <p className="text" key={i}>{text}</p>)}
                </details>}
                {answerSchema && <details><summary>Answer format</summary><Formatted text={answerSchema}/></details>}
                {!erasedAt && answer && <details><summary>Full answer</summary><Formatted text={answer}/></details>}
            </section>
        </div>
    </article>
}
