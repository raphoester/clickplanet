// ClickPlanet's transport (apps/frontend/src/backends/transport.ts): the API's address and openStream, with no
// connection health.
export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "https://api.countryclicker.com"

// connect-web applies defaultTimeoutMs to streams too; <= 0 turns it off for a call.
export const NO_TIMEOUT = 0

const INITIAL_RECONNECT_DELAY_MS = 500
const MAX_RECONNECT_DELAY_MS = 30_000

// Two of the server's 30s heartbeats missed.
export const SILENCE_LIMIT_MS = 60_000

export type Wakeups = (wake: () => void) => () => void

export const pageWakeups: Wakeups = (wake) => {
    if (typeof document === "undefined") return () => {}

    const onVisibility = () => {
        if (document.visibilityState === "visible") wake()
    }

    document.addEventListener("visibilitychange", onVisibility)
    window.addEventListener("pageshow", wake)
    window.addEventListener("online", wake)

    return () => {
        document.removeEventListener("visibilitychange", onVisibility)
        window.removeEventListener("pageshow", wake)
        window.removeEventListener("online", wake)
    }
}

export type StreamOptions = {
    // The stream answered again after it had answered before: what it sent meanwhile was missed.
    onResumed?: () => void
    wakeups?: Wakeups
    // A refusal a reconnect would only meet again: the stream stops for good, and says so once.
    stopsOn?: (e: unknown) => boolean
    onStopped?: () => void
}

// A stream that reopens whenever it ends or goes silent: 500 ms after it ends, doubling up to 30 s while it fails.
export function openStream<T>(
    open: (signal: AbortSignal) => AsyncIterable<T>,
    onMessage: (message: T) => void,
    what: string,
    {onResumed, wakeups = pageWakeups, stopsOn, onStopped}: StreamOptions = {},
): () => void {
    let controller: AbortController | undefined
    let retryTimer: ReturnType<typeof setTimeout> | undefined
    let silenceTimer: ReturnType<typeof setTimeout> | undefined
    let retryDelayMs = INITIAL_RECONNECT_DELAY_MS
    let heardAt = Date.now()
    let stopped = false
    let wasLive = false

    const scheduleReconnect = () => {
        if (stopped || retryTimer !== undefined) return
        retryTimer = setTimeout(() => {
            retryTimer = undefined
            void connect()
        }, retryDelayMs)
        retryDelayMs = Math.min(retryDelayMs * 2, MAX_RECONNECT_DELAY_MS)
    }

    const silentFor = () => Date.now() - heardAt

    const watchSilence = () => {
        if (silenceTimer !== undefined) clearTimeout(silenceTimer)
        silenceTimer = setTimeout(() => {
            silenceTimer = undefined
            if (controller === undefined) return
            if (silentFor() >= SILENCE_LIMIT_MS) {
                reopen()
            } else {
                watchSilence()
            }
        }, SILENCE_LIMIT_MS - silentFor())
    }

    const reopen = () => {
        if (stopped) return

        if (retryTimer !== undefined) clearTimeout(retryTimer)
        retryTimer = undefined
        retryDelayMs = INITIAL_RECONNECT_DELAY_MS

        const stale = controller
        controller = undefined
        stale?.abort()

        void connect()
    }

    const connect = async () => {
        if (stopped) return

        const attempt = new AbortController()
        controller = attempt
        heardAt = Date.now()
        watchSilence()

        let first = true
        try {
            for await (const message of open(attempt.signal)) {
                heardAt = Date.now()
                retryDelayMs = INITIAL_RECONNECT_DELAY_MS
                if (first) {
                    first = false
                    if (wasLive) onResumed?.()
                    wasLive = true
                }
                try {
                    onMessage(message)
                } catch (e) {
                    console.error(`${what} message dropped`, e)
                }
            }
        } catch (e) {
            if (stopped || attempt.signal.aborted) return
            if (stopsOn?.(e)) {
                stop()
                onStopped?.()
                return
            }
            // A drop reopens on its own, as during a server restart: a warning, not an error.
            console.warn(`${what} stream dropped, reopening`, e)
        } finally {
            // connect-es drops return() from a stream's iterator: leaving the loop leaves the fetch open.
            attempt.abort()
        }

        if (controller !== attempt) return
        controller = undefined
        scheduleReconnect()
    }

    const stopWaking = wakeups(() => {
        if (stopped) return
        if (retryTimer !== undefined || silentFor() >= SILENCE_LIMIT_MS) reopen()
    })

    const stop = () => {
        stopped = true
        stopWaking()
        if (retryTimer !== undefined) clearTimeout(retryTimer)
        if (silenceTimer !== undefined) clearTimeout(silenceTimer)
        controller?.abort()
        controller = undefined
    }

    void connect()

    return stop
}
