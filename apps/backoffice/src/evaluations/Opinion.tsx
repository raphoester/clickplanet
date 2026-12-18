import {useCallback, useState} from "react"
import {Evaluations} from "../clients.ts"
import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {Decision} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {useCall, useLast, useRefresh} from "../useCall.ts"
import {decision} from "./decisions.ts"
import {Activity} from "./Evidence.tsx"
import "./evaluations.css"

// Optional and read-only. A missing or failed opinion must leave the usual moderation controls intact.
export function Opinion({evaluations, task, subject}: {evaluations: Evaluations, task: Task, subject: string}) {
    const read = useCallback((signal: AbortSignal) => evaluations.getOpinion({task, subject}, {signal}), [evaluations, task, subject])
    const [call, refresh] = useCall(read)
    const result = useLast(call)
    // An operator may open a report before the first sync has even queued its opinion.
    const [attempts, setAttempts] = useState(0)
    const check = useCallback(() => {
        setAttempts(n => n + 1)
        refresh()
    }, [refresh])
    const waiting = !!result && !result.unavailable && result.opinion === Decision.UNSPECIFIED
    useRefresh(call.state === "done" && waiting && attempts < (result?.pending ? 15 : 6), 20_000, check)
    if (!result || call.state === "failed") return null
    if (result.pending) return <p className="muted" role="status">A second opinion is pending. You can decide now.{" "}
        {attempts >= 15 && <button type="button" className="button-small" onClick={refresh}>Check again</button>}
    </p>
    if (result.unavailable) return <p className="muted">The second opinion was unavailable.</p>
    if (result.opinion === Decision.UNSPECIFIED) return null
    return (
        <aside className="notice" aria-label="AI second opinion">
            <strong>AI suggestion · {decision[result.opinion]}</strong>
            <p className="text">{result.reason}</p>
            <small className="muted">{result.model} · Advisory only.{" "}
                {task === Task.CHEATING_REPORT
                    ? "A1 is the reported account. Verify the activity before acting. A shared network alone proves nothing."
                    : "Check the evidence before deciding."}
            </small>
            {task === Task.CHEATING_REPORT && result.activity && <details>
                <summary>Check the activity at report time</summary>
                <Activity text={result.activity}/>
            </details>}
        </aside>
    )
}
