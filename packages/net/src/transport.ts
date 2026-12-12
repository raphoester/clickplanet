import {pause} from "./pause.ts"
import {Code, ConnectError, Interceptor} from "@connectrpc/connect";
import {outcomeOf} from "./connection.ts";

export type Config = {
    baseUrl: string
    timeoutMs?: number
    interceptors?: Interceptor[]
}

// connect-web applies defaultTimeoutMs to streams too; <= 0 turns it off for a call.
export const NO_TIMEOUT = 0

type Retries = {
    attempts: number
    delayBefore: (attempt: number) => number
    worthRetrying: (e: unknown) => boolean
}

const READS: Retries = {
    attempts: 8,
    delayBefore: (attempt) => attempt < 2 ? 0 : Math.min(1000 * 2 ** (attempt - 2), 8_000),
    worthRetrying: missed,
}

const ACTS: Retries = {
    attempts: 5,
    delayBefore: () => 0,
    worthRetrying: (e) => missed(e) && !timedOut(e),
}

export function retrying<T>(attempt: () => Promise<T>, what: string, signal?: AbortSignal): Promise<T> {
    return retried(attempt, what, READS, signal)
}

export function retryingAtOnce<T>(attempt: () => Promise<T>, what: string): Promise<T> {
    return retried(attempt, what, ACTS)
}

async function retried<T>(
    attempt: () => Promise<T>,
    what: string,
    {attempts, delayBefore, worthRetrying}: Retries,
    signal?: AbortSignal,
): Promise<T> {
    let lastError: unknown

    for (let i = 0; i < attempts; i++) {
        signal?.throwIfAborted()
        const delay = delayBefore(i)
        if (delay > 0) await pause(delay, signal)

        try {
            return await attempt()
        } catch (e) {
            signal?.throwIfAborted()
            if (!worthRetrying(e)) throw e

            lastError = e
            console.error(`${what} failed (attempt ${i + 1}/${attempts})`, e)
        }
    }

    throw new Error(`${what} failed after ${attempts} attempts`, {cause: lastError})
}

function missed(e: unknown): boolean {
    return outcomeOf(e) === "missed"
}

function timedOut(e: unknown): boolean {
    return e instanceof ConnectError && e.code === Code.DeadlineExceeded
}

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
    document.addEventListener("resume", wake)
    window.addEventListener("pageshow", wake)
    window.addEventListener("online", wake)

    return () => {
        document.removeEventListener("visibilitychange", onVisibility)
        document.removeEventListener("resume", wake)
        window.removeEventListener("pageshow", wake)
        window.removeEventListener("online", wake)
    }
}

export type StreamOptions = {
    onResumed?: () => void
    wakeups?: Wakeups
    // A refusal a reconnect would only meet again: the stream stops for good, and says so once.
    stopsOn?: (e: unknown) => boolean
    onStopped?: () => void
    // A stream whose first message is the whole state, and whose page cannot wait a minute to learn its socket is dead
    // (Country Clicker's match): every wake of the page reopens it, unless it spoke within WAKE_QUIET_MS.
    reopenOnWake?: boolean
    // How long a stream that has spoken may stay silent before it is taken for dead: a few of its server's heartbeats.
    // Before its first message it has SILENCE_LIMIT_MS, so a slow connect is not cut.
    silenceLimitMs?: number
}

// A stream that spoke this recently is alive: a wake leaves it. One return to the page fires several wake-ups
// (visibilitychange, pageshow, resume), and only the first reopens.
export const WAKE_QUIET_MS = 1000

export function openStream<T>(
    open: (signal: AbortSignal) => AsyncIterable<T>,
    onMessage: (message: T) => void,
    what: string,
    {onResumed, wakeups = pageWakeups, stopsOn, onStopped, reopenOnWake = false, silenceLimitMs = SILENCE_LIMIT_MS}: StreamOptions = {},
): () => void {
    // One timer belongs to the subscription. It watches a live attempt, or schedules the next one.
    let timer: ReturnType<typeof setTimeout> | undefined
    let active: AbortController | undefined
    let retryDelayMs = INITIAL_RECONNECT_DELAY_MS
    let heardAt = Date.now()
    let wasLive = false
    let stopped = false

    function stop() {
        if (stopped) return
        stopped = true
        stopWaking()
        clearTimeout(timer)
        active?.abort()
        active = undefined
    }

    function reopen() {
        if (stopped) return
        retryDelayMs = INITIAL_RECONNECT_DELAY_MS
        active?.abort()
        void connect()
    }

    async function connect() {
        if (stopped) return
        clearTimeout(timer)
        const attempt = new AbortController()
        active = attempt
        heardAt = Date.now()
        let first = true

        // Busy streams update only a timestamp per message. Recheck the deadline when the timer fires.
        function checkSilence() {
            if (attempt.signal.aborted) return
            const limit = first ? SILENCE_LIMIT_MS : silenceLimitMs
            const remaining = limit - (Date.now() - heardAt)
            if (remaining <= 0) reopen()
            else timer = setTimeout(checkSilence, remaining)
        }
        timer = setTimeout(checkSilence, SILENCE_LIMIT_MS)

        try {
            for await (const message of open(attempt.signal)) {
                // Aborting a fetch need not discard messages already buffered by its iterator.
                if (attempt.signal.aborted) return
                heardAt = Date.now()
                if (first) {
                    first = false
                    retryDelayMs = INITIAL_RECONNECT_DELAY_MS
                    if (silenceLimitMs !== SILENCE_LIMIT_MS) {
                        clearTimeout(timer)
                        timer = setTimeout(checkSilence, silenceLimitMs)
                    }
                    if (wasLive) onResumed?.()
                    if (attempt.signal.aborted) return
                    wasLive = true
                }
                // A reconnect sends the same message again and would loop on a handler error.
                try {
                    onMessage(message)
                } catch (e) {
                    console.error(`${what} message dropped`, e)
                }
                if (attempt.signal.aborted) return
            }
        } catch (e) {
            if (attempt.signal.aborted) return
            if (stopsOn?.(e)) {
                stop()
                onStopped?.()
                return
            }
            console.error(`${what} stream failed`, e)
        } finally {
            // connect-es drops return() from an iterator. Abort even on a clean end to release the fetch.
            attempt.abort()
        }

        if (active !== attempt) return
        active = undefined
        clearTimeout(timer)
        timer = setTimeout(connect, retryDelayMs)
        retryDelayMs = Math.min(retryDelayMs * 2, MAX_RECONNECT_DELAY_MS)
    }

    const stopWaking = wakeups(() => {
        if (timer === undefined) return // A wake during registration precedes the initial connect.
        if (!active || Date.now() - heardAt >= (reopenOnWake ? WAKE_QUIET_MS : SILENCE_LIMIT_MS)) reopen()
    })
    void connect()
    return stop
}
