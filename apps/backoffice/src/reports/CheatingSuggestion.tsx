import {Code, ConnectError} from "@connectrpc/connect"
import {useCallback} from "react"
import {AntibotAdmin, Decisions} from "../clients.ts"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {DecisionSource, WrongDecision} from "../decisions/WrongDecision.tsx"
import {useCall} from "../useCall.ts"

export function CheatingSuggestion({antibot, decisions, reportId}: {antibot: AntibotAdmin, decisions: Decisions, reportId: string}) {
    const read = useCallback(async (signal: AbortSignal) => {
        try {
            return await antibot.getCheatingCase({reportId}, {signal})
        } catch (error) {
            const {code} = ConnectError.from(error)
            if (code !== Code.NotFound && code !== Code.Unimplemented) throw error
        }
    }, [antibot, reportId])
    const [call, retry] = useCall(read)
    if (call.state === "failed") return <FailureNotice failure={call} onRetry={retry}/>
    if (call.state !== "done" || (!call.value?.suggestion && !call.value?.decisionId)) return null
    const {suggestion, why, decisionId} = call.value
    return <aside aria-label="Antibot suggestion">
        <strong>Antibot suggestion · {suggestion || "No answer"}</strong>
        {why && <p className="text">{why}</p>}
        <DecisionSource decisions={decisions} onMarked={retry}>
            <WrongDecision id={decisionId}/>
        </DecisionSource>
    </aside>
}
