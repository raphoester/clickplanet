import {useCallback, useState} from "react"
import {PlanetAdmin} from "../clients.ts"
import {useCall, useLast, useRefresh} from "../useCall.ts"
import {Caller, idOf, isAccount} from "./caller.ts"
import {pending, problemOf, revertsOf} from "./reverts.ts"

export const REVERT_READ_MS = 2_000

// One history read supplies both the list and the result of this panel's request. Only the read can be retried.
export function useReverts(planet: PlanetAdmin, caller: Caller) {
    const account = isAccount(caller)
    const id = idOf(caller)
    const [submitting, setSubmitting] = useState(false)
    const [requested, setRequested] = useState<string>()

    // A caller can be a new object on each render. A new request id, however, must always trigger a fresh read.
    const read = useCallback(async (signal: AbortSignal) => ({
        requested, rows: await revertsOf(planet, account ? {accountId: id} : {scope: id}, signal),
    }), [planet, account, id, requested])
    const [call, readAgain] = useCall(read)
    const history = useLast(call)
    const rows = history?.rows
    const awaitingRead = requested !== history?.requested
    const watching = awaitingRead || rows?.some(pending) === true

    const canRefresh = call.state === "done" || (call.state === "failed" && call.refusal === "failed")
    useRefresh(watching && canRefresh, REVERT_READ_MS, readAgain)

    const ask = async (dryRun: boolean) => {
        setSubmitting(true)
        try {
            const {revertId} = await planet.revertPlayer({...caller, dryRun})
            setRequested(revertId)
        } catch (err) {
            // The server may have kept a request even when its reply was lost.
            setRequested(undefined)
            readAgain()
            throw err
        } finally {
            setSubmitting(false)
        }
    }

    const current = rows?.find(row => row.id === requested)
    const problem = requested !== undefined && !awaitingRead ? problemOf(current) : undefined
    const busy = submitting || watching || call.state !== "done"
    return {ask, busy, awaitingRead, current, problem, rows, call, readAgain}
}
