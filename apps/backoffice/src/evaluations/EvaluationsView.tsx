import {useCallback, useState} from "react"
import {CLIENTS, Clients, Evaluations} from "../clients.ts"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {timeOf} from "../components/time.ts"
import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {Queue, Scorecard as Totals} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {useCall, useLast} from "../useCall.ts"
import {decision, link, locationOf, queues, tasks} from "./decisions.ts"
import {Review} from "./Review.tsx"
import {Scorecard} from "./Scorecard.tsx"
import "./evaluations.css"

type Props = {opened: string, onOpen: (item: string) => void, clients?: Clients}

export function EvaluationsView({opened, onOpen, clients = CLIENTS}: Props) {
    const {task, queue, includeBackfilled, id} = locationOf(opened)
    const key = link(task, queue, includeBackfilled)
    return <div className="evaluations">
        <div className="eval-row">
            <div className="segmented" role="group" aria-label="Judge">
                {tasks.map(t => <button key={t.task} type="button" aria-pressed={t.task === task}
                    onClick={() => onOpen(link(t.task))}>{t.label}</button>)}
            </div>
            <span className="muted">Reviews only affect evaluation scores.</span>
        </div>
        <Inbox key={key} task={task} queue={queue} includeBackfilled={includeBackfilled} id={id}
            evaluations={clients.evaluations} onOpen={onOpen}/>
    </div>
}

function size(q: Queue, s?: Totals) {
    switch (q) {
    case Queue.BLIND: return s?.blind
    case Queue.DISAGREEMENTS: return s?.disagreements
    case Queue.SKIPPED: return s?.skipped
    case Queue.REVIEWED: return s?.reviewed
    }
}

function introduction(queue: Queue, task: Task) {
    if (queue === Queue.DISAGREEMENTS) return "Two judges disagreed on an automatic decision. Choose independently to reveal their answers."
    if (queue === Queue.REVIEWED) return "Appeals and moderation decisions appear here automatically. You can correct an outcome after checking the evidence."
    if (queue === Queue.SKIPPED) return "These examples stay out of the scores until you review them."
    if (task === Task.CHEATING_REPORT) return "Assess whether the activity warrants investigation. A suggestion can never close a report or ban a player."
    return "Decide from the captured evidence. Save to reveal the judge’s answer, or set the case aside."
}

type InboxProps = ReturnType<typeof locationOf> & {evaluations: Evaluations, onOpen: Props["onOpen"]}

function Inbox({task, queue, includeBackfilled, id, evaluations, onOpen}: InboxProps) {
    const [pages, setPages] = useState([""])
    const after = pages[pages.length - 1]
    const [selected, select] = useState(id)
    const read = useCallback((signal: AbortSignal) =>
        evaluations.listEvaluations({task, queue, includeBackfilled, after}, {signal}),
    [evaluations, task, queue, includeBackfilled, after])
    const [call, refresh] = useCall(read)
    const last = useLast(call)
    const data = call.state === "done" ? call.value : last
    const s = data?.score
    const items = data?.items ?? []
    const current = id || selected || items[0]?.id || ""
    const index = items.findIndex(item => item.id === current)
    const choose = (item: string) => {
        select(item)
        if (id) onOpen(link(task, queue, includeBackfilled, item))
    }
    const changePage = (newPages: string[]) => {
        choose("")
        setPages(newPages)
    }
    const next = index === -1 ? items[0]?.id : items[index + 1]?.id
    const following = data?.next
    const advance = next ? () => choose(next) : following ? () => changePage([...pages, following]) : undefined
    const rotation = task === Task.CHEATING_REPORT
    const onSaved = () => {
        select(current)
        refresh()
    }
    if (call.state === "failed" && !last) return <FailureNotice failure={call} onRetry={refresh}/>
    if (!data) return <p role="status">Loading scores…</p>
    return <>
        <Scorecard data={data} task={task} history={includeBackfilled}
            inspect={item => onOpen(link(task, Queue.REVIEWED, false, item))}/>
        <div className="eval-row">
            <div className="segmented" role="group" aria-label="Review queue">
                {queues.filter(q => !rotation || q.queue !== Queue.DISAGREEMENTS).map(q =>
                    <button key={q.key} type="button" aria-pressed={q.queue === queue}
                        onClick={() => onOpen(link(task, q.queue, includeBackfilled))}>
                        {q.label} <span>{size(q.queue, s) ?? 0}</span>
                    </button>,
                )}
            </div>
            <div className="eval-row">
                {!rotation && (!!s?.backfilled || includeBackfilled) && <label>
                    <input type="checkbox" checked={includeBackfilled}
                        onChange={event => onOpen(link(task, queue, event.target.checked))}/>
                    {" "}Include reconstructed ({s?.backfilled ?? 0})
                </label>}
                <button type="button" className="button-small" disabled={call.state === "loading"} onClick={refresh}>Refresh scores</button>
            </div>
        </div>
        {call.state === "failed" && <FailureNotice failure={call} onRetry={refresh}/>}
        <div className="eval-row">
            <p className="eval-guide">{introduction(queue, task)}</p>
            <div className="eval-row">
                {pages.length > 1 && <button type="button" className="button-small" onClick={() => changePage(pages.slice(0, -1))}>Previous page</button>}
                {items.length > 0 && <select aria-label="Choose case" value={current} onChange={event => choose(event.target.value)}>
                    {index < 0 && <option value={current}>Current case</option>}
                    {items.map((item, i) => <option key={item.id} value={item.id}>
                        {i + 1}. {item.capturedAt && timeOf(item.capturedAt.toDate())}{item.reference ? " · " + decision[item.reference] : ""}
                    </option>)}
                </select>}
                {following && <button type="button" className="button-small" onClick={() => changePage([...pages, following])}>More cases</button>}
            </div>
        </div>
        {current ? <Review key={current} id={current} evaluations={evaluations}
            onSaved={onSaved} next={call.state === "done" ? advance : undefined}/>
            : <div className="eval-empty" role="status">
                <strong>{queue === Queue.DISAGREEMENTS ? "No open disagreements" : "No cases in this queue"}</strong>
                <p>{s?.cases ? "Switch queues to see other cases." : "Cases appear as the game records decisions."}</p>
            </div>}
    </>
}
