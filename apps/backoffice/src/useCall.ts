import {useCallback, useEffect, useRef, useState} from "react"
import {Failure, failureOf} from "./refusal.ts"
import {usePageVisible} from "./usePageVisible.ts"

export type Call<T> =
    | {state: "loading"}
    | {state: "done", value: T}
    | ({state: "failed"} & Failure)

// `run` must keep its identity between renders (module scope or useCallback), or it runs on every render.
export function useCall<T>(run: (signal: AbortSignal) => Promise<T>): [Call<T>, () => void] {
    const [call, setCall] = useState<Call<T>>({state: "loading"})
    const [attempt, setAttempt] = useState(0)

    useEffect(() => {
        const controller = new AbortController()
        setCall({state: "loading"})
        run(controller.signal).then(
            value => {
                if (!controller.signal.aborted) setCall({state: "done", value})
            },
            (err: unknown) => {
                if (!controller.signal.aborted) setCall({state: "failed", ...failureOf(err)})
            },
        )
        return () => controller.abort()
    }, [run, attempt])

    const again = useCallback(() => setAttempt(n => n + 1), [])
    return [call, again]
}

// Keep the last successful answer visible while refreshing, including when a refresh fails.
export function useLast<T>(call: Call<T>): T | undefined {
    const [last, setLast] = useState<T | undefined>(undefined)

    useEffect(() => {
        if (call.state === "done") setLast(call.value)
    }, [call])

    return call.state === "done" ? call.value : last
}

// Schedule from the last completed read. A hidden page catches up when shown, without overlapping slow calls.
export function useRefresh(ready: boolean, delayMs: number, reload: () => void) {
    const visible = usePageVisible()
    const due = useRef(0)
    useEffect(() => {
        if (ready) due.current = Date.now() + delayMs
    }, [ready, delayMs])

    useEffect(() => {
        if (!ready || !visible) return
        const timer = setTimeout(reload, Math.max(0, due.current - Date.now()))
        return () => clearTimeout(timer)
    }, [ready, visible, reload, delayMs])
}
