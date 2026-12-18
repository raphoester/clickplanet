import {useCallback} from "react"
import {Evaluations} from "../clients.ts"
import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {Queue} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {hashOf} from "../navigation.ts"
import {useCall, useLast, useRefresh} from "../useCall.ts"
import {link} from "./decisions.ts"

export function ReviewReminder({evaluations}: {evaluations: Evaluations}) {
    const read = useCallback((signal: AbortSignal) => evaluations.getEvaluationOverview({}, {signal}), [evaluations])
    const [call, refresh] = useCall(read)
    useRefresh(call.state !== "loading", 120_000, refresh)
    const overview = useLast(call)
    if (!overview) return null
    const {flagDisagreements, chatDisagreements, needsFirstFlagReview} = overview
    const total = flagDisagreements + chatDisagreements
    if (total === 0 && !needsFirstFlagReview) return null
    const href = (task: Task, queue: Queue) => hashOf({page: "evals", item: link(task, queue)})
    return (
        <aside className="notice" aria-label="AI evaluations">
            <strong>AI evaluations</strong>{" "}
            {total > 0 ? <>
                · The judges disagreed on {total === 1 ? "one decision" : total + " decisions"}.{" "}
                {flagDisagreements > 0 && <a href={href(Task.FLAG_SUBMISSION, Queue.DISAGREEMENTS)}>Review flags ({flagDisagreements})</a>}{" "}
                {chatDisagreements > 0 && <a href={href(Task.CHAT_REPORT, Queue.DISAGREEMENTS)}>Review chat ({chatDisagreements})</a>}
            </> : <>
                · Most automatic approvals have no human verdict.{" "}
                <a href={href(Task.FLAG_SUBMISSION, Queue.BLIND)}>Start a blind flag review</a>
            </>}
        </aside>
    )
}
